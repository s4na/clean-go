# Prove dependency rules in Lean and compare them with Go

[日本語](README.ja.md)

Suppose a design allows `domain → shared` and `shared → infra` but forbids dependencies from `domain` to `infra`. The design contradicts itself even before anyone writes those imports. The Lean proofs establish how the specifications detect paths like this. To check the Go implementation, we enumerate all small graphs of the sizes described below and compare the results with the specifications.

## Run locally

Put the `lean` executable from Lean 4.20.0 and Go on your `PATH`. Run the following commands from the repository root. The proofs use only Lean's standard library. You can use clean-go and run the regular Go tests without Lean.

```sh
lean --version
go run ./proofs
```

The [comparison program](compare.go) checks the proofs in each file and runs the specifications on the spot. When all results match, it prints the following lines.

```text
proofs/Design.lean: 64 graphs agree
proofs/Shortest.lean: 4096 graphs agree
proofs/Shortest.lean variants: 64 graphs agree
```

To inspect the results for individual graphs, run each file directly. The commands treat warnings as errors, so an unfinished proof fails the check.

```sh
lean -DwarningAsError=true --run proofs/Design.lean
lean -DwarningAsError=true --run proofs/Shortest.lean
lean -DwarningAsError=true --run proofs/Shortest.lean variants
```

## Layer design and package dependencies

[Design.lean](Design.lean) permits imports within a layer and adds `allow` edges only between distinct layers. A path must traverse at least one edge.

- `reach_iff` and `valid_iff` show that when the vertex list covers all layers, the design passes exactly when three conditions hold. No layer forbids itself, no dependencies between layers form a cycle, and no path of allowed dependencies reaches a forbidden destination.
- `project` and `noForbiddenPath` show that if a design is valid, every package belongs to exactly one layer, and all imports between layers respect `allow`, then a package cannot reach a layer its own layer forbids via `denyLayers`. The result holds regardless of how many imports stay within a layer.

This proof does not cover paths through external packages with no assigned layer. That is why clean-go also checks actual imports.

The comparison with [ValidateDesign](../internal/policy/design.go) covers all 64 combinations of the six directed edges between `domain`, `shared`, and `infra`. Each row gives the graph number, whether the design is valid with no bans, and whether it remains valid when `domain → infra` is forbidden. The opening example produces `9 true false`.

## Shortest paths to forbidden dependencies

[Shortest.lean](Shortest.lean) measures distance by the number of imports needed to reach a forbidden target. Even when the starting package itself matches the target, a violation must traverse at least one import.

- `within_iff` and `firstHop_none` establish whether a path exists within a given distance.
- `firstHop_spec` shows that the selected first dependency leads to a forbidden target along a shortest path. When several shortest paths exist, the algorithm chooses the first matching dependency in the list.
- `finite_none` shows that in a finite graph where the starting vertex is outside the target set, a search to a depth of one less than the number of vertices suffices to decide reachability. Even in a graph with cycles, a shortest path never revisits a vertex. The algorithm checks the first edge separately, leaving at most two more edges to explore in a four-vertex graph.

The comparison with [Graph.Violations](../internal/packages/paths.go) covers all 4,096 combinations of the 12 directed edges between vertices `0` through `3`, excluding self-loops. Each dependency list is in ascending order. Each row gives the graph number, the distance from `0` to `3`, and the first dependency. If the destination is unreachable, the final two entries are `-1 -1`.

For each graph, the comparison also checks `denyExactPackages` after adding a direct import of `3/v3` from `0`. The new package imports nothing, so the distance and first hop to `3` must stay the same.

Both comparisons use the vertex order given above. For each source in order, list every destination except the source itself. Starting with the least significant bit of the graph number, each bit indicates whether the corresponding edge exists. The proofs cover the Lean specifications. The full Go implementation, configuration loading, package classification, and diagnostic wording remain outside their scope.

## Keep builds separate

In [Shortest.lean](Shortest.lean), `allClear_iff` applies `finite_none` to each selected build. Assume the vertex list covers the graph and the start is outside the target set. The result is clean exactly when every build has no positive-length route to the target and no type finding. The same build supplies every edge of a route.

For two builds, the low three bits per build indicate `0 → 1`, `1 → 2` and a type finding. The next three bits describe the second build. [Results.Add](../internal/packages/variants.go) and Lean agree on the clean/violation decision for all 64 masks. Mask 17 is clean. Combining its edges would give a spurious path of length two, as checked by the two Lean examples.

The proof takes the type finding as input. It does not verify Go's file selection, compiler, type resolution, CLI or baseline. The [Go tests](../internal/packages/variants_test.go) exercise real build selections and aliases. No result covers unselected builds.
