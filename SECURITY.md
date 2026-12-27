# Security policy

## Supported versions

makereport is pre-1.0. Security fixes land in the latest release only.

## Reporting a vulnerability

Please do not open a public issue. Report privately through GitHub: on the
repository's **Security** tab, choose **Report a vulnerability**.

Include the affected version, how to reproduce the problem, and what an
attacker gains. You will get an answer as soon as the maintainer can look at
it. This is a project maintained in spare time, so there is no guaranteed
response time.

## Scope

In scope: ways to get past makereport's own protections, such as reading server
files or reaching a host outside the
[URL fetch policy](docs/adr/0006-url-fetch-policy.md), or an API error leaking
details that [should stay hidden](docs/adr/0007-public-error-messages.md).

Out of scope: unauthenticated access to the routes. makereport does not
authenticate requests; the host application must. See
[Security](docs/guide/security.md) in the guide.

Vulnerabilities in Fagus or another dependency belong with that project,
unless makereport uses it in a way that makes the problem worse.
