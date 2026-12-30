## What and why

<!-- What changes for the people who use capiops, and why. -->

## How it was tested

<!-- The tests added, and what was tried on real containers. The screens changed: each one used at 1280 px and at 390 px, in the light and in the dark theme. Or "no screen changed". -->

## Security

- [ ] No secret, personal data or detail of a real server in the change, commit messages, docs or test data
- [ ] A new route has its entry in `reference.go` with the right role, and a read-only key cannot write through it
- [ ] What comes in is checked and has a limit, stays inside the project, and never reaches a shell unquoted
- [ ] A new dependency has a permissive licence and a fixed version

Notes:
