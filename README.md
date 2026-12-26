# Example: finding time bombs in tests

**The `Time bombs` workflow here fails on purpose.** This small project has tests that pass
today and break on a later date, and the workflow finds them with the
[epochd GitHub Action](https://github.com/bkaznowski/epochd#github-action).

To see a report, open the **Actions** tab, choose **Time bombs** and open the latest run. The
table on its page says which tests fail, from what day, and why:

| | Fails | Package | Test | Message |
|---|---|---|---|---|
| ❌ | **from 14 March 2028** | `./near` | `TestNear` | `near_test.go:10: the sample certificate expired on 14 March 2028` |
| ⚠️ | **from 1 June 2035** | `./far` | `TestFar` | `far_test.go:10: the sample certificate expired on 1 June 2035` |

The first one fails the job. The second is only a warning, because the workflow has
`within: 2y`: it does not fail for something more than two years away.

## Use it in your project

Copy [`time-bombs.yml`](.github/workflows/time-bombs.yml) to `.github/workflows/` in your
repository, and change `command` to what runs your tests. To run it every night, add a schedule:

```yaml
on:
  schedule:
    - cron: '17 3 * * *'
  workflow_dispatch:
```

It works with [other languages](https://bkaznowski.github.io/epochd/cli.html#languages) too. All
the settings are in [the documentation](https://bkaznowski.github.io/epochd/cli.html#action).

## What is in here

| Folder | Its test |
|---|---|
| `clean` | always passes |
| `near` | fails from 14 March 2028 |
| `far` | fails from 1 June 2035 |
| `python` | fails from 14 March 2028, in Python |

The `Check` workflow tests the action itself, so you do not need it. It runs the action on each
folder and is green if the action gave the right answer, even where that answer is a failure.
