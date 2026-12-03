# Security policy

## Reporting a vulnerability

Report it privately, through [Report a vulnerability](https://github.com/die-net/stela/security/advisories/new) on this repository's Security tab. Please don't open a public issue or pull request for it.

Say what an attacker can do, and how to reproduce it. A fix is made in a private fork and published as a security advisory with the release that fixes it.

## Supported versions

Only the latest release gets fixes.

## What counts

Stela runs recipes, which are untrusted code from the internet, and serves devices on the LAN. [Architecture](docs/architecture.md) says what it keeps apart and how. Anything that breaks that is in scope, for example:

- a recipe that reads the database, the secrets key or the data directory, or reaches a private address;
- a request that reaches an admin, API or MCP route without signing in, or a device route without a device's key;
- a way to make a device take firmware built for another model.

A limit that `stela doctor` reports, or that the docs list as one the sandbox does not cover, is known, though a way around what they say it covers is in scope.
