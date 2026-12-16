# Graph Report - watchdog  (2026-12-16)

## Corpus Check
- 6 files · ~1,999 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 37 nodes · 55 edges · 5 communities detected
- Extraction: 75% EXTRACTED · 25% INFERRED · 0% AMBIGUOUS · INFERRED: 14 edges (avg confidence: 0.8)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- [[_COMMUNITY_Community 0|Community 0]]
- [[_COMMUNITY_Community 1|Community 1]]
- [[_COMMUNITY_Community 2|Community 2]]
- [[_COMMUNITY_Community 3|Community 3]]
- [[_COMMUNITY_Community 4|Community 4]]

## God Nodes (most connected - your core abstractions)
1. `Run()` - 10 edges
2. `Load()` - 7 edges
3. `run()` - 6 edges
4. `executeRule()` - 5 edges
5. `Setup()` - 3 edges
6. `runShell()` - 3 edges
7. `main()` - 2 edges
8. `parseLevel()` - 2 edges
9. `nopCloser` - 2 edges
10. `File` - 2 edges

## Surprising Connections (you probably didn't know these)
- `run()` --calls--> `Load()`  [INFERRED]
  main.go → internal/config/config.go
- `run()` --calls--> `Run()`  [INFERRED]
  main.go → internal/runner/runner.go
- `run()` --calls--> `Setup()`  [INFERRED]
  main.go → internal/logger/logger.go
- `Load()` --calls--> `TestLoadExample()`  [INFERRED]
  internal/config/config.go → internal/config/config_test.go
- `Load()` --calls--> `TestLoadDefaultsAndValidation()`  [INFERRED]
  internal/config/config.go → internal/config/config_test.go

## Communities

### Community 0 - "Community 0"
Cohesion: 0.36
Nodes (5): nopCloser, parseLevel(), Setup(), main(), run()

### Community 1 - "Community 1"
Cohesion: 0.32
Nodes (6): Config, File, parseTimeout(), ResolvedRule, Rule, validLogLevel()

### Community 2 - "Community 2"
Cohesion: 0.43
Nodes (7): Run(), TestRunActionFailureCounted(), TestRunCheckFailSkipsAction(), TestRunCheckPassThenAction(), TestRunContinuesAfterFailure(), TestRunPgrepFDoesNotMatchSelf(), TestRunTimeout()

### Community 3 - "Community 3"
Cohesion: 0.43
Nodes (6): executeRule(), isExitError(), outcome, Result, runShell(), trimOut()

### Community 4 - "Community 4"
Cohesion: 0.53
Nodes (5): Load(), TestLoadDefaultsAndValidation(), TestLoadExample(), TestLoadRejectsBadLogLevel(), TestLoadRejectsEmptyRules()

## Knowledge Gaps
- **5 isolated node(s):** `Rule`, `Config`, `ResolvedRule`, `Result`, `outcome`
  These have ≤1 connection - possible missing edges or undocumented components.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `run()` connect `Community 0` to `Community 2`, `Community 4`?**
  _High betweenness centrality (0.674) - this node is a cross-community bridge._
- **Why does `Run()` connect `Community 2` to `Community 0`, `Community 3`?**
  _High betweenness centrality (0.579) - this node is a cross-community bridge._
- **Why does `Load()` connect `Community 4` to `Community 0`, `Community 1`?**
  _High betweenness centrality (0.544) - this node is a cross-community bridge._
- **Are the 7 inferred relationships involving `Run()` (e.g. with `run()` and `TestRunCheckPassThenAction()`) actually correct?**
  _`Run()` has 7 INFERRED edges - model-reasoned connections that need verification._
- **Are the 5 inferred relationships involving `Load()` (e.g. with `run()` and `TestLoadExample()`) actually correct?**
  _`Load()` has 5 INFERRED edges - model-reasoned connections that need verification._
- **Are the 4 inferred relationships involving `run()` (e.g. with `Load()` and `Setup()`) actually correct?**
  _`run()` has 4 INFERRED edges - model-reasoned connections that need verification._
- **What connects `Rule`, `Config`, `ResolvedRule` to the rest of the system?**
  _5 weakly-connected nodes found - possible documentation gaps or missing edges._