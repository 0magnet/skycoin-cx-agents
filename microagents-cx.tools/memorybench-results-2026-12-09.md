# Memory of the agents before and after skycoin-cx#816, 2026-12-09 (#35)

skycoin-cx#816 merges a full object model manager into an array of the slots it used plus a quarter more, where it doubled before, and the lexers reuse one token value. Before is cx 8f8f6ae9, after is df86c638, the same commit with #816. Both were measured with microagents-cx.tools/memorybench-run.sh, RUNS=5, EXECUTORS="old vm", on an Intel i7-3770S, Linux x86_64, go1.27.4. Every tape replays the same before and after, and the agent test suite passes on both.

Each cell is the peak resident set (RSS) in MB, then the peak Go heap in MB, which counts the CX heap reserved at start. Each value is the median of the runs of one tape.

## Before, cx 8f8f6ae9

| agent | executor | tapes | runs per tape | fewest turns (n): RSS, heap | most turns (n): RSS, heap | median of all tapes: RSS, heap | largest of all tapes: RSS, heap |
|---|---|---|---|---|---|---|---|
| cx-agent | old | 36 | 5 | (1) 50.1, 104 | (5) 56.1, 101 | 52.8, 103 | 60.9, 109 |
| cx-agent | vm | 36 | 5 | (1) 51.6, 94 | (5) 56.7, 98 | 53.7, 95 | 60.2, 92 |
| femtoclaw | c | 31 | 10 | (2) 9.3, n/a | (5) 9.4, n/a | 9.4, n/a | 9.6, n/a |
| femtoclaw | old | 36 | 5 | (1) 72.4, 137 | (5) 83.4, 137 | 78.6, 137 | 89.6, 137 |
| femtoclaw | vm | 36 | 5 | (1) 76.8, 109 | (5) 85.0, 108 | 82.5, 108 | 94.5, 108 |
| zclaw | old | 5 | 5 | (1) 68.4, 123 | (1) 70.2, 119 | 69.1, 116 | 70.2, 119 |
| zclaw | vm | 5 | 5 | (1) 67.6, 119 | (1) 69.9, 125 | 68.3, 122 | 69.9, 125 |

## After, cx df86c638

| agent | executor | tapes | runs per tape | fewest turns (n): RSS, heap | most turns (n): RSS, heap | median of all tapes: RSS, heap | largest of all tapes: RSS, heap |
|---|---|---|---|---|---|---|---|
| cx-agent | old | 36 | 5 | (1) 47.0, 91 | (5) 51.8, 91 | 48.8, 91 | 55.1, 91 |
| cx-agent | vm | 36 | 5 | (1) 47.4, 83 | (5) 51.4, 83 | 48.9, 83 | 55.5, 83 |
| femtoclaw | c | 31 | 10 | (2) 9.3, n/a | (5) 9.4, n/a | 9.3, n/a | 9.4, n/a |
| femtoclaw | old | 36 | 5 | (1) 63.8, 104 | (5) 72.8, 103 | 67.8, 103 | 79.5, 110 |
| femtoclaw | vm | 36 | 5 | (1) 63.2, 91 | (5) 72.3, 107 | 68.2, 108 | 79.0, 109 |
| zclaw | old | 5 | 5 | (1) 57.8, 95 | (1) 58.9, 107 | 58.5, 95 | 58.9, 107 |
| zclaw | vm | 5 | 5 | (1) 58.5, 93 | (1) 59.6, 92 | 59.3, 93 | 59.6, 92 |

## Compile of cx-agent

`go test -bench` compiling the 127 files of t0-cx-agent-cx once per process, 5 processes. The counts were the same to within 60 allocations in every run.

| | before | after |
|---|---|---|
| bytes allocated | 115.7 MB | 80.5 MB |
| allocations | 627,754 | 559,781 |

## Sixteen cx-role agents at once

Sixteen text only cx-role runs started together against a local fake provider, every process sampled every 20 ms. The total is the peak of the summed PSS of all their processes, the median of 5 runs, so per agent is that total over 16.

| | before | after |
|---|---|---|
| PSS of 16 agents | 750.8 MiB | 665.9 MiB |
| PSS per agent | 46.9 MiB | 41.6 MiB |
| cx peak RSS, median of 80 cx processes | 54.4 MiB | 49.2 MiB |

## Where the memory still goes

After compiling, cx-agent keeps about 19 MB of Go heap: the object model arrays about 6.5 MB, CXArgument at 248 bytes each the largest, and the initial VM memory of ProgramMake 3 MB. The rest of the compile churn is the lexer line text, built one character at a time (about 7 MB), the constant token lists and the heap built CXArguments of natives. The fixed arrays of AgentState, the 4096 line tape manager among them, are about 97 KB of the CX heap and not worth shrinking. The 256 MB CX heap that cx-role reserves is one Go allocation, so after it the Go collector's goal is above 500 MB (gctrace) and the Go garbage of the run is not collected before the heap reaches it. It stays small in these short runs, but a long session can grow toward that goal.
