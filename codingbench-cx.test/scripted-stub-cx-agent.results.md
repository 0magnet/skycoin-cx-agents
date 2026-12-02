# Coding benchmark run

Model: the scripted stub (solution.json of each task) in the anthropic format
Recorded: 2026-12-02 15:50 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | cx-agent | 1 | yes | 4 | 5 | 22045 | 1520 | 5513 | 204 | 0.046 | 0.404 | 63.617 | 3.893 | 0.2 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | cx-agent | 1 | yes | 2 | 1 | 9290 | 676 | 2324 | 81 | 0.009 | 0.137 | 32.514 | 0.528 | 0.2 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | cx-agent | 1 | yes | 3 | 2 | 15475 | 1009 | 3869 | 121 | 0.023 | 0.303 | 46.144 | 0.689 | 0.2 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | cx-agent | 1 | yes | 2 | 1 | 9400 | 706 | 2351 | 89 | 0.011 | 0.178 | 27.874 | 0.539 | 0.2 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | cx-agent | 1 | yes | 3 | 2 | 14872 | 999 | 3719 | 118 | 0.022 | 0.207 | 29.754 | 0.647 | 0.2 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | cx-agent | 1 | yes | 3 | 5 | 19235 | 1820 | 4810 | 323 | 0.026 | 0.462 | 49.655 | 4.216 | 0.2 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | cx-agent | 1 | yes | 2 | 1 | 10922 | 1031 | 2731 | 170 | 0.010 | 0.191 | 40.195 | 0.603 | 0.2 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | cx-agent | 1 | yes | 2 | 1 | 9389 | 677 | 2348 | 81 | 0.020 | 0.152 | 26.705 | 0.555 | 0.2 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | cx-agent | 1 | yes | 3 | 2 | 15996 | 1155 | 4001 | 157 | 0.026 | 0.291 | 45.820 | 0.753 | 0.2 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | cx-agent | 1 | yes | 3 | 3 | 18265 | 1662 | 4567 | 284 | 1.144 | 0.312 | 47.596 | 0.814 | 0.2 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | cx-agent | 1 | yes | 2 | 1 | 10419 | 912 | 2605 | 140 | 0.023 | 0.154 | 31.303 | 0.815 | 0.2 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | cx-agent | 1 | yes | 2 | 1 | 9457 | 697 | 2365 | 87 | 0.018 | 0.255 | 30.878 | 0.989 | 0.2 s |  |
| organize-files-copy-template | easy | organize-files | no | cx-agent | 1 | yes | 4 | 3 | 20973 | 1422 | 5245 | 180 | 0.043 | 0.365 | 55.274 | 0.794 | 0.2 s |  |
| organize-files-move-function | medium | organize-files | no | cx-agent | 1 | yes | 5 | 4 | 29203 | 1807 | 7302 | 233 | 0.067 | 0.499 | 89.837 | 6.621 | 0.2 s |  |
| organize-files-rename-global | medium | organize-files | no | cx-agent | 1 | yes | 3 | 3 | 16408 | 1247 | 4103 | 181 | 0.023 | 0.272 | 36.833 | 0.771 | 0.2 s |  |
| organize-files-split-into-library | hard | organize-files | no | cx-agent | 1 | yes | 4 | 6 | 29355 | 2242 | 7339 | 385 | 0.051 | 0.497 | 61.903 | 4.822 | 0.2 s |  |
| report-change-one-setting | medium | report | no | cx-agent | 1 | yes | 3 | 2 | 16150 | 963 | 4039 | 109 | 0.025 | 0.217 | 32.359 | 0.619 | 0.2 s |  |
| report-fix-and-changelog | hard | report | no | cx-agent | 1 | yes | 3 | 4 | 18336 | 1320 | 4585 | 199 | 0.023 | 0.298 | 49.100 | 0.838 | 0.2 s |  |
| report-fix-typo | easy | report | no | cx-agent | 1 | yes | 2 | 1 | 10094 | 631 | 2524 | 70 | 0.020 | 0.166 | 37.671 | 0.563 | 0.2 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | cx-agent | 1 | yes | 3 | 4 | 17629 | 1462 | 4408 | 233 | 0.030 | 0.278 | 36.572 | 0.846 | 0.2 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | cx-agent | 1 | yes | 3 | 3 | 16110 | 1095 | 4029 | 142 | 0.024 | 0.248 | 36.077 | 0.794 | 0.2 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | cx-agent | 1 | yes | 3 | 3 | 16973 | 1134 | 4244 | 152 | 0.024 | 0.275 | 54.977 | 0.846 | 0.2 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | cx-agent | 1 | yes | 4 | 3 | 22233 | 1341 | 5559 | 159 | 0.116 | 0.538 | 54.507 | 1.388 | 0.2 s |  |
| write-program-fizzbuzz | easy | write-program | no | cx-agent | 1 | yes | 2 | 1 | 10477 | 976 | 2620 | 156 | 0.013 | 0.199 | 35.023 | 0.639 | 0.2 s |  |
| write-program-hello | easy | write-program | no | cx-agent | 1 | yes | 2 | 1 | 9538 | 718 | 2385 | 92 | 0.010 | 0.150 | 24.325 | 0.592 | 0.2 s |  |
| write-program-primes-below-30 | medium | write-program | no | cx-agent | 1 | yes | 2 | 1 | 10905 | 1088 | 2727 | 184 | 0.010 | 0.195 | 31.618 | 0.716 | 0.2 s |  |
| write-program-sort-ints | hard | write-program | no | cx-agent | 1 | yes | 2 | 1 | 12356 | 1465 | 3089 | 279 | 0.026 | 0.193 | 34.948 | 2.700 | 0.2 s |  |
| write-program-square-function | medium | write-program | no | cx-agent | 1 | yes | 3 | 4 | 16905 | 1484 | 4227 | 239 | 0.025 | 0.311 | 41.564 | 0.994 | 0.2 s |  |
| write-script-count-lines | easy | write-script | no | cx-agent | 1 | yes | 2 | 1 | 11253 | 1014 | 2814 | 166 | 0.015 | 0.253 | 21.717 | 2.195 | 0.1 s |  |
| write-script-filter-errors | medium | write-script | no | cx-agent | 1 | yes | 2 | 1 | 12762 | 1435 | 3191 | 271 | 0.014 | 0.264 | 27.419 | 2.518 | 0.2 s |  |
| write-script-sum-by-name | hard | write-script | no | cx-agent | 1 | yes | 2 | 1 | 15235 | 2106 | 3809 | 439 | 0.015 | 0.247 | 37.872 | 3.701 | 0.2 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| cx-agent | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 | 0 of 0 |

zclaw is not run: it has no file tools.

summary cx-agent: solved 31 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 7 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 3 of 3, report 3 of 3, multi-file 0 of 0
