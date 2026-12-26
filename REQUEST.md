# Requirements for clean-go

[日本語](REQUEST.ja.md)

As a Go developer using Clean Architecture, I want to catch design violations before merging a change. I want one open source tool to handle initial setup and day-to-day checks.

- **Configure each project once**
  - Specify the layer each directory belongs to and the layers it can depend on.
    - Use the defaults for a conventional project layout.
    - Adopt the tool in existing projects without renaming or moving directories.
  - Generate the necessary golangci-lint configuration from the design rules.
    - Keep a single definition of each rule so changes only need to be made in one place.
    - Preserve project lint settings. Run architecture checks, general lint and Google Go Style checks together by default.
    - Let teams disable general lint and style checks independently, including when creating a baseline. Keep all architecture rules active.
- **Catch violations that direct imports alone cannot reveal**
  - If domain must not depend on a database, detect dependencies through shared packages too.
    - Show the violated rule and a shortest path such as `domain → shared → database/sql`.
  - Allow dependency inversion without false positives.
    - When usecase defines an interface and infra implements it, calling a database at runtime does not imply that usecase imports infra.
  - Show the path of any new package that matches zero or multiple layers.
- **Check the design for contradictions before writing code**
  - Formally verify that combining permitted dependencies between layers cannot yield a path to a forbidden layer.
    - For example, suppose the design forbids paths from domain to infra.
    - As soon as the design allows both `domain → shared` and `shared → infra`, show the contradictory path `domain → shared → infra` even if the code does not yet contain it.
  - Explain which properties the tool can guarantee and which decisions, such as where business logic belongs, require human judgment.
- **Reproduce results locally and in CI**
  - Given identical code, configuration, tool versions, and build conditions, report the same violations in the same order without relying on an LLM or external services.
  - Fail CI when violations occur. Also report failure when misconfiguration or a tool startup error prevents the checks from running.
  - Leave source files and existing configuration untouched during checks.
- **Limit dependencies to tools we can rely on over time**
  - Require only Go and golangci-lint for the first release. Keep additional linters and proof assistants optional.
  - If an external open source dependency becomes necessary, explain the choice and provide evidence of adoption.
    - Check GitHub stars, real-world usage, recent updates, and maintenance arrangements. Avoid dependencies with little evidence of adoption or maintenance.

See [PLAN.md](PLAN.md) for implementation progress and [AGENTS.md](AGENTS.md) for contribution guidelines.
