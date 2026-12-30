# Catalog performance (#49)

The embedded pattern and rule sources validate their catalogs once per
process and retain the parsed data. Lookups copy mutable results for each
caller. Git and directory catalogs still validate and read their files
through the existing paths. Schema compilation and validation are unchanged.

## Measurements

Windows amd64, Go 1.27.5, Intel i5-11300H. Benchstat medians from six runs
at 250 ms per benchmark, comparing the parent of the #49 commit with #49:

| Benchmark | Before | After | Allocation volume before → after |
| --- | ---: | ---: | ---: |
| MCP `SearchPatterns` | 45.44 ms | 0.602 ms | 15.44 MiB → 420 KiB |
| Diagnostics `Verify` | 86.23 ms | 27.41 ms | 24.92 MiB → 1.27 MiB |
| In-process CLI `rules list --plain` | 51.62 ms | 20.20 ms | 20.11 MiB → 61.81 KiB |
| Cold embedded pattern catalog | 43.82 ms | 32.47 ms | 16.51 MiB → 16.57 MiB |
| Cold embedded rule catalog | 6.58 ms | 6.57 ms | 3.49 MiB → 3.54 MiB |
| Warm Git cache list (local fixture) | 1.92 ms | 1.68 ms | 112.5 KiB → 112.3 KiB |

The benchmark process reuses the embedded catalogs between calls; a new CLI
process still pays initial validation when it needs a catalog. Timing varied
between batches, especially for CLI startup; the in-process listing
comparison did not meet the default 0.05 significance threshold. Do not
attribute the cold catalog or Git cache timing differences to a speedup.
Cold initialization allocates a little more for the retained snapshots.
The `-trimpath` executable grew from 25,183,744 to 25,216,000 bytes (+0.13%).
No schema, workspace I/O, Git cache or TUI rendering changes were made for
performance. Their benchmarks are included to watch for regressions.

The MCP CPU profile attributed about 58% of baseline samples to catalog lookup
and 43% to YAML decoding. With the cache, YAML decoding drops out of the
warm search path; copying results, filtering, and allocations remain. The
Windows profile of `ExecuteVersion` was dominated by Cobra's Explorer
startup detection, so no Archbase startup optimization was made there.

## Reproduce

Use two checkouts on the same machine and the same Go version. For the
before checkout, start at the parent of the #49 commit, and copy the
`*_test.go` changes from #49 so both runs use the same benchmark fixtures.
In the before checkout's cold benchmarks only, use
`newCatalogSource("official-embedded", registrydata.FS)` for patterns
and `newCatalogSource("official-embedded", rulesFS)` for rules: the parent
does not have the embedded cache constructor arguments.

From each checkout, run the same commands, saving output with different
names (replace `before` with `after` in the second run):

```sh
go test ./internal/{registry,rules,contracts,workspace,mcp,diagnostics,cli} \
  -run '^$' -bench . -benchmem -benchtime=250ms -count=6 > before.txt
go test ./internal/mcp -run '^$' -bench '^BenchmarkSearchPatterns$' \
  -benchtime=1s -o before.test -cpuprofile before.cpu -memprofile before.mem
go tool pprof -top -cum before.cpu
go tool pprof -top -alloc_space before.mem
go build -trimpath -o arc-before ./cmd/arc
```

Compare `before.txt` and `after.txt` with `benchstat before.txt after.txt`
(`go install golang.org/x/perf/cmd/benchstat@latest`). For a whole-process
startup check, launch each compiled executable with `version` and stdout
redirected, alternate binaries between trials, and record wall time and
peak working set. The in-process CLI benchmark excludes process creation.
