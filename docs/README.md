# clean-go guides

[日本語](README.ja.md)

Start with the [first check](../README.md) or pick a task below.

## Set up a project

- [Install clean-go, choose a layout, or adapt an existing project](getting-started.md)
- [Try the inventory service and fix a failing check](shop.md)
- [Check pull requests with GitHub Actions](ci.md)
- [Read dependency paths, exit codes, and common errors](troubleshooting.md)
- [Report only new violations with a baseline](baseline.md)

## Choose rules

- [Configure layers, lint checks, and build tags](configuration.md)
- [Separate HTTP, business rules and storage in two Go layouts](boundaries.md)
- [Decide which packages a feature exposes](features.md)
- [Check imports, SQL placement and directive explanations across build variants](source.md)
- [Keep clocks, files, and global state out of business rules](purity.md)
- [Check types, interfaces, and where implementations are created](contracts.md)
- [Apply Google Go Style checks and review the remaining decisions](google-go.md)

## Work on clean-go

- [Run the checks and maintain the translations](development.md)
- [Compare the Go implementation with the Lean specifications](../proofs/README.md)
- [Test the checks by introducing deliberate mistakes](../scripts/mutation/README.md)
- [View the implementation plan](../PLAN.md)
