# Catch new violations while fixing existing ones

[日本語](baseline.ja.md)

If your project already has many violations, save the initial findings as a baseline. Running `clean-go check` without a baseline still shows all findings.

## Create a baseline

Run `clean-go check` on your base branch before making changes. Review the existing findings with your team and agree on the configuration and build settings. Use a temporary file so a failed check leaves any existing baseline intact.

```sh
tmp=$(mktemp) &&
  clean-go baseline > "$tmp" &&
  mv "$tmp" .clean-go-baseline.json
clean-go check --baseline .clean-go-baseline.json
```

Commit the baseline along with your configuration. In CI, run only the comparison. Regenerating the baseline on every pull request would record new violations as known issues.

## Read the results

In this example, one finding is new and one of the three previous findings has been resolved.

```text
baseline: 1 new, 2 known, 1 resolved
```

- `clean-go check --baseline` prints only new findings. It exits with status 1 if there are any and 0 otherwise. Resolved findings never cause the check to fail.
- The command exits with status 2 if it cannot complete the check, the baseline is malformed, or the baseline belongs to another module. You cannot add unclassified packages, conflicting rules, tool failures, or type errors to a baseline.
- After a successful check, `clean-go baseline` writes JSON to standard output and exits with status 0, even if it finds violations. It never updates the file automatically.

## Update the baseline after fixes

First confirm that there are no new findings. Then remove resolved entries so the check can catch those violations if they recur. Use the same OS, build tags, Go version, and golangci-lint version as CI.

Use the same [lint options](configuration.md#configure-lint-checks) for `baseline` and `check`. Enabling `googleStyle` or `generalLint` can surface new findings on unchanged code. Disabling either can mark findings as resolved even if the code still has the issue.

When matching file diagnostics against the baseline, clean-go compares the messages as well as the code. If a tool update changes the wording or switches messages to English, existing violations may appear as new. Before replacing the baseline, compare the results from both tool versions on the same code.

```sh
clean-go check --baseline .clean-go-baseline.json &&
  tmp=$(mktemp) &&
  clean-go baseline > "$tmp" &&
  mv "$tmp" .clean-go-baseline.json
git diff -- .clean-go-baseline.json
```

## How clean-go matches findings

- For dependency violations, clean-go compares the rule and the entire dependency path. A change in an intermediate package produces a new finding.
- For file diagnostics, it uses the rule, relative path, message, and source line. Inside a function or method, it also includes the function name and any receiver type. It ignores the line number and leading and trailing whitespace. Moving or renaming code can produce a new finding. So can a change to a line number embedded in the message itself.
- When multiple findings match, clean-go reports the number in excess of the baseline count. It cannot distinguish two sets of findings with identical details and counts. For example, you could remove a violation and add an identical line elsewhere in the same function.
- The file stores the format version, module name, and a SHA-256 digest and count for each distinct finding. The original source lines and messages stay out of the file. Both comparison and generation disable lint issue limits and diff filters. Every finding counts, including duplicates when general lint and style checks report the same issue.

[All guides](README.md)
