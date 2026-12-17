# Security logs

Greddit sends JSON logs to stderr. Its optional plain text history contains
security decisions and unexpected HTTP failures. In Compose, open
`tmp/security-logs/security.log` on the host. Enable the file for a
direct server launch by setting `GREDDIT_SECURITY_LOG_FILE` to a path
within a private directory writable by that process.

## Set up the Compose directory

Create the directory with access restricted to its owner. On macOS or
Linux, run the following from the repository root.

```sh
mkdir -p tmp/security-logs
chmod 700 tmp/security-logs
id -u
id -g
```

Set `GREDDIT_APP_UID` and `GREDDIT_APP_GID` in the Compose environment
to the directory owner's numeric UID and GID. Keep the application
unprivileged. On Windows with a Docker Desktop backend, use the same
procedure in the Linux workspace under WSL. In a managed deployment,
provision the directory for the container's service UID and give read
access only to authorised operators. Use one application process per file.

The file is created on the first relevant event. If the file cannot be
written, the JSON stream reports `security_log_file_unavailable` once
per continuous failure and continues to record events. Check the bind
mount and the directory owner's write permissions if that message appears.

## What is recorded

| Record | Content | Destination |
| --- | --- | --- |
| `request` | Server request ID, method, route template, status and duration | JSON |
| `security_event` | Request ID, method, event name, outcome, optional reason, route template and known account ID | JSON and text |
| `request_error` | Request ID, method, route template, status, failure category and a database SQLSTATE when available | JSON and text |
| Startup and log file diagnostics | Operational messages | JSON |

Security event names include `registration`, `login`, `logout`,
`logout_all`, `password_change`, `username_change`, `account_delete`,
`account_change`, `account_recovery`, `authorization`, `csrf`,
`cross_origin`, and `rate_limit`. Early cross origin decisions have no
route template. Timestamps include the time zone offset. Account IDs and
patterns of account activity should be treated as restricted operational data.

## Investigate a request

Copy the response's `X-Request-ID` from the browser's network panel and
replace `REQUEST_ID` in the commands below. The first command searches the
active file and any rotated copy. The second includes ordinary access logs.

```sh
find tmp/security-logs -name 'security.log*' -exec rg -F 'request_id=REQUEST_ID' {} +
docker compose logs --no-color --no-log-prefix app | jq -c 'select(.request_id == "REQUEST_ID")'
```

To count rejected logins and rate limit decisions by route in the last
15 minutes, run this against the container logs.

```sh
docker compose logs --since 15m --no-color --no-log-prefix app |
  jq -s 'map(select(.msg == "security_event" and .outcome == "denied"
    and (.event == "login" or .event == "rate_limit")))
    | group_by([.event, .route])
    | map({event: .[0].event, route: .[0].route, count: length})'
```

## Retention and archives

The text sink keeps an active file and one previous file, each up to
10 MiB. Both survive replacement of the application container. Compose
also limits the application's Docker logs to three files of 10 MB.
These limits bound disk use. The time covered depends on traffic volume.

Before rotation removes records needed for an investigation, save the
relevant records or a copy of the rotated file in a restricted archive.
Record the time range and source instance. Keep the archive outside the
rotating log directory and version control, limit access to the operators
investigating the issue, and remove it when the deployment's retention
period expires. Configure the retention period according to the purpose
and operating needs of the deployment.
