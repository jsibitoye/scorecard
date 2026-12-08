This branch reproduces release-plz dry-run recognition in [OpenSSF Scorecard PR5548](https://github.com/ossf/scorecard/pull/5548). Production code is unchanged from reviewed commit `c8c0c672f9d45defa33bbba22202743a905676e4`. The added test uses Scorecard's actual workflow parser and `IsPackagingWorkflow` function with eleven single-step workflows. No release command is executed.

Clone this branch and run the focused test with Go. The recorded run used Go 1.27.4 on Windows.

```sh
git clone --branch review/release-plz-dry-run https://github.com/jsibitoye/scorecard.git
cd scorecard
go test -count=1 -run '^TestReviewReleasePlzDryRun$' -v ./checks/fileparser
```

At the reviewed commit, four negative cases return `packaging=true`: action `dry_run="false"`, action `dry_run="1"`, the legacy action with `dry_run="false"`, and the CLI command `release-plz release --dry-run`. The seven control cases pass. `results.json` contains all eleven observed values. The existing fileparser suite also passed when the additional reproduction test was excluded.

The action's pinned implementation adds `--dry-run` for every nonempty `dry_run` input. The CLI defines `--dry-run` as checks without uploading. `source-references.json` identifies the source revisions and SHA-256 hashes. These results concern publishing-candidate detection; they do not establish an end-to-end repository score or permission change. Unknown expression values need separate treatment, and another command or step may genuinely publish.

To check the action's flag selection separately, use Python 3 with Bash available and run:

```sh
python review-artifacts/release-plz-dry-run/check_action_dry_run.py
```

The script fetches the pinned `action.yml`, verifies its SHA-256, and executes only the conditional that builds the `DRY_RUN` argument array. It does not run the action or release-plz. Supply `--bash` with the Bash executable path if Bash is not on PATH. The Go reproduction is in `checks/fileparser/review_release_plz_test.go`.
