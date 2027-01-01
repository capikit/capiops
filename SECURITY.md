# Security

## Reporting a problem

Please do not open a public issue. Use [Report a vulnerability](https://github.com/capikit/capiops/security/advisories/new): only the maintainer sees it.

Tell us the version (`cops version`), what happens and how to repeat it. Use made-up data, never real passwords, keys or addresses.

capiops is maintained by one person, so there is no fixed deadline. Security problems come before other work.

## Versions that get fixes

Only the latest [release](https://github.com/capikit/capiops/releases/latest) gets fixes: `cops update` brings it, and only takes one with the signature of the maintainer. Until v1, anything can still change from one version to the next.

How secrets are kept is in [Vault](docs/en/projects/vault.md), and who can do what is in [Users](docs/en/server/users.md).
