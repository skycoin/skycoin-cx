# Test inventory summary

Inventory of every test in seven repositories, classified for the 2026-12-05 decision (unit tests deleted, functional and integration tests stay). Read only: no test was changed. Sources are fresh shallow clones of the default branches (skycoin-cx-agents is `main` as cloned, not `names-microagents-tools`).

CSV files are in this folder, one per repository, header `repository,language,package_or_folder,file,line,test_name,class,confidence,what_it_checks,covered_elsewhere`.

## How the rows were made

- Go: every `func Test*`, `Benchmark*`, `Fuzz*`, `Example*` in `*_test.go`, found with go/ast (no vendor). One row per function, table-driven tests are one row. `TestMain` is counted as a test function and classed trivial, it is a setup hook and not a test. Benchmarks are classed by what they exercise and their text starts with "Benchmark (no assertion)".
- CX and other: skycoin-cx has one row per `.cx` file or script under `tests/` (all are run by `TestExecutionRecords` or are listed there as excluded, and 585 of them are also in the `cxtest` runner of `t1-cx-tools-programtest/program-test-run.go`, `line` is the runner line, 0 when none), the three generated families of that runner, and the `check-*.sh` scripts. The agent repositories keep a scenario as 3 to 12 fixture files with one prefix (`pair-read_file-then-edit_file.inbound.txt`, `.tape.txt`, `.expected-output.txt`), so there is **one row per scenario**, and one row per codingbench or imagebench task and per recorded run set. Emulator and browser tests are one row per test folder. This is a deliberate departure from one row per file, because per file would give about 18000 rows of fixtures.
- Class criteria used. unit is a function of an internal package called with hand-built inputs, including the exported functions of a package that only other packages of the same repository call. functional is a public entry point a real caller uses: a CLI or cx command in process, running CX or Forth source and checking output, an HTTP handler, the `Run` or `ProgramRun` entries. integration is several processes or components: built binaries, real sockets, httptest servers with a client, a browser, an emulator, wasm under Node, replay of whole sessions. trivial is no assertion, a constant compared with its literal, or a setup hook.
- Bodies were read for the ambiguous groups and per-file rules were applied to the rest, so confidence is `medium` where a rule decided from a file read and `low` where the class is a judgement call (240 rows in skycoin-cx, 77 in skycoin-cx-agents, 69 in skycoin-cx-playground-android, 1 in skycoin-cx-playground). Process and socket use was found by following helper calls inside the package (exec, net, httptest), so a few classes follow that automatic signal.
- `covered_elsewhere`: for skycoin-cx I named the `cxtest` CX programs or the Go functional or integration test that exercise the same behavior, by reading the package and the test names of `tests/`. Entries ending in `partial` cover the area only in part. For the other repositories I named a test only where the same package or end to end test clearly goes through the code. Entries that start with `possibly` come from a mechanical check that a functional or integration test calls the same long name, they are a lead and not proof. `none` means no test was found, so a replacement is needed before deletion.
- Not counted as tests: Go oracle programs in `skywire-cx` (`noise/oracle`, `dmsg/oracle`), the recorded outputs `tests/execution-records/*.out`, run results of `codingbench-cx.results`, and `microagents-cx.tools/run-tests.cx` itself (the runner). The 13 static repository guards `check-*.sh` of skycoin-cx (tiers, inits, interfaces, names, panics, recovers and the like) are classed functional with confidence medium and described as lint style guards. They are not behavior tests and should not be deleted with the unit tests.
- Duplicates: `skycoin-cx-playground-android` holds copies of the micro agent test sets and of `microagents-cx.tools` (same test names as in `skycoin-cx-agents`), so those rows count twice across the repositories.

Generated 2026-12-05 from fresh shallow clones of the default branches. Read only, no test was changed.

## Counts by class, all repositories

| repository | trivial | unit | functional | integration | total |
|---|---|---|---|---|---|
| skycoin-cx | 33 | 340 | 921 | 59 | 1353 |
| skycoin-cx-agents | 2 | 73 | 78 | 354 | 507 |
| skycoin-cx-fiber | 1 | 4 | 0 | 9 | 14 |
| skycoin-cx-playground | 0 | 0 | 3 | 38 | 41 |
| skycoin-cx-forth | 0 | 23 | 21 | 9 | 53 |
| skycoin-cx-playground-android | 0 | 58 | 123 | 430 | 611 |
| skywire-cx | 0 | 0 | 8 | 8 | 16 |
| **total** | 36 | 498 | 1154 | 907 | 2595 |

Unit and trivial tests with `covered_elsewhere=none`: **243**.

## Per repository

### skycoin-cx

Rows (files) by class. Total rows 1353, low confidence rows 240.

| language | trivial | unit | functional | integration | total |
|---|---|---|---|---|---|
| cx | 0 (0) | 0 (0) | 768 (768) | 7 (7) | 775 |
| go | 33 (31) | 340 (114) | 140 (52) | 46 (23) | 559 |
| script | 0 (0) | 0 (0) | 13 (13) | 6 (6) | 19 |
| **all** | **33 (31)** | **340 (114)** | **921 (833)** | **59 (36)** | **1353** |

### skycoin-cx-agents

Rows (files) by class. Total rows 507, low confidence rows 77.

| language | trivial | unit | functional | integration | total |
|---|---|---|---|---|---|
| cx | 0 (0) | 1 (1) | 58 (58) | 305 (305) | 364 |
| go | 2 (2) | 72 (24) | 20 (16) | 47 (26) | 141 |
| script | 0 (0) | 0 (0) | 0 (0) | 2 (2) | 2 |
| **all** | **2 (2)** | **73 (25)** | **78 (74)** | **354 (333)** | **507** |

### skycoin-cx-fiber

Rows (files) by class. Total rows 14, low confidence rows 0.

| language | trivial | unit | functional | integration | total |
|---|---|---|---|---|---|
| go | 1 (1) | 4 (1) | 0 (0) | 9 (2) | 14 |
| **all** | **1 (1)** | **4 (1)** | **0 (0)** | **9 (2)** | **14** |

### skycoin-cx-playground

Rows (files) by class. Total rows 41, low confidence rows 1.

| language | trivial | unit | functional | integration | total |
|---|---|---|---|---|---|
| go | 0 (0) | 0 (0) | 3 (1) | 0 (0) | 3 |
| other | 0 (0) | 0 (0) | 0 (0) | 37 (37) | 37 |
| script | 0 (0) | 0 (0) | 0 (0) | 1 (1) | 1 |
| **all** | **0 (0)** | **0 (0)** | **3 (1)** | **38 (38)** | **41** |

### skycoin-cx-forth

Rows (files) by class. Total rows 53, low confidence rows 0.

| language | trivial | unit | functional | integration | total |
|---|---|---|---|---|---|
| go | 0 (0) | 23 (9) | 21 (9) | 9 (4) | 53 |
| **all** | **0 (0)** | **23 (9)** | **21 (9)** | **9 (4)** | **53** |

### skycoin-cx-playground-android

Rows (files) by class. Total rows 611, low confidence rows 69.

| language | trivial | unit | functional | integration | total |
|---|---|---|---|---|---|
| cx | 0 (0) | 0 (0) | 60 (60) | 320 (320) | 380 |
| go | 0 (0) | 58 (19) | 63 (31) | 52 (30) | 173 |
| other | 0 (0) | 0 (0) | 0 (0) | 41 (41) | 41 |
| script | 0 (0) | 0 (0) | 0 (0) | 17 (17) | 17 |
| **all** | **0 (0)** | **58 (19)** | **123 (91)** | **430 (408)** | **611** |

### skywire-cx

Rows (files) by class. Total rows 16, low confidence rows 4.

| language | trivial | unit | functional | integration | total |
|---|---|---|---|---|---|
| cx | 0 (0) | 0 (0) | 8 (8) | 8 (8) | 16 |
| **all** | **0 (0)** | **0 (0)** | **8 (8)** | **8 (8)** | **16** |


## Unit and trivial tests with no other coverage (covered_elsewhere=none)

These need a replacement functional or integration test before they are deleted. `TestMain` hooks and child process bodies are included and need none.

### skycoin-cx (168)

- `t0-cx-core-assert/assert-condition-crash_test.go`: TestAssertCrashChild, TestAssertTrueReturns
- `t0-cx-core-digest/cxhash_portable_test.go`: TestCxHashPortable
- `t0-cx-core-digest/cx-hash-new_test.go`: TestCxHashSumThenWrite
- `t0-cx-core-gidtag/gid-tag-table_test.go`: TestRangeTable, TestTableTags
- `t0-cx-core-textsections/textsections_test.go`: TestTextSectionsReadErrors, TestTextSectionsRoundTrip
- `t0-cx-library-filetable/file-table_test.go`: TestFileSyncAllocs
- `t0-cx-tools-benchmarkserialize/benchmark-serialize-write_test.go`: TestStructsSerializeToBytes, TestWriteFileMode
- `t0-cx-tools-interfacecheck/interface-embedding-check_test.go`: TestEmbeds
- `t0-cx-tools-names/check_test.go`: TestNameCheckCompare, TestNameCheckDirectoryFinding, TestNameCheckFindingsExternalTest, TestNameCheckUnqualifiedWord, TestNameFinding, TestNameFindingPackageLevel, TestNameWords
- `t0-cx-tools-names/main_test.go`: TestNameRowsWrite
- `t0-cx-tools-packagestore/bolt-database_test.go`: TestAddGet, TestDatabaseAtGivenPathHeldOpen, TestEmptyKey, TestGetMissingKey, TestInitNeedsPath
- `t0-cx-tools-packagestore/bolt-database-setup_test.go`: TestMain
- `t0-cx-tools-strhot/string-hot-path-check_test.go`: TestBuildTagsCxfx, TestReadCodesBoundary, TestReport, TestReporterNotWalked, TestScanFile
- `t1-cx-core-objmodel/gid-compose_test.go`: TestGidAssertChild, TestGidAssertFailureReturnsOnAWellFormedGid, TestGidMasks, TestGidRoundTrip
- `t1-cx-core-opcodetable/library-table_test.go`: TestLibraryFunctionLiveNameBytes, TestLibraryTablesConsistent
- `t1-cx-core-opcodetable/opcode-lifecycle-table_test.go`: TestLanguageVersionReassignable, TestLanguageVersionValid, TestOpcodeLifecycleHistoryMatchesTable, TestOpcodeLifecycleTableConsistent, TestOpcodeLifecycleTableMatchesCSV, TestOpcodeRenameTableConsistent, TestParseOpsBoundTheConversions
- `t1-cx-library-networkbatch/net-batch-state_test.go`: TestNetAddressAppend, TestNetPayloadQuote, TestNetTimerWheel
- `t1-cx-tools-packageloader/main_test.go`: TestMain
- `t10-cx-tools-repl/repl-eval_test.go`: TestMain
- `t11-cx-command-cx/build-core-cache_test.go`: TestBuildCoreFindArchiveOtherPlatform, TestBuildCoreFindOrder, TestBuildCoreGiven, TestModuleVersionDevel
- `t11-cx-command-cx/build-llvm_test.go`: TestLlvmOpcodeFacts
- `t11-cx-command-cx/build-llvm-tinygo-link_test.go`: TestBuildLlvmLinkerChoose, TestBuildLlvmTinygoSchedulerArgs, TestBuildLlvmTinygoTripleClang
- `t11-cx-command-cx/workspace-source-directory_test.go`: TestWorkspaceSourceDirectoryFlagFirst, TestWorkspaceSourceDirectoryWithoutUser
- `t11-cx-command-cx/program-run-setup_test.go`: TestMain
- `t11-cx-command-cx/trace-file-writer_test.go`: TestTraceOffWrapsNothing, TestTraceOnWrapsTheProvider
- `t11-cx-command-cx/version-build-info_test.go`: TestVersionWithoutVcs
- `t2-cx-core-opcodegen/inline-case-generate_test.go`: TestInlineCase
- `t2-cx-core-stringpool/string-pool-intern_test.go`: TestStringPoolAssertChild
- `t2-cx-runtime-ir/opcode-name-table_test.go`: TestImageFileMagicBytes
- `t2-cx-tools-packageencoder/package-disk-save_test.go`: TestSavePackageRejectsUnsafeNames
- `t2-cx-tools-packageencoder/package-disk-save-setup_test.go`: TestMain
- `t2-cx-tools-packagegraph/import-graph-setup_test.go`: TestMain
- `t2-cx-tools-packagetree/import-tree-setup_test.go`: TestMain
- `t2-cx-tools-packagetree/import-tree_test.go`: TestAddDependenciesCycle
- `t3-cx-core-ast/cx-argument_mng_test.go`: TestCXArgumentMng, TestCXArgumentMngAssertChild, TestCXArgumentMngAsserts, TestCXArgumentMngGrowth, TestCXArgumentMngOverflow, TestCXArgumentMngRetirement
- `t3-cx-core-ast/cx-argument-debug_mng_test.go`: TestCXArgumentDebugMng, TestCXArgumentDebugMngAssertChild, TestCXArgumentDebugMngAsserts, TestCXArgumentDebugMngGrowth, TestCXArgumentDebugMngOverflow, TestCXArgumentDebugMngRetirement
- `t3-cx-core-ast/cx-atomic-operator_mng_test.go`: TestCXAtomicOperatorMng, TestCXAtomicOperatorMngAssertChild, TestCXAtomicOperatorMngAsserts, TestCXAtomicOperatorMngGrowth, TestCXAtomicOperatorMngOverflow, TestCXAtomicOperatorMngRetirement
- `t3-cx-core-ast/cx-call_mng_test.go`: TestCXCallMng, TestCXCallMngAssertChild, TestCXCallMngAsserts, TestCXCallMngGrowth, TestCXCallMngOverflow, TestCXCallMngRetirement
- `t3-cx-core-ast/cx-expression_mng_test.go`: TestCXExpressionMng, TestCXExpressionMngAssertChild, TestCXExpressionMngAsserts, TestCXExpressionMngGrowth, TestCXExpressionMngOverflow, TestCXExpressionMngRetirement
- `t3-cx-core-ast/cx-function_mng_test.go`: TestCXFunctionMng, TestCXFunctionMngAssertChild, TestCXFunctionMngAsserts, TestCXFunctionMngGrowth, TestCXFunctionMngOverflow, TestCXFunctionMngRetirement
- `t3-cx-core-ast/cx-ir-state_test.go`: TestCxIrState, TestCxIrStateAssert, TestCxIrStateAssertChild
- `t3-cx-core-ast/cx-line_mng_test.go`: TestCXLineMng, TestCXLineMngAssertChild, TestCXLineMngAsserts, TestCXLineMngGrowth, TestCXLineMngOverflow, TestCXLineMngRetirement
- `t3-cx-core-ast/cx-native-function_mng_test.go`: TestCXNativeFunctionMng, TestCXNativeFunctionMngAssertChild, TestCXNativeFunctionMngAsserts, TestCXNativeFunctionMngGrowth, TestCXNativeFunctionMngOverflow, TestCXNativeFunctionMngRetirement
- `t3-cx-core-ast/cx-package_mng_test.go`: TestCXPackageMng, TestCXPackageMngAssertChild, TestCXPackageMngAsserts, TestCXPackageMngGrowth, TestCXPackageMngOverflow, TestCXPackageMngRetirement
- `t3-cx-core-ast/cx-program_mng_test.go`: TestCXProgramMng, TestCXProgramMngAssertChild, TestCXProgramMngAsserts, TestCXProgramMngGrowth, TestCXProgramMngOverflow, TestCXProgramMngRetirement
- `t3-cx-core-ast/cx-struct_mng_test.go`: TestCXStructMng, TestCXStructMngAssertChild, TestCXStructMngAsserts, TestCXStructMngGrowth, TestCXStructMngOverflow, TestCXStructMngRetirement
- `t3-cx-core-ast/cx-type-signature_mng_test.go`: TestCXTypeSignatureMng, TestCXTypeSignatureMngAssertChild, TestCXTypeSignatureMngAsserts, TestCXTypeSignatureMngGrowth, TestCXTypeSignatureMngOverflow, TestCXTypeSignatureMngRetirement
- `t3-cx-core-ast/cx-type-signature-array_mng_test.go`: TestCXTypeSignatureArrayMng, TestCXTypeSignatureArrayMngAssertChild, TestCXTypeSignatureArrayMngAsserts, TestCXTypeSignatureArrayMngGrowth, TestCXTypeSignatureArrayMngOverflow, TestCXTypeSignatureArrayMngRetirement
- `t3-cx-core-ast/cx-type-signature-struct_mng_test.go`: TestCXTypeSignatureStructMng, TestCXTypeSignatureStructMngAssertChild, TestCXTypeSignatureStructMngAsserts, TestCXTypeSignatureStructMngGrowth, TestCXTypeSignatureStructMngOverflow, TestCXTypeSignatureStructMngRetirement
- `t3-cx-core-ast/libraries_test.go`: TestLibraryCallSandbox
- `t3-cx-core-ast/source-file-intern_test.go`: TestSourceFileMng, TestSourceFileMngAssert, TestSourceFileMngAssertChild
- `t3-cx-tools-packagecli/package-command-run_test.go`: TestMain
- `t4-cx-compiler-astbuild/constcodes_test.go`: TestConstantsHaveTheirOwnCodes
- `t5-cx-tools-packagefiles/import-files-get-setup_test.go`: TestMain
- `t6-cx-command-core/program_file_test.go`: TestCoreProgramLoadFile
- `t6-cx-compiler-declarationextractor/declaration-extract-setup_test.go`: TestMain
- `t8-cx-compiler-typechecker/declaration-parse-setup_test.go`: TestMain

### skycoin-cx-agents (43)

- `agent-server-cli-main-go/e2e_test.go`: TestMain
- `agent-server-cli-main-go/routes_test.go`: TestGUIRoutesAreCLIRoutes
- `agentserver-go/runs_id_test.go`: TestRunIDMakeOrder
- `agentserver-go/server_test.go`: TestListenCheck, TestPathClean, TestTokenLoad
- `agentserver-go/turnrunner_test.go`: TestMain
- `microagents-cx.tools/backendstore_origin_test.go`: TestOriginGateParse, TestServeAPIKeyRead
- `microagents-cx.tools/backendstore_test.go`: TestListFilesIsFlatAndSorted, TestStubHeadDirective, TestStubRawReply, TestStubSteps
- `microagents-cx.tools/codingbench_chart_test.go`: TestGridPagesKeepsCategoriesWhole, TestPassChartBarsShareOneScale
- `microagents-cx.tools/codingbench_codetools_test.go`: TestCodeToolDefinitionsInPorts, TestCodeToolsRan, TestCodeToolsScriptedStep
- `microagents-cx.tools/codingbench_conditions_test.go`: TestConditionPassesText, TestConditionsNeedOneLabelPerRun
- `microagents-cx.tools/codingbench_harness_test.go`: TestCodeToolParityAcrossHarnesses
- `microagents-cx.tools/codingbench_images_test.go`: TestAnswerChecks, TestNoImageBytesInCX
- `microagents-cx.tools/codingbench_metrics_test.go`: TestComparePercentileIsNearestRank, TestMetricsRowsSumTheRounds, TestPassRatesNeedPassesRunsPerTask, TestStubUsageIsEstimated, TestTapeCostUSDCountsTheCacheTokens
- `microagents-cx.tools/codingbench_oneshot_test.go`: TestModelPricesOpenRouterParse, TestPiFinalReply, TestReportVerify, TestRequestStreamStripAndEvents, TestStubSayAndTextBlocks, TestToolCallForAgent
- `microagents-cx.tools/codingbench_rejudge_test.go`: TestRejudgeRowKeepsOtherCells, TestTapeInboundMessage
- `microagents-cx.tools/codingbench_test.go`: TestChecksOnFiles, TestRunsFolderDefault, TestSummaryCountsPassesOfRepeats
- `microagents-cx.tools/jsonstrict_test.go`: TestStrictJSONCheck
- `t0-cx-agent-cx.test/part-tests.cx`: part-tests
- `t0-cx-tools-cxagent/slotstoregen_test.go`: TestGeneratedOperationsCalled
- `t1-cx-tools-deskrunner/main_test.go`: TestProxyOf

### skycoin-cx-fiber (1)

- `cmd/cx-fiber/main_test.go`: TestMain

### skycoin-cx-playground (0)


### skycoin-cx-forth (0)


### skycoin-cx-playground-android (31)

- `cmd/cxplayground/terminal_test.go`: TestTerminalGridCodesAndWrap, TestTerminalWarningFilter
- `microagents-cx.tools/backendstore_test.go`: TestListFilesIsFlatAndSorted, TestStubHeadDirective, TestStubRawReply, TestStubSteps
- `microagents-cx.tools/codingbench_chart_test.go`: TestGridPagesKeepsCategoriesWhole, TestPassChartBarsShareOneScale
- `microagents-cx.tools/codingbench_codetools_test.go`: TestCodeToolDefinitionsInPorts, TestCodeToolsRan, TestCodeToolsScriptedStep
- `microagents-cx.tools/codingbench_conditions_test.go`: TestConditionPassesText, TestConditionsNeedOneLabelPerRun
- `microagents-cx.tools/codingbench_harness_test.go`: TestCodeToolParityAcrossHarnesses
- `microagents-cx.tools/codingbench_metrics_test.go`: TestComparePercentileIsNearestRank, TestMetricsRowsSumTheRounds, TestPassRatesNeedPassesRunsPerTask, TestStubUsageIsEstimated, TestTapeCostUSDCountsTheCacheTokens
- `microagents-cx.tools/codingbench_oneshot_test.go`: TestModelPricesOpenRouterParse, TestPiFinalReply, TestReportVerify, TestRequestStreamStripAndEvents, TestStubSayAndTextBlocks, TestToolCallForAgent
- `microagents-cx.tools/codingbench_rejudge_test.go`: TestRejudgeRowKeepsOtherCells, TestTapeInboundMessage
- `microagents-cx.tools/codingbench_test.go`: TestChecksOnFiles, TestSummaryCountsPassesOfRepeats
- `microagents-cx.tools/jsonstrict_test.go`: TestStrictJSONCheck
- `tests/no-json-in-core/no_json_test.go`: TestNoEncodingJSONImports

### skywire-cx (0)


## Proposed layout for the kept tests

Two options per repository. Prefix: name each kept Go test `TestFunctional<Subject>` or `TestIntegration<Subject>` (so `go test -run TestIntegration` selects a type). Folder: `<project>.test/functional/` and `<project>.test/integration/`. A Go test cannot move to another folder when it is in `package main` or calls unexported code of its package (lists below), so for Go the prefix is the only option for those, and a folder only suits external `_test` packages and the fixture based tests.

| repository | what it does today | proposal |
|---|---|---|
| skycoin-cx | Go tests sit beside the code in `t<N>-cx-<layer>-<name>/` packages with plain names, no type marker. CX tests are flat in `tests/` (`test-*.cx`, `issue-*.cx`, `examples/`, `deprecated/`), registered by name in `t1-cx-tools-programtest/program-test-run.go`, with name based switches already (`--disable-tests=gui,issue`). Only `make test-wasm`, `check-*.sh` and `test-386` split by host. | Go: prefix (`TestFunctional...`, `TestIntegration...`), because the biggest group, `t11-cx-command-cx`, is package `cx` and uses unexported helpers. CX: `tests/functional/` and `tests/integration/` under `cxtest --wdir`, with the integration ones being the net, osproc, cxshell and wasm programs. `execution-records.txt` is keyed by relative path, so it needs the new paths. |
| skycoin-cx-agents | Go tests beside code. End to end tests are named `*_e2e_test.go` in `agent-server-cli-main-go` (a file name marker for integration). Agent scenarios are fixture sets in `t0-<agent>-cx.test/` named `<scenario>.<kind>.txt`, plus `codingbench-cx/` tasks. | Keep the `<name>.test` folders and add `integration/` (scenarios) and `functional/` (codingbench and imagebench tasks) inside. Go: prefix, since 51 of the 67 kept tests are in `package main`. |
| skycoin-cx-fiber | All 14 Go tests are in `cmd/cx-fiber` (package main) and `fiberchain`. Names start `TestChain...`. | Prefix only. The 9 kept tests are in `package main` and cannot move. |
| skycoin-cx-forth | Go tests next to the code in `forth`, `cxir`, `wire`, `host`, `gateway`, `agent`, plain names. | Prefix. The functional Forth tests use only `forth.Run`, so they can be put into an external `forth_test` package file `functional_test.go` or a `forth/functional/` folder. |
| skycoin-cx-playground | 3 Go tests in `n002_playground`, and one folder per browser test in `browsertest/tests/<name>/` with `steps.txt` and `expect.txt` (all integration, headless Brave). | `browsertest/tests/integration/<name>/`, and a `TestFunctional` prefix for the three handler tests. |
| skycoin-cx-playground-android | Already a folder per test: `tests/<behavior>/` with the type in the name (`-in-emulator`, `-in-app-runtime`, `-on-host`, `-in-process`), plus `desktoptests/<name>/run.sh` and the `*-cx.test` scenario sets. Go tests inside `tests/` folders are separate packages. | `tests/functional/<name>/` and `tests/integration/<name>/`. Needs the `emulator-driver` loader, the `make bundle` glob `tests/*/app` and the `cmd/cxmanifest` bundle paths updated. The `microagents-cx.tools` and `cmd/emulator-driver` tests are `package main` and keep a prefix. |
| skywire-cx | No Go tests. `dmsg-cx/<component>/tests/` holds `test-*.cx`, `interop.sh`, vectors. Makefile targets already split them: `test-*-vectors` and `test-dmsg-objects` against `test-*-interop` and `test-session-interop`. | `tests/functional/` for the vector programs and `tests/integration/` for the interop scripts and their CX peers, per component, with the Makefile paths updated. |

## Go tests that cannot move to another folder

Counted over the tests that stay (functional and integration). "In package main" tests cannot move at all. The unexported list is a lower bound, found from direct calls to unexported functions and types of the package, helpers defined in the test files themselves add more. All unit tests in these packages are deleted anyway, so this only concerns what is kept.

### skycoin-cx

Kept Go tests: 186. Kept tests in `package main`, which cannot move to another folder: 6 tests in 4 files. Kept tests in a normal package that call unexported functions or types of their package: 44 tests in 14 files. Others are in an external `_test` package or use only exported names and can move to a folder.

package main files: `t0-cx-tools-benchmarks/compare-program_test.go` (1), `t0-cx-tools-names/main_test.go` (2), `t3-cx-tools-packagecli/package-command-run_test.go` (2), `t6-cx-command-core/core-run_test.go` (1)

unexported-code files: `t11-cx-command-cx/build-call-graph-report_test.go` (1), `t11-cx-command-cx/build-core-cache_test.go` (1), `t11-cx-command-cx/build-llvm_test.go` (7), `t11-cx-command-cx/build-llvm-tinygo-link_test.go` (1), `t11-cx-command-cx/build-output-default_test.go` (2), `t11-cx-command-cx/chain-packages_test.go` (5), `t11-cx-command-cx/chain-state-damaged_test.go` (1), `t11-cx-command-cx/chain-command_test.go` (15), `t11-cx-command-cx/root-command_test.go` (5), `t11-cx-command-cx/compile-time-if-image_test.go` (2), `t11-cx-command-cx/execution-records_test.go` (1), `t11-cx-command-cx/run-cxir_test.go` (1), `t11-cx-command-cx/runtime-fault-regexp_test.go` (1), `t11-cx-command-cx/runtime-fault_test.go` (1)

### skycoin-cx-agents

Kept Go tests: 67. Kept tests in `package main`, which cannot move to another folder: 51 tests in 30 files. Kept tests in a normal package that call unexported functions or types of their package: 2 tests in 2 files. Others are in an external `_test` package or use only exported names and can move to a folder.

package main files: `agent-server-cli-main-go/cache_e2e_test.go` (1), `agent-server-cli-main-go/cxagent_e2e_test.go` (3), `agent-server-cli-main-go/export_e2e_test.go` (1), `agent-server-cli-main-go/gui_e2e_test.go` (2), `agent-server-cli-main-go/history_e2e_test.go` (1), `agent-server-cli-main-go/images_e2e_test.go` (1), `agent-server-cli-main-go/log_e2e_test.go` (1), `agent-server-cli-main-go/pause_e2e_test.go` (1), `agent-server-cli-main-go/replay_e2e_test.go` (1), `agent-server-cli-main-go/resume_e2e_test.go` (1), `agent-server-cli-main-go/runs_e2e_test.go` (1), `agent-server-cli-main-go/sandbox_e2e_test.go` (2), `imagebench-cx.tools/main_test.go` (2), `microagents-cx.tools/backendstore_origin_test.go` (2), `microagents-cx.tools/backendstore_provider_test.go` (3), `microagents-cx.tools/backendstore_test.go` (1), `microagents-cx.tools/backendstore_trace_test.go` (1), `microagents-cx.tools/codingbench_codetools_test.go` (3), `microagents-cx.tools/codingbench_controls_test.go` (1), `microagents-cx.tools/codingbench_harness_test.go` (7), `microagents-cx.tools/codingbench_images_test.go` (3), `microagents-cx.tools/codingbench_oneshot_test.go` (1), `microagents-cx.tools/codingbench_rejudge_test.go` (3), `microagents-cx.tools/codingbench_test.go` (1), `microagents-cx.tools/jsonstrict_test.go` (2), `t0-cx-tools-cxagent/slotstoregen_test.go` (1), `t0-cx-tools-femtoclaw/slotstoregen_test.go` (1), `t0-cx-tools-mimiclaw/slotstoregen_test.go` (1), `t0-cx-tools-zclaw/slotstoregen_test.go` (1), `t1-cx-tools-deskrunner/main_test.go` (1)

unexported-code files: `agentserver-go/cxfeatures_test.go` (1), `agentserver-go/server_test.go` (1)

### skycoin-cx-fiber

Kept Go tests: 9. Kept tests in `package main`, which cannot move to another folder: 9 tests in 2 files. Kept tests in a normal package that call unexported functions or types of their package: 0 tests in 0 files. Others are in an external `_test` package or use only exported names and can move to a folder.

package main files: `cmd/cx-fiber/main_test.go` (2), `cmd/cx-fiber/node_test.go` (7)

### skycoin-cx-playground

Kept Go tests: 3. Kept tests in `package main`, which cannot move to another folder: 0 tests in 0 files. Kept tests in a normal package that call unexported functions or types of their package: 0 tests in 0 files. Others are in an external `_test` package or use only exported names and can move to a folder.

### skycoin-cx-forth

Kept Go tests: 30. Kept tests in `package main`, which cannot move to another folder: 0 tests in 0 files. Kept tests in a normal package that call unexported functions or types of their package: 0 tests in 0 files. Others are in an external `_test` package or use only exported names and can move to a folder.

### skycoin-cx-playground-android

Kept Go tests: 115. Kept tests in `package main`, which cannot move to another folder: 24 tests in 10 files. Kept tests in a normal package that call unexported functions or types of their package: 0 tests in 0 files. Others are in an external `_test` package or use only exported names and can move to a folder.

package main files: `cmd/emulator-driver/driver_test.go` (2), `microagents-cx.tools/backendstore_provider_test.go` (3), `microagents-cx.tools/backendstore_test.go` (1), `microagents-cx.tools/codingbench_codetools_test.go` (2), `microagents-cx.tools/codingbench_controls_test.go` (1), `microagents-cx.tools/codingbench_harness_test.go` (7), `microagents-cx.tools/codingbench_oneshot_test.go` (1), `microagents-cx.tools/codingbench_rejudge_test.go` (3), `microagents-cx.tools/codingbench_test.go` (1), `microagents-cx.tools/jsonstrict_test.go` (3)

### skywire-cx

Kept Go tests: 0. Kept tests in `package main`, which cannot move to another folder: 0 tests in 0 files. Kept tests in a normal package that call unexported functions or types of their package: 0 tests in 0 files. Others are in an external `_test` package or use only exported names and can move to a folder.

