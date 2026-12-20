# dumpus-processor

Turns a Discord data package into the SQLite database the Dumpus app reads, on any machine Go runs on.

## Usage

```sh
go install github.com/dumpus-app/dumpus-app/processor/cmd/dumpus-processor@latest
dumpus-processor --input package.zip --output package.sqlite --package-id ID [--report report.json] [--workers N]
```

- `0`: the database is written, and the report when asked for.
- `1`: the package can't be processed, `UNKNOWN_ERROR`.
- `3`: nothing in the package gives the owner's id, `MISSING_USER_DATA`.
- `4`: the database is written but the report isn't, `REPORT_FAILED`.
- `64`: a usage error.

On `1`, `3` and `4`, stderr ends with a JSON line, for eg. `{"error":"UNKNOWN_ERROR","message":"..."}`. `--report` lists what the package lacked as masked entry paths and counts, never a value from it, for eg. `{"path": "Activity/analytics/events-*-*-of-*.json", "event_type": "add_reaction", "field": "emoji_name", "problem": "missing", "count": 3}` among its `issues`, beside `inputs`, `missing_files`, `counts` and `dropped_rows`. `problem` is one of `missing`, `null`, `wrong_type`, `unparseable` and `malformed` for what the parser can't read, `mixed_formats` and `self_dm` for channels the worker fails on, `duplicate` for a channel folder whose entries another folder or role reads, `no_event_read` for a stream where events failed and none was read, and `too_large`, `over_budget`, `too_long` and `too_many_events` for a limit. A failed report has `error` and no issues. On `MISSING_USER_DATA`, it also has `shape`, the package's entries counted by kind with no name, for eg. `{"entries": 12, "top_folders": 2, "user_files": [], "channels": 3, "guilds": 1, "activity": 0}`: `user_files` has the depth of each entry named `user.json`, 1 for `Account/user.json` and 3 for the Activities profile.

## Limits

Each limit sits far above the maxima measured on real exports. Past one, the processor skips and reports, and the package is partial.

| Limit | Default | Real exports | Past it |
| --- | --- | --- | --- |
| activity line | 32 MiB | about 2 MB | skipped, `too_long` |
| entry read whole: `user.json`, an index, the payments, a `channel.json` | 256 MiB | under 10 MB | skipped, `too_large` |
| bytes inflated in all | 100 times the zip, at least 64 MiB | under 20 times | entries skipped in a fixed order, `over_budget` |
| relevant activity events | the inflate budget over 60 bytes, the shortest line that holds one | 0.0013 per byte of zip | stream set aside, `too_many_events` |

## As a library

`processor.Process(ctx, r, size, processor.Options{PackageID: id})` reads the package from an `io.ReaderAt`, a local file or one read with range requests, at one read per local header and per MiB of data, and returns a `Result` whose `Report` is there on failure too; `sqlitedb.Write(ctx, path, res.Model)` writes the database.

## How it works

- Entries are found by the shape of their path, since exports name their folders in the account's language; the activity stream is the first shard of `analytics`, else `reporting`.
- Each entry is inflated at most once: the local headers come first, so that entries sharing compressed data fail the package before any data is read, an entry that several roles name, which only a crafted package does, is read whole once for all of them, and a channel folder that would read another's entry is skipped as `duplicate`.
- One goroutine inflates the activity stream into chunks of whole lines that workers decode, a pool reads the other entries, and `processor/sqlitedb` writes the worker's DDL with `modernc.org/sqlite`, pure Go.

## Parity with the Python worker

Until October 2026 the API's worker processed packages in Python. The app still reads the databases it made, so the processor writes the same tables, columns and values, and two tables of its own for group DMs.

- The worker's quirks are kept: reactions never custom, activity timestamps cut to the minute at fixed positions and read as UTC, session and voice dates stored as TEXT like `'1617712440.0'`, its pairing loops, and the rows pandas groups with a null key dropped.
- Messages count by the hour written in their timestamp, and channels missing from the messages index are dropped but count in their guild's total.

## Known differences from the Python worker

- Where the worker fails a package, the processor goes on: it skips and reports an event, message, payment or relationship with a missing, null, mistyped or unparseable field, and a line or channel that isn't valid JSON, and it reads a DM with yourself, a DM message without `Contents` and mixed timestamp formats.
- An id, name or `os` field the worker stores must be a string or null, or the event is skipped. The worker stores a number or a boolean as text, `7` as `'7'` and `true` as `'1'`, but its pandas grouping turns an integer beside nulls into `'7.0'`, and in `application_command_used` and `add_reaction`, grouped by two fields, stores a field of only integers or only booleans as BLOBs of numpy's bytes. Fields it neither stores nor tests aren't checked.
- A row SQLite refuses is skipped and counted in `dropped_rows`, and rows come in another order, so rowids differ.
- `package_data` has two more columns: `activity_stream`, the stream read, `analytics` or `reporting`, or NULL when none was, and `has_account`, 0 for an export without "Account", since `0.5.1`. `reporting` never carries some event types, for eg. `message_edited`, so their counts are unknown, not 0.
- The worker wrote `oauth2_authorize_accepted` only beside a `bot_token_compromised`, `notification_clicked` beside a `dev_portal_page_viewed` of a `/docs/` page, and `voice_message_recorded` beside an `application_created`; the processor writes each whenever the stream has it.
- `activity` also counts `channel_opened` per day for each channel of `guild_channels_data`, which the worker never read, since `package_version` `0.2.0`.
- `guilds` has one more column, `member_count`: the guild's `guild_size_total` in its latest `channel_opened`, or NULL, since `0.3.0`.
- `message_sent` also counts, with no guild, the messages of a channel that is neither a DM nor a guild channel, a group DM or a channel of a server the owner left, which exports write without its server, since `0.3.0`: the worker dropped them, though they were sent.
- Group DMs have tables of their own, since `0.4.0`: `group_dm_channels_data` holds each group's name in its `channel.json`, NULL when nobody named it, its member count, deleted accounts included, and its message count, and `group_dm_members` its members with a user id, a friend with their username, anyone else with the name of the owner's DM with them. A group DM is a channel typed `GROUP_DM` or 3, or, with no type, one with no guild listing other than two recipients.
- A group DM of two isn't in `dm_channels_data`, where the worker wrote it as a DM with the other member under the group's name, since `0.4.0`.
- `message_sent` also counts the messages of a channel the export has no folder for, most likely deleted, from the stream's `send_message` events, since `0.5.0`. A message is counted once by its id, since exports repeat some of these lines, in the hour Discord made the id, and replies, which fire no `send_message`, are missed.
  - Such a channel of a guild gets a `guild_channels_data` row named `deleted-channel` and counts in its guild's total; one of a DM or a group counts only in `message_sent`.
  - Its guild, when the servers index lacks it, gets a `guilds` row named `Unknown server`.
  - Both tables have one more column, `from_activity`, 1 for these rows and 0 for the others.
- An export without "Account", which the worker failed as `MISSING_USER_DATA`, is read since `0.5.1`. The owner's id comes from the Activities profile, `Activities/Activities_1/users/user.json`, else from the one id every DM lists. The owner's name and avatar, friends and payments are unknown: `package_owner_name` is empty, DMs and group members have no display name or avatar, and `payments` is empty.
- `package_version` is `0.5.1` instead of the worker's `0.1.0`, so that the app can tell a database without these.

## License

MIT, see [LICENSE](LICENSE); the rest of the repository stays GPL-3.0.
