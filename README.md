# epochd-action-test

Tries the [epochd](https://github.com/bkaznowski/epochd) GitHub Action from another repository.

| Folder | Its test |
|---|---|
| `clean` | always passes |
| `near` | fails from 14 March 2028 |
| `far` | fails from 1 June 2035 |
| `python` | fails from 14 March 2028, in Python |

- `time-bombs.yml` is the workflow from epochd's README, without the nightly schedule. It is **meant to fail**, because of `near`.
- `check.yml` runs the action on each folder, and is meant to pass: it checks what the action found.
