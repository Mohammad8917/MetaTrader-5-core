
MetaTrader-5
│
├── README.md
├── LICENSE
├── go.mod
├── go.sum
├── Makefile
├── .gitignore
├── .gitattributes
├── .env.example
├── .gitleaksignore
├── .editorconfig
├── .golangci.yml
├── .air.toml
│
├── cmd/
│   └── mt5-intelligence/
│       └── main.go
│
├── internal/
│   │
│   ├── app/
│   │   ├── application.go
│   │   ├── lifecycle.go
│   │   ├── startup.go
│   │   ├── shutdown.go
│   │   └── health.go
│   │
│   ├── config/
│   │   ├── loader.go
│   │   ├── validator.go
│   │   ├── defaults.go
│   │   ├── environment.go
│   │   └── schema.go
│   │
│   ├── contracts/
│   │   ├── market_data.go
│   │   ├── symbol.go
│   │   ├── timeframe.go
│   │   ├── account.go
│   │   ├── position.go
│   │   ├── order.go
│   │   ├── chart.go
│   │   ├── drawing.go
│   │   ├── signal.go
│   │   ├── risk.go
│   │   ├── execution.go
│   │   └── event.go
│   │
│   ├── core/
│   │   ├── errors/
│   │   │   ├── errors.go
│   │   │   ├── codes.go
│   │   │   └── classification.go
│   │   ├── identity/
│   │   │   ├── identifiers.go
│   │   │   └── correlation.go
│   │   ├── clock/
│   │   │   └── clock.go
│   │   ├── events/
│   │   │   ├── event.go
│   │   │   ├── publisher.go
│   │   │   └── subscriber.go
│   │   ├── lifecycle/
│   │   │   └── state.go
│   │   └── validation/
│   │       ├── common.go
│   │       └── invariants.go
│   │
│   ├── bridge/
│   │   ├── server/
│   │   │   ├── server.go
│   │   │   ├── listener.go
│   │   │   ├── connection.go
│   │   │   └── shutdown.go
│   │   ├── protocol/
│   │   │   ├── envelope.go
│   │   │   ├── message.go
│   │   │   ├── version.go
│   │   │   ├── encoder.go
│   │   │   ├── decoder.go
│   │   │   ├── framing.go
│   │   │   ├── limits.go
│   │   │   └── errors.go
│   │   ├── authentication/
│   │   │   ├── token.go
│   │   │   ├── handshake.go
│   │   │   └── authorization.go
│   │   ├── sessions/
│   │   │   ├── manager.go
│   │   │   ├── session.go
│   │   │   └── heartbeat.go
│   │   ├── routing/
│   │   │   ├── router.go
│   │   │   ├── registry.go
│   │   │   └── handlers.go
│   │   ├── commands/
│   │   │   ├── command.go
│   │   │   ├── dispatcher.go
│   │   │   └── timeout.go
│   │   └── reconciliation/
│   │       ├── state.go
│   │       └── reconciler.go
│   │
│   ├── mt5/
│   │   ├── connection/
│   │   │   ├── client.go
│   │   │   ├── status.go
│   │   │   └── recovery.go
│   │   ├── terminal/
│   │   │   ├── information.go
│   │   │   ├── capabilities.go
│   │   │   └── status.go
│   │   ├── symbols/
│   │   │   ├── catalog.go
│   │   │   ├── metadata.go
│   │   │   ├── specifications.go
│   │   │   └── validation.go
│   │   ├── marketdata/
│   │   │   ├── ticks.go
│   │   │   ├── candles.go
│   │   │   ├── depth.go
│   │   │   ├── subscriptions.go
│   │   │   ├── timestamps.go
│   │   │   └── validation.go
│   │   ├── history/
│   │   │   ├── requests.go
│   │   │   ├── retrieval.go
│   │   │   ├── pagination.go
│   │   │   ├── integrity.go
│   │   │   └── gaps.go
│   │   ├── indicators/
│   │   │   ├── registry.go
│   │   │   ├── requests.go
│   │   │   └── results.go
│   │   ├── account/
│   │   │   ├── information.go
│   │   │   ├── permissions.go
│   │   │   └── margin.go
│   │   └── terminal_events/
│   │       ├── events.go
│   │       └── subscriptions.go
│   │
│   ├── analysis/
│   │   ├── candles/
│   │   │   ├── normalization.go
│   │   │   └── patterns.go
│   │   ├── swings/
│   │   │   ├── detection.go
│   │   │   └── validation.go
│   │   ├── structure/
│   │   │   ├── bos.go
│   │   │   ├── choch.go
│   │   │   ├── market_structure.go
│   │   │   └── structure_validation.go
│   │   ├── trend/
│   │   │   ├── direction.go
│   │   │   ├── strength.go
│   │   │   └── trend_validation.go
│   │   ├── levels/
│   │   │   ├── support_resistance.go
│   │   │   ├── supply_demand.go
│   │   │   └── level_strength.go
│   │   ├── trendlines/
│   │   │   ├── detection.go
│   │   │   ├── validation.go
│   │   │   └── projections.go
│   │   ├── liquidity/
│   │   │   ├── pools.go
│   │   │   ├── sweeps.go
│   │   │   ├── equal_highs_lows.go
│   │   │   └── liquidity_validation.go
│   │   ├── orderblocks/
│   │   │   ├── detection.go
│   │   │   ├── mitigation.go
│   │   │   ├── invalidation.go
│   │   │   └── scoring.go
│   │   ├── fairvaluegaps/
│   │   │   ├── detection.go
│   │   │   ├── mitigation.go
│   │   │   └── validation.go
│   │   ├── priceaction/
│   │   │   ├── patterns.go
│   │   │   ├── rejection.go
│   │   │   └── confirmation.go
│   │   ├── fibonacci/
│   │   │   ├── retracement.go
│   │   │   ├── extension.go
│   │   │   └── confluence.go
│   │   ├── gann/
│   │   │   ├── angles.go
│   │   │   └── levels.go
│   │   ├── elliott/
│   │   │   ├── waves.go
│   │   │   ├── rules.go
│   │   │   └── validation.go
│   │   ├── marketprofile/
│   │   │   ├── volume_profile.go
│   │   │   ├── value_area.go
│   │   │   └── point_of_control.go
│   │   ├── sessions/
│   │   │   ├── session.go
│   │   │   ├── trading_windows.go
│   │   │   └── session_levels.go
│   │   ├── momentum/
│   │   │   ├── calculations.go
│   │   │   └── divergence.go
│   │   ├── volatility/
│   │   │   ├── measurements.go
│   │   │   └── regime.go
│   │   ├── multi_timeframe/
│   │   │   ├── alignment.go
│   │   │   ├── aggregation.go
│   │   │   └── conflicts.go
│   │   ├── regime/
│   │   │   ├── classification.go
│   │   │   └── transitions.go
│   │   ├── confluence/
│   │   │   ├── factors.go
│   │   │   ├── scoring.go
│   │   │   └── conflicts.go
│   │   ├── scenarios/
│   │   │   ├── bullish.go
│   │   │   ├── bearish.go
│   │   │   ├── neutral.go
│   │   │   └── invalidation.go
│   │   ├── precision/
│   │   │   ├── entry_zones.go
│   │   │   ├── exit_zones.go
│   │   │   ├── stop_levels.go
│   │   │   └── target_levels.go
│   │   └── evidence/
│   │       ├── evidence.go
│   │       ├── trace.go
│   │       └── explanation.go
│   │
│   ├── signals/
│   │   ├── engine/
│   │   │   ├── engine.go
│   │   │   └── pipeline.go
│   │   ├── scoring/
│   │   │   ├── score.go
│   │   │   └── weights.go
│   │   ├── entry/
│   │   │   ├── conditions.go
│   │   │   └── confirmation.go
│   │   ├── exit/
│   │   │   ├── conditions.go
│   │   │   └── invalidation.go
│   │   ├── validation/
│   │   │   ├── validator.go
│   │   │   └── conflicts.go
│   │   ├── lifecycle/
│   │   │   ├── state.go
│   │   │   └── transitions.go
│   │   ├── expiry/
│   │   │   └── expiry.go
│   │   └── decision/
│   │       ├── decision.go
│   │       └── explanation.go
│   │
│   ├── risk/
│   │   ├── manager/
│   │   │   └── manager.go
│   │   ├── sizing/
│   │   │   ├── position_size.go
│   │   │   └── calculations.go
│   │   ├── exposure/
│   │   │   ├── account_exposure.go
│   │   │   └── portfolio_exposure.go
│   │   ├── limits/
│   │   │   ├── daily_loss.go
│   │   │   ├── drawdown.go
│   │   │   └── trade_limits.go
│   │   ├── margin/
│   │   │   └── margin_validation.go
│   │   ├── correlation/
│   │   │   └── correlation.go
│   │   ├── validation/
│   │   │   └── pre_trade.go
│   │   └── emergency/
│   │       └── stop_all.go
│   │
│   ├── execution/
│   │   ├── orders/
│   │   │   ├── request.go
│   │   │   ├── validator.go
│   │   │   ├── router.go
│   │   │   └── manager.go
│   │   ├── positions/
│   │   │   ├── manager.go
│   │   │   ├── reconciliation.go
│   │   │   └── state.go
│   │   ├── fills/
│   │   │   └── fill.go
│   │   ├── protection/
│   │   │   ├── stop_loss.go
│   │   │   ├── take_profit.go
│   │   │   ├── trailing_stop.go
│   │   │   └── break_even.go
│   │   ├── partial/
│   │   │   └── partial_close.go
│   │   ├── idempotency/
│   │   │   └── keys.go
│   │   └── journal/
│   │       └── journal.go
│   │
│   ├── chart/
│   │   ├── adapter/
│   │   │   └── bridge_adapter.go
│   │   ├── commands/
│   │   │   ├── create.go
│   │   │   ├── update.go
│   │   │   ├── delete.go
│   │   │   └── select.go
│   │   ├── drawings/
│   │   │   ├── drawing.go
│   │   │   ├── line.go
│   │   │   ├── channel.go
│   │   │   ├── fibonacci.go
│   │   │   ├── gann.go
│   │   │   ├── elliott.go
│   │   │   ├── rectangle.go
│   │   │   ├── arrow.go
│   │   │   ├── label.go
│   │   │   └── text.go
│   │   ├── layers/
│   │   │   └── layers.go
│   │   ├── identity/
│   │   │   └── object_identity.go
│   │   ├── reconciliation/
│   │   │   └── chart_state.go
│   │   ├── annotations/
│   │   │   └── annotations.go
│   │   └── validation/
│   │       └── drawing_validation.go
│   │
│   ├── panel/
│   │   ├── controller/
│   │   │   └── controller.go
│   │   ├── tools/
│   │   │   ├── catalog.go
│   │   │   └── permissions.go
│   │   ├── commands/
│   │   │   └── dispatch.go
│   │   └── state/
│   │       └── state.go
│   │
│   ├── telegram/
│   │   ├── client/
│   │   │   └── client.go
│   │   ├── notifications/
│   │   │   ├── notifier.go
│   │   │   └── formatter.go
│   │   ├── commands/
│   │   │   ├── handler.go
│   │   │   └── parser.go
│   │   ├── authorization/
│   │   │   └── access_control.go
│   │   ├── delivery/
│   │   │   ├── outbox.go
│   │   │   └── retry.go
│   │   └── audit/
│   │       └── audit.go
│   │
│   ├── storage/
│   │   ├── database/
│   │   │   ├── connection.go
│   │   │   └── transactions.go
│   │   ├── repositories/
│   │   │   ├── candles.go
│   │   │   ├── signals.go
│   │   │   ├── trades.go
│   │   │   ├── drawings.go
│   │   │   └── events.go
│   │   ├── migrations/
│   │   │   └── runner.go
│   │   ├── integrity/
│   │   │   └── checks.go
│   │   ├── backup/
│   │   │   └── backup.go
│   │   └── recovery/
│   │       └── recovery.go
│   │
│   ├── backtesting/
│   │   ├── engine/
│   │   │   └── engine.go
│   │   ├── replay/
│   │   │   └── replay.go
│   │   ├── simulation/
│   │   │   ├── execution.go
│   │   │   ├── spread.go
│   │   │   ├── commission.go
│   │   │   └── slippage.go
│   │   ├── metrics/
│   │   │   └── metrics.go
│   │   ├── walkforward/
│   │   │   └── validation.go
│   │   └── reports/
│   │       └── report.go
│   │
│   ├── evaluation/
│   │   ├── calibration/
│   │   │   └── calibration.go
│   │   ├── false_signals/
│   │   │   └── analysis.go
│   │   ├── out_of_sample/
│   │   │   └── evaluation.go
│   │   ├── regime_robustness/
│   │   │   └── robustness.go
│   │   ├── drift/
│   │   │   └── detection.go
│   │   └── reports/
│   │       └── report.go
│   │
│   ├── monitoring/
│   │   ├── health/
│   │   │   └── health.go
│   │   ├── heartbeat/
│   │   │   └── heartbeat.go
│   │   ├── metrics/
│   │   │   └── metrics.go
│   │   ├── logging/
│   │   │   └── logging.go
│   │   ├── watchdog/
│   │   │   └── watchdog.go
│   │   └── diagnostics/
│   │       └── diagnostics.go
│   │
│   └── security/
│       ├── secrets/
│       │   └── provider.go
│       ├── authentication/
│       │   └── authentication.go
│       ├── authorization/
│       │   └── authorization.go
│       ├── audit/
│       │   └── audit.go
│       ├── input/
│       │   └── validation.go
│       └── transport/
│           └── local_only.go
│
├── mql5/
│   ├── Experts/
│   │   ├── MT5IntelligenceBridge.mq5
│   │   └── MT5IntelligencePanel.mq5
│   │
│   ├── Include/
│   │   └── MT5Intelligence/
│   │       ├── Bridge/
│   │       │   ├── Protocol.mqh
│   │       │   ├── Transport.mqh
│   │       │   ├── Authentication.mqh
│   │       │   ├── MessageParser.mqh
│   │       │   └── CommandRouter.mqh
│   │       ├── Terminal/
│   │       │   ├── TerminalInfo.mqh
│   │       │   ├── AccountInfo.mqh
│   │       │   ├── SymbolInfo.mqh
│   │       │   └── MarketData.mqh
│   │       ├── Chart/
│   │       │   ├── ChartContext.mqh
│   │       │   ├── ChartCoordinates.mqh
│   │       │   ├── ChartEvents.mqh
│   │       │   └── ChartState.mqh
│   │       ├── Objects/
│   │       │   ├── ObjectFactory.mqh
│   │       │   ├── ObjectManager.mqh
│   │       │   ├── ObjectSelection.mqh
│   │       │   ├── ObjectEditing.mqh
│   │       │   ├── ObjectLifecycle.mqh
│   │       │   └── ObjectValidation.mqh
│   │       ├── Drawing/
│   │       │   ├── Lines.mqh
│   │       │   ├── Channels.mqh
│   │       │   ├── Fibonacci.mqh
│   │       │   ├── Gann.mqh
│   │       │   ├── Elliott.mqh
│   │       │   ├── Shapes.mqh
│   │       │   ├── Arrows.mqh
│   │       │   └── Labels.mqh
│   │       ├── Interaction/
│   │       │   ├── MouseEvents.mqh
│   │       │   ├── KeyboardEvents.mqh
│   │       │   ├── DragDrop.mqh
│   │       │   ├── Resize.mqh
│   │       │   └── Selection.mqh
│   │       ├── Panel/
│   │       │   ├── PanelCore.mqh
│   │       │   ├── Toolbar.mqh
│   │       │   ├── ToolCatalog.mqh
│   │       │   ├── ToolSettings.mqh
│   │       │   └── PanelEvents.mqh
│   │       └── Execution/
│   │           ├── TradeRequests.mqh
│   │           ├── TradeValidation.mqh
│   │           └── TradeResults.mqh
│   │
│   ├── Indicators/
│   │   └── MT5IntelligenceOverlay.mq5
│   │
│   ├── Scripts/
│   │   ├── BridgeDiagnostic.mq5
│   │   ├── ChartObjectDiagnostic.mq5
│   │   └── MarketDataDiagnostic.mq5
│   │
│   └── Tests/
│       ├── BridgeProtocolTests.mq5
│       ├── ChartObjectTests.mq5
│       └── InteractionTests.mq5
│
├── config/
│   ├── default.yaml
│   ├── symbols.yaml
│   ├── timeframes.yaml
│   ├── analysis.yaml
│   ├── confluence.yaml
│   ├── signals.yaml
│   ├── risk.yaml
│   ├── execution.yaml
│   ├── bridge.yaml
│   ├── chart.yaml
│   ├── panel.yaml
│   ├── telegram.yaml
│   ├── storage.yaml
│   ├── backtesting.yaml
│   ├── evaluation.yaml
│   ├── monitoring.yaml
│   └── security.yaml
│
├── migrations/
│   ├── 000001_initial_schema.up.sql
│   ├── 000001_initial_schema.down.sql
│   ├── 000002_market_data.up.sql
│   ├── 000002_market_data.down.sql
│   ├── 000003_analysis.up.sql
│   ├── 000003_analysis.down.sql
│   ├── 000004_signals.up.sql
│   ├── 000004_signals.down.sql
│   ├── 000005_execution.up.sql
│   └── 000005_execution.down.sql
│
├── api/
│   └── bridge/
│       ├── protocol.schema.json
│       ├── message.schema.json
│       └── compatibility.md
│
├── docs/
│   ├── PROJECT_SPECIFICATION.md
│   ├── ARCHITECTURE.md
│   ├── ENGINEERING_RULES.md
│   ├── MODULE_RESPONSIBILITY_MATRIX.md
│   ├── DEPENDENCY_RULES.md
│   ├── DATA_SOURCE_POLICY.md
│   ├── BRIDGE_PROTOCOL.md
│   ├── BRIDGE_THREAT_MODEL.md
│   ├── MT5_NATIVE_CHART_SPECIFICATION.md
│   ├── CHART_INTERACTION_SPECIFICATION.md
│   ├── ANALYSIS_ENGINE_SPECIFICATION.md
│   ├── SIGNAL_LIFECYCLE.md
│   ├── RISK_POLICY.md
│   ├── EXECUTION_POLICY.md
│   ├── TELEGRAM_SECURITY.md
│   ├── STORAGE_SPECIFICATION.md
│   ├── BACKTEST_VALIDATION.md
│   ├── EVALUATION_POLICY.md
│   ├── OBSERVABILITY.md
│   ├── TEST_STRATEGY.md
│   ├── RELEASE_POLICY.md
│   ├── IMPLEMENTATION_ROADMAP.md
│   ├── FILE_MANIFEST.md
│   └── decisions/
│       ├── ADR-0001-GO-MQL5-ARCHITECTURE.md
│       ├── ADR-0002-LOCAL-BRIDGE-TRANSPORT.md
│       ├── ADR-0003-MARKET-DATA-OWNERSHIP.md
│       ├── ADR-0004-NATIVE-CHART-OWNERSHIP.md
│       └── ADR-0005-EXECUTION-SAFETY.md
│
├── scripts/
│   ├── build.ps1
│   ├── test.ps1
│   ├── lint.ps1
│   ├── verify.ps1
│   ├── validate-config.ps1
│   ├── validate-manifest.ps1
│   ├── mt5-terminal-check.ps1
│   ├── mt5-bridge-check.ps1
│   ├── mt5-chart-check.ps1
│   └── release-check.ps1
│
├── tests/
│   ├── unit/
│   │   ├── core/
│   │   ├── bridge/
│   │   ├── analysis/
│   │   ├── signals/
│   │   ├── risk/
│   │   ├── execution/
│   │   ├── chart/
│   │   ├── storage/
│   │   └── security/
│   ├── integration/
│   │   ├── bridge/
│   │   ├── mt5/
│   │   ├── chart/
│   │   ├── telegram/
│   │   └── storage/
│   ├── contract/
│   │   ├── go_protocol_test.go
│   │   └── mql5_protocol_cases.json
│   ├── regression/
│   ├── property/
│   ├── fuzz/
│   ├── performance/
│   ├── recovery/
│   ├── security/
│   ├── acceptance/
│   └── fixtures/
│
├── testdata/
│   ├── market_data/
│   ├── protocol_messages/
│   ├── chart_objects/
│   ├── expected_analysis/
│   └── backtest_scenarios/
│
├── deployments/
│   ├── windows/
│   │   ├── install.ps1
│   │   ├── uninstall.ps1
│   │   ├── service-install.ps1
│   │   └── service-remove.ps1
│   └── examples/
│       └── service-config.yaml
│
├── .github/
│   ├── CODEOWNERS
│   ├── pull_request_template.md
│   ├── ISSUE_TEMPLATE/
│   └── workflows/
│       ├── ci.yml
│       ├── go-quality.yml
│       ├── security.yml
│       ├── dependency-audit.yml
│       ├── integration.yml
│       └── release.yml
│
└── artifacts/
    ├── reports/
    ├── diagnostics/
    ├── logs/
    ├── backtests/
    └── exports/

---

## Repository Population and Source-Code Transfer Policy

The directory tree defined in this README is the **fixed and authoritative target structure**. Existing public repositories may be used as sources to populate this structure, subject to the rules below.

### Non-Negotiable Structure Rules

1. Do not add directories or files.
2. Do not delete directories or files from the approved target tree.
3. Do not rename, move, or otherwise change any approved path.
4. Do not introduce source files, helper files, or dependencies outside the approved structure.
5. Place source code only in an existing target path whose responsibility matches the source implementation.
6. If the source language or architecture differs, adapt or rewrite the implementation for the target language and architecture while preserving its verified behavior and responsibility.
7. If no suitable implementation exists, leave that target responsibility unpopulated until it can be implemented within its already-approved path.
8. No source code is considered transferred, complete, or accepted merely because it exists in a public repository.

### Source-Code Acceptance Requirements

A candidate implementation must be reviewed for:

- Real implementation rather than a stub, mock-only example, tutorial, or placeholder.
- Clear responsibility and compatibility with the target file's responsibility.
- Relevant tests and reviewable evidence for the behavior being transferred.
- Error handling, input validation, security, lifecycle handling, and recovery appropriate to its responsibility.
- Compatibility with the target Go/MQL5 architecture, contracts, and engineering rules.
- Compliance with the project's data-source policy: market data must come only from the local MetaTrader 5 terminal and its connected broker. External market-data APIs are not permitted.

### Required Transfer Status

Each target file or responsibility must be assigned one of these statuses:

| Status | Meaning |
| --- | --- |
| `COPY` | Source implementation can be transferred directly without changing its behavior or responsibility. |
| `ADAPT` | Existing implementation requires limited adaptation to fit the approved target path or contracts. |
| `REWRITE` | The source provides usable logic, but it must be reimplemented in the target language or architecture. |
| `NONE` | No suitable, sufficiently evidenced source implementation has been identified. |
| `VERIFIED` | The implementation has been integrated at its approved target path and has passed the required review and tests. |

A file may be marked `VERIFIED` only after the implementation, its relevant tests, and its compatibility with the target architecture have been checked. Source repository, source revision/commit, adaptation notes, and test evidence must remain traceable.

### Change-Control Rule

No transfer or implementation task may change the approved directory tree. Any proposed structural change is out of scope and requires a separate explicit decision by the project owner. Until then, the README tree remains unchanged and authoritative.

## Mandatory Functional Ownership and Implementation Authenticity

This policy is mandatory for every source file transferred into, created for, or maintained in this repository. It does not authorize any change to the approved repository tree.

- **Exact responsibility ownership:** Every file must contain only implementation that directly belongs to the responsibility defined by that exact destination path and its documented contract. A filename, package name, type name, comment, interface, or exported symbol is not evidence that the named capability exists.
- **Real capability, not resemblance:** A destination capability is accepted only when its own required behavior is implemented. A similarly named feature, approximate substitute, data-only representation, dashboard-only visualization, mock, simulation, stub, placeholder, hard-coded demonstration, or wrapper that does not perform the required operation must not be represented as that capability.
- **No tree-filling code:** Code must never be added merely to populate a path, satisfy a directory listing, increase file counts, or make the repository appear more complete. If no suitable implementation is available, classify the destination as `NONE` and leave it unimplemented rather than inventing a substitute.
- **No responsibility leakage:** A file must not absorb unrelated responsibilities to make a feature appear complete. Shared behavior belongs only in an explicitly approved shared component with a documented contract; otherwise keep each implementation within its designated owner.
- **Source-to-destination proof:** For every copied or adapted implementation, record the source repository, immutable source commit, exact source path, source blob SHA, destination path, transfer classification (`COPY`, `ADAPT`, or `REWRITE`), behavior retained, behavior changed or omitted, dependencies, and destination test evidence. A source test passing does not prove the destination implementation.
- **Behavioral equivalence and contract proof:** Tests must exercise the destination implementation and assert the actual behavior required by its destination contract, including relevant boundary, invalid-input, failure, lifecycle, and regression cases. Tests that only check compilation, constructors, non-nil values, static metadata, mocked calls, or the existence of names do not prove the capability.
- **Native-platform authenticity:** Where a capability is specified as an MT5-native operation, it must use the relevant real MetaTrader 5 / MQL5 terminal interfaces and demonstrate the operation on the intended native terminal or chart. A Go/Python model, web chart, stored drawing record, mock terminal, or simulated event is not an implementation of native MT5 chart behavior.
- **Dependency and integration completeness:** A file is not accepted as complete if its required collaborators, registration, routing, lifecycle, persistence, error handling, security checks, or runtime integration are absent. Review the full call path and dependencies, not only the isolated file.
- **No unsupported completion claims:** `VERIFIED` applies only to the explicitly stated test and runtime scope. Unit-test success, CI success, coverage percentage, static analysis, or source-project tests must never be presented as proof of live-terminal behavior, broker correctness, full product readiness, or 100% feature coverage unless those exact claims have independent evidence.
- **Per-file disposition:** Every reviewed destination file must receive one evidence-backed disposition: `VERIFIED` (only for the proven scope), `ADAPT`, `REWRITE`, `NONE`, or `REJECTED`. Record concrete findings and unresolved gaps. Do not use an aggregate percentage to conceal an unimplemented or unverified capability.
- **Acceptance gate:** No transferred file or feature may be declared accepted solely because it was copied, compiles, resembles the requested feature, or has a passing test that does not verify its real responsibility. Unproven behavior remains unverified and must not be described as complete.

## Source-Repository-First Transfer and Completion Gate

The project must populate its approved target tree through a **one-source-at-a-time** process. The currently authorized source repository is `raykavin/xtrader`, reviewed at immutable revision `a06a18c6c933b95ad5a18a194e8640a7ad001b34`. No additional source repository may be introduced into the transfer process until the current source repository has been fully audited and every candidate responsibility has a documented final disposition.

1. **Exhaust the current source first:** Review the current source repository systematically against every relevant approved destination responsibility. Do not start searching, selecting, or transferring from another repository while any relevant source area, candidate, dependency, or finding in the current source remains unreviewed or unresolved.
2. **Source completeness gate:** A source implementation is eligible only when its real behavior, responsibility, dependencies, limitations, and relevant tests have been inspected and its claimed capability is fully evidenced for the scope being considered. A source filename, README claim, passing source test, popularity, or apparent similarity is insufficient.
3. **Destination completeness gate:** After `COPY`, `ADAPT`, or `REWRITE`, the destination implementation must independently satisfy the exact approved destination responsibility and contract. Its own tests and integration evidence must prove the required behavior. Source completeness does not automatically prove destination completeness.
4. **No partial acceptance as complete:** If any required behavior, dependency, contract, edge case, failure path, lifecycle behavior, security property, or integration is missing or unproven, the candidate must not be declared `VERIFIED`. Record the issue and assign a truthful interim disposition; do not conceal gaps with a percentage or a similarly named substitute.
5. **Resolve every finding before closing the source:** For each candidate from the current source, classify every defect, incompatibility, omission, and uncertainty. Fix it within the approved destination path where appropriate, reject the candidate, or record `NONE` with evidence and rationale. A source-repository audit is not complete while any finding remains without an explicit disposition.
6. **Source closure report:** The current source may be declared fully audited only after all relevant source paths and candidate capabilities have been reviewed, each approved destination responsibility has a recorded disposition, provenance is traceable, all accepted destination implementations meet the acceptance gate, and all remaining gaps/rejections are explicitly documented.
7. **Only then consider another source:** Once the current source closure report is complete, the project owner may authorize searching another repository for destination responsibilities still classified as `NONE` or otherwise unfulfilled. The next source must undergo the same complete source and destination proof process. This rule does not authorize changing the approved tree.
8. **Meaning of 100% confirmation:** A `VERIFIED` result means 100% of the explicitly defined and tested acceptance criteria for that individual file/capability have been demonstrated with evidence. It does not imply that the entire product or every MT5 feature is complete. Never issue a 100% confirmation where any required criterion remains untested, unresolved, or unsupported.

The current source repository remains the sole active source until its closure report is complete. This sequencing rule is mandatory and does not authorize merging a transfer branch or changing the approved directory tree.


## Mandatory Pre-Transfer Audit and No-Defect Transfer Gate

This rule is mandatory and governs every candidate from the currently authorized source repository before any code is transferred into the destination repository.

**No code may be transferred until its source implementation has been fully audited and its defects, omissions, dependencies, limitations, and compatibility have been resolved or explicitly dispositioned.** A candidate with an unresolved defect or an unproven required behavior must not be copied, adapted, rewritten into the destination, or represented as accepted.

1. **Audit the source first:** Inspect the actual source code, complete relevant call paths, dependencies, tests, failure handling, lifecycle behavior, limitations, and runtime behavior for each candidate. Do not infer completeness from names, documentation, examples, or test counts.
2. **Determine source completeness:** Establish whether the source implements the entire behavior required by the candidate responsibility or only a subset. Identify missing behavior, defects, unsafe assumptions, mock-only paths, simulations, placeholders, and untested conditions.
3. **Check destination compatibility before transfer:** Compare the source behavior and contracts with the exact approved destination path, target architecture, language, interfaces, dependencies, security rules, and ownership boundaries. Do not transfer first and defer compatibility review until afterward.
4. **Resolve or reject before transfer:** Every identified source defect, omission, ambiguity, and incompatibility must receive an explicit evidence-backed disposition before transfer. A defective candidate is not eligible merely because its defects could be fixed later in the destination. If the source is incomplete or defective, reject it for transfer until the source issue is resolved and re-audited.
5. **Transfer only fully eligible candidates:** Only a source implementation whose required scope is complete and evidenced, whose findings are resolved, and whose destination compatibility is established may proceed to the authorized COPY, ADAPT, or REWRITE process. The destination must still pass its independent acceptance and integration tests after transfer.
6. **No substitutes or tree filling:** Do not transfer tutorial code, fake or mock-only implementations, simulations presented as real behavior, stubs, placeholders, incomplete fragments, or overlapping code with no distinct responsibility. Never add code merely to populate an approved path. If no eligible source exists, record NONE with the evidence and rationale.
7. **Final confirmation is evidence-based:** Do not mark a candidate complete or 100% verified unless every explicitly required source and destination acceptance criterion for that candidate has been demonstrated. Missing tests, unresolved findings, or unproven runtime behavior prohibit confirmation.

| Candidate condition | Required decision |
| --- | --- |
| Source is complete and evidenced; destination is compatible | Eligible for transfer, subject to independent destination verification |
| Source is incomplete or has an unresolved defect | Reject transfer; resolve and re-audit the source first |
| Source is complete but destination is incompatible | Stop; do not transfer until a compliant approach is established |
| Tests or behavioral evidence are insufficient | Verification prohibited; do not transfer as an accepted implementation |
| No suitable implementation exists in the source | Record NONE with evidence and rationale |

**Absolute rule: transfer is prohibited until full audit, defect disposition, source completeness, and destination compatibility have all been established.** No unresolved or defective code is to be transferred. This gate does not authorize changes to the approved directory tree, introduction of another source repository before current-source closure, or merging any pull request.
