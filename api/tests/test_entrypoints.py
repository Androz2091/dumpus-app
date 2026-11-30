"""How production runs the code: API Gateway to `lambda_handlers.api`, SQS to
`lambda_handlers.forwarder`, ECS to `worker_main`."""
import importlib
import json
import socket
import sys

import pytest
import requests
from botocore.stub import Stubber

from support import env, packages
from support.upstream import package_id

FORWARDER_ENV = {
    'ECS_CLUSTER': 'dumpus-test',
    'ECS_TASK_DEFINITION': 'dumpus-test-worker',
    'ECS_CONTAINER_NAME': 'worker',
    'ECS_SUBNETS': 'subnet-0001,subnet-0002',
    'ECS_SECURITY_GROUPS': 'sg-0001',
}


def http_api_event(method, path, *, headers=None, body=None):
    """An API Gateway HTTP API event, payload format 2.0 (`infra/terraform/apigw.tf`)."""
    return {
        'version': '2.0',
        'routeKey': '$default',
        'rawPath': path,
        'rawQueryString': '',
        'headers': {'host': 'api.dumpus.app', 'x-forwarded-proto': 'https', 'x-forwarded-port': '443', **(headers or {})},
        'requestContext': {
            'accountId': '000000000000',
            'apiId': 'synthetic',
            'domainName': 'api.dumpus.app',
            'http': {'method': method, 'path': path, 'protocol': 'HTTP/1.1', 'sourceIp': '203.0.113.7', 'userAgent': 'synthetic'},
            'requestId': 'synthetic-request',
            'routeKey': '$default',
            'stage': '$default',
        },
        'body': body,
        'isBase64Encoded': False,
    }


@pytest.fixture
def lambda_api(api):
    return importlib.import_module('lambda_handlers.api').handler


@pytest.fixture
def forwarder(api, monkeypatch):
    for name, value in FORWARDER_ENV.items():
        monkeypatch.setenv(name, value)
    # It reads its configuration and makes its ECS client at import.
    sys.modules.pop('lambda_handlers.forwarder', None)
    module = importlib.import_module('lambda_handlers.forwarder')
    with Stubber(module.ecs) as stubber:
        yield module, stubber
        stubber.assert_no_pending_responses()


# What RunTask answers when it starts the task.
STARTED = {'tasks': [{'taskArn': 'arn:aws:ecs:eu-west-1:000000000000:task/dumpus-test/0123456789abcdef'}], 'failures': []}


def run_task_params(status_id, package):
    return {
        'cluster': 'dumpus-test',
        'taskDefinition': 'dumpus-test-worker',
        'launchType': 'FARGATE',
        'networkConfiguration': {'awsvpcConfiguration': {
            'subnets': ['subnet-0001', 'subnet-0002'], 'securityGroups': ['sg-0001'], 'assignPublicIp': 'DISABLED'}},
        'overrides': {'containerOverrides': [{'name': 'worker', 'environment': [
            {'name': 'PACKAGE_STATUS_ID', 'value': str(status_id)},
            {'name': 'PACKAGE_ID', 'value': package},
        ]}]},
    }


def test_lambda_handler_answers_api_gateway(lambda_api, capsys):
    response = lambda_api(http_api_event('GET', '/health'), None)

    assert response['statusCode'] == 200
    assert json.loads(response['body']) == {'status': 'alive', 'hostname': socket.gethostname()}
    # The line a call can be found by in the gateway's access log.
    assert 'id=synthetic-request' in capsys.readouterr().out


def test_a_path_beyond_latin_1_reaches_flask(lambda_api):
    # A path holding "ě", as a user lookup's can, made werkzeug fail before
    # Flask, since it reads paths as Latin-1: the gateway answered 500.
    response = lambda_api(http_api_event('GET', f"/process/{package_id('x')}/user/Odstraněný"), None)

    # Flask's answer to a lookup without the package's key.
    assert response['statusCode'] == 401


def test_package_goes_from_api_gateway_through_sqs_and_ecs_to_the_worker(
        lambda_api, queue, forwarder, upstream, postgres, s3, monkeypatch):
    sqs, queue_url = queue
    module, ecs = forwarder
    link, upn = upstream.discord_link('full', packages.build('full'))
    package = package_id(upn)

    accepted = lambda_api(http_api_event('POST', '/process', headers={'content-type': 'application/json'},
                                         body=json.dumps({'package_link': link})), None)

    assert accepted['statusCode'] == 200
    assert json.loads(accepted['body']) == {'isAccepted': True, 'packageId': package, 'errorMessageCode': None}
    assert postgres.steps(package) == ['LOCKED']
    assert upstream.calls() == []
    (message,) = sqs.receive_message(QueueUrl=queue_url, MaxNumberOfMessages=10)['Messages']
    assert json.loads(message['Body']) == {'package_status_id': 1, 'package_id': package}

    ecs.add_response('run_task', STARTED, run_task_params(1, package))
    assert module.handler({'Records': [{'messageId': message['MessageId'], 'body': message['Body']}]}, None) == {
        'batchItemFailures': []}

    # ECS starts the worker with the overrides above as its environment.
    for name, value in (('PACKAGE_STATUS_ID', '1'), ('PACKAGE_ID', package)):
        monkeypatch.setenv(name, value)
    assert importlib.import_module('worker_main').main() == 0
    assert s3.list_objects_v2(Bucket=env.BUCKET, Prefix='links/')['KeyCount'] == 0

    assert postgres.steps(package) == ['LOCKED', 'DOWNLOADING', 'ANALYZING', 'PROCESSED']
    auth = {'authorization': f'Bearer {upn}'}
    status = json.loads(lambda_api(http_api_event('GET', f'/process/{package}/status', headers=auth), None)['body'])
    assert (status['isDataAvailable'], status['processingStep']) == (True, 'PROCESSED')
    blob = json.loads(lambda_api(http_api_event('GET', f'/process/{package}/blob', headers=auth), None)['body'])
    assert requests.get(blob['url']).status_code == 200


def test_a_package_whose_worker_died_shows_an_error_and_can_be_sent_again(client, queue, upstream, postgres):
    sqs, queue_url = queue
    link, upn = upstream.discord_link('full', packages.build('full'))
    package = package_id(upn)

    def status():
        body = client.get(f'/process/{package}/status', headers={'Authorization': f'Bearer {upn}'}).get_json()
        return body['isErrored'], body['errorMessageCode'], body['processingQueuePosition']['standardQueueTotal']

    client.post('/process', json={'package_link': link})
    postgres.execute("UPDATE package_process_status SET updated_at = updated_at - interval '61 minutes'")
    assert status() == (True, 'UNKNOWN_ERROR', 0)

    client.post('/process', json={'package_link': link})
    assert status() == (False, None, 1)
    assert len(sqs.receive_message(QueueUrl=queue_url, MaxNumberOfMessages=10)['Messages']) == 2


def test_a_package_the_queue_refused_can_be_sent_again(client, queue, upstream, postgres, monkeypatch):
    sqs, queue_url = queue
    link, _ = upstream.discord_link('full', packages.build('full'))

    monkeypatch.setenv('SQS_QUEUE_URL', f'{queue_url}-gone')
    assert client.post('/process', json={'package_link': link}).status_code == 500
    assert postgres.rows('SELECT id FROM package_process_status') == []

    monkeypatch.setenv('SQS_QUEUE_URL', queue_url)
    assert client.post('/process', json={'package_link': link}).get_json()['isAccepted'] is True
    assert len(sqs.receive_message(QueueUrl=queue_url, MaxNumberOfMessages=10)['Messages']) == 1


def test_a_report_from_a_device_keeps_links_and_keys_out_of_the_logs(api, client, capsys, monkeypatch):
    sent = []
    monkeypatch.setattr(api.app, 'send_internal_notification', sent.append)
    key = 'u001.' + 'a1B-' * 40
    report = {
        'step': 'download',
        'status': 403,
        'name': key,
        'message': f'bad link https://click.discord.com/ls/click?upn={key}, or just {key}',
        'details': f'link=TypeError:12ms {key}',
        'path': f'/onboarding/loading/?packageLink={key}',
        'package': key,
    }

    response = client.post('/client-error', data=json.dumps(report), content_type='text/plain',
                           headers={'User-Agent': key})

    assert response.status_code == 204
    out = capsys.readouterr().out
    assert 'client-error: {"step":"download","status":403' in out
    assert key not in out
    assert key not in json.dumps(sent)


def test_a_report_the_api_cannot_read_is_refused_rather_than_failing(client):
    def post(body):
        return client.post('/client-error', data=body, content_type='text/plain').status_code

    assert post('x' * 9000) == 413
    assert post('not json') == 400
    assert post('[' * 5000) == 400
    # Half an emoji, as an error's message cut short can end.
    assert post('{"message": "\\ud83d"}') == 400


def test_a_request_the_api_cannot_read_is_refused_rather_than_failing(client):
    def process(**kwargs):
        response = client.post('/process', **kwargs)
        return response.status_code, response.get_json()['errorMessageCode']

    assert process(json={}) == (200, 'INVALID_LINK')
    assert process(json={'package_link': 5}) == (200, 'INVALID_LINK')
    assert process(json=['link']) == (200, 'INVALID_LINK')
    assert process(data='not json', content_type='application/json') == (200, 'INVALID_LINK')

    status = client.get(f"/process/{package_id('x')}/status", headers={'Authorization': 'Bearer'})
    assert status.status_code == 401


def test_no_connection_stays_open_between_calls(client, submit, postgres):
    package = submit('full')

    client.get(f'/process/{package.package_id}/status', headers=package.auth)
    client.get(f'/process/{package.package_id}/blob', headers=package.auth)

    assert postgres.rows(
        'SELECT pid FROM pg_stat_activity WHERE datname = current_database() AND pid <> pg_backend_pid()') == []
