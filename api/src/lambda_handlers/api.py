"""API Gateway HTTP API → Flask via apig-wsgi."""
import re
import sys
from pathlib import Path
from urllib.parse import quote

# `src/` must be on sys.path so the existing flat-module imports (`from tasks import ...`)
# keep working when this module is loaded from `src/lambda_handlers/api.py`.
sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

import secrets_loader
from apig_wsgi import make_lambda_handler
from app import app

wsgi_handler = make_lambda_handler(app)
NON_ASCII = re.compile(r'[^\x00-\x7f]+')


def handler(event, context):
    # `rawPath` can hold characters beyond ASCII, for eg. a user lookup's "ě",
    # and werkzeug, which reads a path as Latin-1 as WSGI has it, fails on those
    # past Latin-1 before Flask sees the request. Percent-encoded as UTF-8, as a
    # browser sends them, they reach Flask as they were.
    event['rawPath'] = NON_ASCII.sub(lambda m: quote(m.group()), event['rawPath'])
    return wsgi_handler(event, context)
