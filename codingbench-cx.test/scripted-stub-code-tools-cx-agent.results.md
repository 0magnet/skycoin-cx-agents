# Coding benchmark run

Model: the scripted stub (solution.json of each task) in the anthropic format
Recorded: 2026-12-02 15:51 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | cx-agent | 1 | yes | 5 | 7 | 33829 | 2006 | 8459 | 281 | 0.084 | 0.617 | 65.689 | 65.694 | 0.3 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | cx-agent | 1 | yes | 3 | 3 | 17459 | 1117 | 4366 | 147 | 0.029 | 0.296 | 46.201 | 39.484 | 0.2 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | cx-agent | 1 | yes | 4 | 4 | 25400 | 1491 | 6351 | 197 | 0.051 | 0.421 | 61.514 | 58.584 | 0.3 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | cx-agent | 1 | yes | 3 | 3 | 17628 | 1139 | 4408 | 154 | 0.027 | 0.332 | 39.317 | 47.498 | 0.2 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | cx-agent | 1 | yes | 4 | 4 | 24484 | 1428 | 6122 | 181 | 0.068 | 0.408 | 40.577 | 56.283 | 0.3 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | cx-agent | 1 | yes | 4 | 7 | 31313 | 2225 | 7829 | 380 | 0.065 | 0.603 | 60.277 | 79.219 | 0.3 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | cx-agent | 1 | yes | 3 | 3 | 20212 | 1620 | 5054 | 273 | 0.031 | 0.334 | 41.997 | 60.992 | 0.2 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | cx-agent | 1 | yes | 3 | 3 | 17639 | 1157 | 4411 | 157 | 0.074 | 0.388 | 46.695 | 61.272 | 0.3 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | cx-agent | 1 | yes | 4 | 4 | 26351 | 1802 | 6590 | 275 | 0.051 | 0.515 | 70.273 | 62.023 | 0.3 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | cx-agent | 1 | yes | 4 | 5 | 30269 | 2561 | 7568 | 465 | 0.050 | 0.430 | 51.471 | 70.118 | 0.3 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | cx-agent | 1 | yes | 3 | 3 | 19413 | 1508 | 4854 | 245 | 0.030 | 0.263 | 47.837 | 60.540 | 0.3 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | cx-agent | 1 | yes | 3 | 3 | 17873 | 1222 | 4469 | 174 | 0.036 | 0.318 | 36.422 | 47.658 | 0.2 s |  |
| organize-files-copy-template | easy | organize-files | no | cx-agent | 1 | yes | 5 | 5 | 32034 | 1898 | 8011 | 255 | 0.071 | 0.392 | 66.925 | 54.043 | 0.3 s |  |
| organize-files-move-function | medium | organize-files | no | cx-agent | 1 | yes | 6 | 6 | 42213 | 2402 | 10557 | 337 | 1.263 | 0.613 | 70.965 | 52.287 | 0.3 s |  |
| organize-files-rename-global | medium | organize-files | no | cx-agent | 1 | yes | 4 | 5 | 26942 | 1862 | 6737 | 290 | 0.050 | 0.367 | 57.692 | 55.101 | 0.3 s |  |
| organize-files-split-into-library | hard | organize-files | no | cx-agent | 1 | yes | 5 | 8 | 44009 | 3364 | 11005 | 621 | 0.131 | 0.847 | 69.590 | 66.487 | 0.3 s |  |
| report-change-one-setting | medium | report | no | cx-agent | 1 | yes | 4 | 4 | 26479 | 1389 | 6621 | 172 | 0.060 | 0.400 | 83.169 | 53.880 | 0.3 s |  |
| report-fix-and-changelog | hard | report | no | cx-agent | 1 | yes | 4 | 6 | 29638 | 1728 | 7410 | 257 | 0.062 | 0.477 | 43.129 | 65.067 | 0.2 s |  |
| report-fix-typo | easy | report | no | cx-agent | 1 | yes | 3 | 3 | 18653 | 1018 | 4665 | 123 | 0.029 | 0.262 | 56.556 | 37.603 | 0.3 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | cx-agent | 1 | yes | 4 | 6 | 28791 | 1897 | 7199 | 297 | 0.055 | 0.454 | 79.385 | 59.015 | 0.3 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | cx-agent | 1 | yes | 4 | 5 | 26289 | 1551 | 6573 | 212 | 0.056 | 0.399 | 63.608 | 47.083 | 0.3 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | cx-agent | 1 | yes | 4 | 5 | 27817 | 1810 | 6955 | 276 | 0.058 | 0.398 | 56.526 | 54.322 | 0.2 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | cx-agent | 1 | yes | 5 | 5 | 33706 | 1785 | 8429 | 227 | 0.075 | 0.409 | 69.182 | 50.571 | 0.3 s |  |
| write-program-fizzbuzz | easy | write-program | no | cx-agent | 1 | yes | 3 | 3 | 19463 | 1499 | 4867 | 243 | 1.926 | 0.336 | 66.082 | 63.978 | 0.3 s |  |
| write-program-hello | easy | write-program | no | cx-agent | 1 | yes | 3 | 3 | 17845 | 1173 | 4462 | 162 | 0.035 | 0.290 | 33.157 | 40.910 | 0.2 s |  |
| write-program-primes-below-30 | medium | write-program | no | cx-agent | 1 | yes | 3 | 3 | 20150 | 1608 | 5039 | 270 | 0.036 | 0.280 | 48.882 | 52.810 | 0.2 s |  |
| write-program-sort-ints | hard | write-program | no | cx-agent | 1 | yes | 3 | 3 | 22542 | 2020 | 5637 | 374 | 0.037 | 0.328 | 42.758 | 64.229 | 0.3 s |  |
| write-program-square-function | medium | write-program | no | cx-agent | 1 | yes | 4 | 6 | 27708 | 1924 | 6928 | 305 | 0.051 | 0.430 | 54.029 | 52.350 | 0.3 s |  |
| write-script-count-lines | easy | write-script | no | cx-agent | 1 | yes | 3 | 3 | 20601 | 1504 | 5151 | 245 | 0.026 | 0.402 | 62.209 | 54.780 | 0.3 s |  |
| write-script-filter-errors | medium | write-script | no | cx-agent | 1 | yes | 3 | 3 | 23125 | 1971 | 5783 | 361 | 0.036 | 0.301 | 41.035 | 55.691 | 0.3 s |  |
| write-script-sum-by-name | hard | write-script | no | cx-agent | 1 | yes | 3 | 3 | 27139 | 2622 | 6785 | 523 | 0.043 | 0.501 | 48.531 | 62.899 | 0.3 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| cx-agent | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 | 0 of 0 |

zclaw is not run: it has no file tools.

summary cx-agent: solved 31 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 7 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 3 of 3, report 3 of 3, multi-file 0 of 0
