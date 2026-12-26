# Map two Go layouts to layer rules

[日本語](boundaries.ja.md)

An HTTP handler should call a use case. The use case can save data through an interface while the database code imports the package that defines that interface. These two examples enforce that direction with different directory layouts.

These examples require clean-go `v0.1.2` or later. If [CI](ci.md) pins an older version, update the pin before adding these rules.

Choose one example for `.clean-go.json`, replace `module` with the path in your `go.mod`, and adjust the directories. Run `clean-go check`. These are original policies inspired by the articles below. They illustrate choices a team can make in its own project.

## Transfers with separate HTTP and database adapters

Shimizu (清水) shows a transfer API in [Go言語によるクリーンアーキテクチャの実装例紹介](https://zenn.dev/castingone_dev/articles/77ecac84226521) on the CastingONE Tech Blog. In this layout, both HTTP and database packages live under `adapter`. Putting the whole directory in one layer would allow imports between them.

```json
{
  "module": "example.org/transfers",
  "layers": {
    "domain": {
      "dirs": ["domain"],
      "denyPackages": ["database/sql", "net/http"],
      "denyStructTags": ["json", "db"]
    },
    "usecase": {
      "dirs": ["usecase"],
      "allow": ["domain"],
      "denyPackages": ["database/sql", "net/http"],
      "denyStructTags": ["json", "validate"],
      "narrowInterfaces": true
    },
    "http": {
      "dirs": ["adapter/api", "adapter/presenter"],
      "allow": ["usecase", "domain", "support"],
      "denyLayers": ["repository"],
      "denyPackages": ["database/sql"]
    },
    "support": {"dirs": ["adapter/logger", "adapter/validator"]},
    "repository": {"dirs": ["adapter/repository"], "allow": ["domain"]},
    "drivers": {
      "dirs": ["infrastructure/database", "infrastructure/log", "infrastructure/validation"],
      "allow": ["repository", "support"]
    },
    "wiring": {
      "exactDirs": [".", "infrastructure"],
      "dirs": ["infrastructure/router"],
      "allow": ["drivers", "http", "repository", "support", "usecase"]
    }
  }
}
```

Try importing `adapter/repository` from `adapter/api/action`. The check fails. Move the code that creates the repository and passes it to the use case into `infrastructure/router`. The router belongs to `wiring` and can import both packages.

Here the HTTP adapter owns the request struct and its `json` and `validate` tags. Copy the values into the use case input. The input and output structs carry data across the boundary as data transfer objects (DTOs). In this example, two interfaces define the operations. The input port lets the handler start a transfer. The output port lets the use case send the result to a presenter.

## User updates with separate repository contracts and implementations

In [Golang開発者のためのクリーンアーキテクチャ](https://zenn.dev/edash_tech_blog/articles/b4629f9cd73240) on the e-dash Tech Blog, takeuchi places repository interfaces in `domain/repositories` and implementations in `infrastructure/repositories`. The paths distinguish two packages that share the same name.

```json
{
  "module": "example.org/users",
  "layers": {
    "entities": {
      "dirs": ["domain/entities"],
      "denyPackages": ["database/sql", "net/http"],
      "denyStructTags": ["db", "gorm", "json"],
      "forbid": ["time.Now"]
    },
    "ports": {"dirs": ["domain/repositories"], "allow": ["entities"]},
    "services": {"dirs": ["domain/services"], "allow": ["entities", "ports"]},
    "usecase": {
      "dirs": ["usecases"],
      "allow": ["entities", "ports", "services"],
      "denyPackages": ["database/sql", "net/http"],
      "denyStructTags": ["json", "validate"],
      "narrowInterfaces": true
    },
    "http": {
      "dirs": ["controllers", "presenters", "api"],
      "allow": ["usecase", "entities"],
      "denyLayers": ["storage"],
      "denyPackages": ["database/sql"]
    },
    "storage": {
      "dirs": ["infrastructure/models", "infrastructure/repositories"],
      "allow": ["entities", "ports"]
    },
    "wiring": {
      "exactDirs": [".", "infrastructure"],
      "allow": ["http", "storage", "usecase", "services"]
    }
  }
}
```

Here `usecases/input` and `usecases/output` both belong to `usecase`. Convert database rows to entities in `infrastructure/repositories`. If an entity imports `infrastructure/models` to do that conversion itself, the check fails. For a calculation such as age, pass the date into the entity so that tests can choose it.

In either layout, a function that only looks up a user can accept a small interface defined by the consumer. If the function accepts a larger interface and only calls its lookup method, `narrowInterfaces` can flag it. See [the scope of the contract checks](contracts.md).

[All guides](README.md)
