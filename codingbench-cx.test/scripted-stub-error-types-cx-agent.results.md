# Coding benchmark run

Model: the scripted stub (solution.json of each task) in the anthropic format
Recorded: 2026-12-02 15:51 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in (estimated) | Tokens out (estimated) | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-const-not-supported | easy | fix-bug | no | cx-agent | 1 | yes | 3 | 2 | 16347 | 1298 | 4087 | 193 | 0.029 | 0.232 | 44.744 | 4.090 | 0.2 s |  |
| fix-bug-off-by-one-edge-cases | medium | fix-bug | no | cx-agent | 1 | yes | 3 | 2 | 17405 | 1536 | 4353 | 253 | 0.034 | 0.265 | 54.284 | 6.051 | 0.2 s |  |
| fix-bug-shared-slice-row | hard | fix-bug | no | cx-agent | 1 | yes | 3 | 2 | 17997 | 1582 | 4500 | 264 | 0.024 | 0.287 | 37.365 | 5.734 | 0.2 s |  |
| fix-bug-stale-library-names | easy | fix-bug | no | cx-agent | 1 | yes | 3 | 2 | 15419 | 1140 | 3856 | 154 | 0.025 | 0.214 | 36.850 | 3.631 | 0.2 s |  |
| follow-instructions-forbidden-literal | medium | follow-instructions | no | cx-agent | 1 | yes | 3 | 2 | 16409 | 1256 | 4103 | 183 | 0.090 | 0.469 | 55.749 | 4.911 | 0.3 s |  |
| multi-file-global-not-declared | medium | multi-file | no | cx-agent | 1 | yes | 3 | 2 | 16959 | 1231 | 4242 | 176 | 0.023 | 0.234 | 31.216 | 6.021 | 0.2 s |  |
| multi-file-redeclared-main | easy | multi-file | no | cx-agent | 1 | yes | 3 | 2 | 15445 | 1093 | 3862 | 142 | 0.029 | 0.244 | 39.035 | 3.674 | 0.2 s |  |
| multi-file-struct-in-another-file | hard | multi-file | no | cx-agent | 1 | yes | 3 | 2 | 19749 | 1814 | 4939 | 322 | 0.029 | 0.287 | 34.659 | 5.467 | 0.2 s |  |
| organize-files-partial-rename | medium | organize-files | no | cx-agent | 1 | yes | 3 | 4 | 18973 | 2049 | 4744 | 381 | 0.027 | 0.333 | 45.299 | 6.830 | 0.2 s |  |
| report-false-tests-line | medium | report | no | cx-agent | 1 | yes | 3 | 2 | 16803 | 1142 | 4202 | 154 | 0.028 | 0.316 | 56.296 | 4.851 | 0.2 s |  |
| report-missing-tests-line | hard | report | no | cx-agent | 1 | yes | 3 | 3 | 18534 | 1398 | 4634 | 218 | 0.027 | 0.266 | 30.869 | 4.839 | 0.2 s |  |
| run-and-debug-missing-import | easy | run-and-debug | no | cx-agent | 1 | yes | 3 | 2 | 15546 | 1190 | 3888 | 166 | 0.049 | 0.398 | 48.896 | 6.671 | 0.2 s |  |
| run-and-debug-several-rounds | hard | run-and-debug | no | cx-agent | 1 | yes | 3 | 2 | 17948 | 1591 | 4488 | 266 | 0.029 | 0.302 | 52.921 | 4.677 | 0.2 s |  |
| run-and-debug-skipped-run-after-edit | hard | run-and-debug | no | cx-agent | 1 | yes | 3 | 2 | 18075 | 1649 | 4520 | 281 | 0.032 | 0.304 | 37.263 | 6.247 | 0.2 s |  |
| run-and-debug-struct-literal-forms | medium | run-and-debug | no | cx-agent | 1 | yes | 3 | 2 | 17209 | 1518 | 4303 | 248 | 2.514 | 0.306 | 50.929 | 6.939 | 0.2 s |  |
| write-program-compound-assign-computed-index | medium | write-program | no | cx-agent | 1 | yes | 3 | 2 | 19701 | 1893 | 4926 | 342 | 0.026 | 0.264 | 39.306 | 6.734 | 0.2 s |  |
| write-program-guessed-language | medium | write-program | no | cx-agent | 1 | yes | 3 | 2 | 19684 | 1894 | 4922 | 342 | 0.045 | 0.406 | 50.920 | 6.169 | 0.2 s |  |
| write-program-no-file-written | medium | write-program | no | cx-agent | 1 | yes | 3 | 2 | 19323 | 1728 | 4832 | 300 | 0.031 | 0.389 | 83.143 | 8.336 | 0.3 s |  |
| write-program-string-ops | medium | write-program | no | cx-agent | 1 | yes | 3 | 2 | 19524 | 1917 | 4882 | 348 | 0.047 | 0.290 | 39.918 | 7.192 | 0.2 s |  |
| write-script-empty-and-malformed-lines | hard | write-script | no | cx-agent | 1 | yes | 3 | 2 | 23226 | 2577 | 5807 | 513 | 0.088 | 0.570 | 50.339 | 9.931 | 0.2 s |  |
| write-script-integer-conversion | hard | write-script | no | cx-agent | 1 | yes | 3 | 2 | 19250 | 1760 | 4814 | 309 | 0.027 | 0.255 | 38.938 | 6.919 | 0.2 s |  |
| write-script-overwrote-input-data | hard | write-script | no | cx-agent | 1 | yes | 3 | 2 | 23321 | 2550 | 5831 | 506 | 0.062 | 0.575 | 50.106 | 7.125 | 0.2 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report | multi-file |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| cx-agent | 22 of 22 | 4 of 4 | 10 of 10 | 8 of 8 | 4 of 4 | 4 of 4 | 4 of 4 | 1 of 1 | 1 of 1 | 3 of 3 | 2 of 2 | 3 of 3 |

zclaw is not run: it has no file tools.

summary cx-agent: solved 22 of 22 tasks; easy 4 of 4, medium 10 of 10, hard 8 of 8; write-program 4 of 4, fix-bug 4 of 4, run-and-debug 4 of 4, organize-files 1 of 1, follow-instructions 1 of 1, write-script 3 of 3, report 2 of 2, multi-file 3 of 3
