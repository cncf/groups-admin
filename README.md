# groups-admin CLI

A command-line tool for administering groups on a groups.io server. It authenticates as a user, lists subscriptions, exports members, inspects users, transfers ownership permissions, and shows pending messages.

## Installation
- Prerequisite: Go 1.27+
- Build with Makefile: `make build` (outputs `go/groups-admin`)
- Or manually: `cd go && go build -o groups-admin .`

## Quick Start
```
cd go
./groups-admin --baseUrl https://groups.io \
  --srcEmail you@example.com --srcPass 'your-password' \
  --cmd srcUserSubs --filter 'k8s-.*'
```

Using the Makefile:
```
make build
make run ARGS="--baseUrl https://groups.io \
  --srcEmail you@example.com --srcPass 'your-password' \
  --cmd srcUserSubs --filter 'k8s-.*'"

# Discover targets and examples
make help
```

## Commands
- `srcUserSubs`: Print the authenticated user’s group subscriptions (optionally filtered by `--filter` regex).
- `members`: Export members of all subscribed groups to `members.psv` (pipe-separated: group | name | email).
- `getUser`: Lookup a user by `--destEmail` and print details.
- `xferSubs`: Grant Owner permissions in your groups to `--destEmail` (optionally filter with `--filter`).
- `pendMsgs`: List pending messages for moderation on the main group.
- `remove-member`: Remove a member from all your groups (optionally filtered by `--filter` regex).
- `settings`: Export the settings of each subscribed group to a CSV (default `group-settings.csv` in the current directory; narrow with `--filter`, `--columns`, `--out`).
- `perms`: Export your permissions on each subscribed group to `group-perms.csv`.

## Flags
- `--baseUrl`: Base URL of your groups.io instance (e.g., `https://groups.io`).
- `--srcEmail`, `--srcPass`: Credentials of the source (authenticated) user.
- `--cmd`: One of `srcUserSubs|getUser|xferSubs|members|removeMember|pendMsgs|settings|perms`.
- `--destEmail`: Target user email for `getUser`/`xferSubs`/`removeMember`.
- `--filter`: Regular expression to select groups (e.g., `'k8s-.*'`).
- `--columns`: For `settings`, comma-separated settings keys to include, in that order (default: all). Don't put spaces in the list. `list` is always the first column, so naming it is optional. Bad names, stray arguments, and `--columns`/`--out` used with another command are rejected before anything is fetched.
- `--out`: For `settings`, the output CSV file (default `group-settings.csv`). The file is overwritten.

## Examples
- Export members to file:
  `./groups-admin --baseUrl https://groups.io --srcEmail you@example.com --srcPass '...' --cmd members`
- Transfer owner perms for filtered groups:
  `./groups-admin --baseUrl https://groups.io --srcEmail you@example.com --srcPass '...' --cmd xferSubs --destEmail new-owner@example.com --filter 'k8s-.*'`

- List which groups are public or private:
  `./groups-admin --baseUrl https://groups.io --srcEmail you@example.com --srcPass '...' --cmd settings --columns privacy,restricted,invite_only,members_visible --out list-privacy.csv`
  In `privacy`, `*_privacy_none` means public (listed, public archives). `sub_group_privacy_unlisted` means hidden with private archives, and `sub_group_privacy_archives` means listed with private archives.

## Notes & Safety
- Never share real credentials in issue reports or examples.
- Operations like `xferSubs` change permissions; review the group list (use `--filter`) before proceeding.
- Default flag help: run `./groups-admin -h` for available flags.
