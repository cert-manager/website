---
title: acmesolver CLI reference
description: "cert-manager acmesolver CLI documentation"
---
```
HTTP server used to solve ACME challenges.

Usage:
  acmesolver [flags]

Flags:
      --domain string                  the domain name to verify
  -h, --help[=true|false]              help for acmesolver
      --key string                     the challenge key to respond with
      --listen-port int                the port number to listen on for connections (default 8089)
      --log-flush-frequency duration   Maximum number of seconds between log flushes (default 5s)
      --logging-format string          Sets the log format. Permitted formats: "json" (gated by LoggingBetaOptions), "text". (default "text")
      --proxy-protocol[=true|false]    require a PROXY protocol v1 or v2 header on every connection
      --token string                   the challenge token to verify against
  -v, --v Level                        number for the log level verbosity
      --vmodule pattern=N,...          comma-separated list of pattern=N settings for file-filtered logging (only works for text log format)
```
