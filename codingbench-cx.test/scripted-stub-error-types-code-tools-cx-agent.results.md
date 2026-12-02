# Coding benchmark run

Model: the scripted stub (solution.json of each task) in the anthropic format
Recorded: 2026-12-02 15:51 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-const-not-supported | easy | fix-bug | no | cx-agent | 1 | yes | 4 | 4 | 26677 | 1808 | 6671 | 277 | 1.264 | 0.415 | 68.244 | 65.542 | 0.3 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | cx-agent | 1 | yes | 4 | 4 | 28289 | 2094 | 7074 | 349 | 0.065 | 0.442 | 57.809 | 63.059 | 0.3 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | cx-agent | 1 | yes | 4 | 4 | 29090 | 2121 | 7274 | 355 | 0.109 | 0.498 | 70.521 | 67.927 | 0.3 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | cx-agent | 1 | yes | 4 | 4 | 25343 | 1658 | 6338 | 240 | 0.055 | 0.435 | 52.552 | 52.911 | 0.3 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | cx-agent | 1 | yes | 4 | 4 | 27282 | 2318 | 6822 | 404 | 0.069 | 0.380 | 74.796 | 72.500 | 0.3 s |  |
| multi-file-global-not-declared | medium | multi-file | no | cx-agent | 1 | yes | 4 | 4 | 27790 | 1890 | 6950 | 297 | 0.069 | 0.386 | 63.570 | 68.095 | 0.3 s |  |
| multi-file-redeclared-main | easy | multi-file | no | cx-agent | 1 | yes | 4 | 4 | 25437 | 1622 | 6361 | 230 | 0.064 | 0.358 | 57.338 | 69.915 | 0.3 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | cx-agent | 1 | yes | 4 | 4 | 32040 | 2538 | 8011 | 459 | 0.072 | 0.498 | 69.934 | 75.448 | 0.3 s |  |
| organize-files-partial-rename | medium | organize-files | no | cx-agent | 1 | yes | 4 | 6 | 31138 | 2727 | 7786 | 506 | 0.061 | 0.650 | 52.091 | 77.651 | 0.3 s |  |
| report-false-tests-line | medium | report | no | cx-agent | 1 | yes | 4 | 4 | 27117 | 1529 | 6781 | 207 | 0.053 | 0.357 | 57.349 | 53.672 | 0.2 s |  |
| report-missing-tests-line | hard | report | no | cx-agent | 1 | yes | 4 | 5 | 29883 | 1807 | 7472 | 276 | 1.093 | 0.524 | 63.528 | 55.129 | 0.3 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | cx-agent | 1 | yes | 4 | 4 | 25506 | 1658 | 6378 | 239 | 0.058 | 0.386 | 55.506 | 52.637 | 0.3 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | cx-agent | 1 | yes | 4 | 4 | 29083 | 2166 | 7273 | 366 | 0.063 | 0.432 | 55.467 | 67.549 | 0.3 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | cx-agent | 1 | yes | 4 | 4 | 29232 | 2164 | 7310 | 366 | 0.077 | 0.400 | 68.832 | 72.660 | 0.3 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | cx-agent | 1 | yes | 4 | 4 | 27998 | 2042 | 7001 | 335 | 0.056 | 0.408 | 54.898 | 63.009 | 0.3 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | cx-agent | 1 | yes | 4 | 4 | 31562 | 2424 | 7892 | 431 | 0.054 | 0.399 | 67.509 | 60.848 | 0.3 s |  |
| write-program-guessed-language | medium | write-program | no | cx-agent | 1 | yes | 4 | 4 | 31590 | 2480 | 7900 | 445 | 0.062 | 2.215 | 51.680 | 67.406 | 0.3 s |  |
| write-program-no-file-written | medium | write-program | no | cx-agent | 1 | yes | 4 | 4 | 31046 | 2348 | 7763 | 411 | 0.071 | 0.427 | 63.168 | 82.499 | 0.3 s |  |
| write-program-string-ops | medium | write-program | no | cx-agent | 1 | yes | 4 | 4 | 31333 | 2429 | 7834 | 432 | 0.078 | 0.704 | 51.203 | 53.550 | 0.3 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | cx-agent | 1 | yes | 4 | 4 | 36726 | 3094 | 9184 | 599 | 0.075 | 0.558 | 55.642 | 57.849 | 0.3 s |  |
| write-script-integer-conversion | hard | write-script | no | cx-agent | 1 | yes | 4 | 4 | 30862 | 2276 | 7717 | 394 | 0.056 | 0.390 | 56.920 | 67.382 | 0.3 s |  |
| write-script-overwrote-input-data | hard | write-script | no | cx-agent | 1 | yes | 4 | 4 | 36826 | 3073 | 9208 | 593 | 0.081 | 0.498 | 53.591 | 73.679 | 0.3 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| cx-agent | 22 of 22 | 4 of 4 | 10 of 10 | 8 of 8 | 4 of 4 | 4 of 4 | 4 of 4 | 1 of 1 | 1 of 1 | 3 of 3 | 2 of 2 | 3 of 3 |

zclaw is not run: it has no file tools.

summary cx-agent: solved 22 of 22 tasks; easy 4 of 4, medium 10 of 10, hard 8 of 8; write-program 4 of 4, fix-bug 4 of 4, run-and-debug 4 of 4, organize-files 1 of 1, follow-instructions 1 of 1, write-script 3 of 3, report 2 of 2, multi-file 3 of 3
