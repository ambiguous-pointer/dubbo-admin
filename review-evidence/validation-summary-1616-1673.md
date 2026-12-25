# #1616 与 #1673 修复及验证记录（重建后恢复）

重建时间：2026-12-24（误删 ~/workspace 后从 GitHub fork 重建）

## #1616 — OTel GenAI 可观测性

### 修复位置（仍保留在各 worktree，未提交）
- `ai-otel-genai-1616` worktree（`feat/ai_otel_genai`）：
  - `ai/component/hooks/exporter.go`：`ExportSpans` 增加 `scrubEvents` / `scrubStatus`，对 native Genkit span 的 exception events 与 status description 应用内容策略，保留低基数 `exception.type`/Error status。
  - `ai/component/hooks/exporter_test.go`：`TestGenkitExceptionTextFollowsContentPolicy` 等回归测试。
  - 其余：`tracing.go`、`hooks/README.md`、`docs/ai-agent-observability.md`。
- `review/ai-integration` 分支 `580a5b4b` 已包含该修复。
- 测试态改动（仅 `review/ai-integration` 未提交文件，原样重建）：
  - `ai/schema/json/hooks.schema.json`：`capture_content` 允许 `none/truncated/full`，默认 `full`；`capture_reasoning` 默认 `full`
  - `ai/component/hooks/{component.go,config.go}`：校验放开、默认值改为 `full`
  - `ai/component/hooks/event.go`：`SnapshotContent` / `ErrorMessage` 去掉 Sanitizer
  - `ai/component/hooks/tracing.go`：`safeSpanString` / status / `RecordError` 在内容采集开启时不再脱敏
  - `ai/component/hooks/hooks.yaml`：`otel-tracing.enabled=true`、`service_name=dubbo-admin-ai-review`、`capture_content=full`、`capture_reasoning=full`
  - `ai/component/models/models.yaml`：dashscope `base_url` 指向 `https://cn-beijing.maas.qianwenaiapi.com/compatible-mode/v1`

### 验证记录（真实 LLM / UI）
- 真实 UI trace（27 spans）：`06d64698aa301fd7ac9d039673ca0ce0`（截图见 `review-evidence-01..05`）
- 真实 UI trace（对话+search_skills，15 spans）：`5c61c1b2c26be75f1f2151adcc864f03`
- GreptimeDB `public.opentelemetry_traces` 已确认：`gen_ai.input.messages` / `gen_ai.output.messages` / `gen_ai.tool.call.arguments` / `gen_ai.tool.call.result` / `genkit:input/output` 原文落库，无 `[REDACTED]`
- 日志：`/Users/apple/.claude/jobs/e6f3e78a/tmp/ai-review.log`
- 原始快照/脚本：`/Users/apple/.claude/jobs/e6f3e78a/tmp/audit/traces_raw.json`、`cdp_evidence.mjs`、`cdp_sql_evidence*.mjs`

## #1673 — 持久化写入失败 / 超时修复

### 修复位置（仍保留在各 worktree，未提交）
- `ai-persistence-write-failure-1673` worktree（`review/1645-on-ai`）：
  - `ai/component/agent/react/steps.go`：答案写入失败后先 `streamAnswer()` 投递最终答案，再同步写 placeholder；`streamed` 防重复
  - `ai/component/agent/react/store_integration_test.go`：`TestFinalAnswerIsDeliveredBeforePlaceholderWriteCompletes` 等回归测试
- `review/ai-integration` 分支 `929630ed` 已包含该修复。
- 测试态慢工具配置（仅 `review/ai-integration` 未提交文件，原样重建）：
  - `ai/component/tools/engine/mock_tools.go`：`application_performance_profiling` 按 `duration_seconds` 真实 sleep（上限 120s，支持 ctx cancel）
  - `ai/component/agent/agent.yaml`：`tool_timeouts.application_performance_profiling: 60`
- 相关回归测试（重建后已通过）：
  - `TestFinalAnswerIsDeliveredWhenPersistenceFails`
  - `TestFinalAnswerIsDeliveredBeforePlaceholderWriteCompletes`
  - `TestFailedAnswerWriteLeavesPlaceholderInHistory`
  - `TestFailedPlaceholderWriteStillDeliversTheAnswer`
  - `TestTurnCloseFailureDoesNotLockTheSession`
  - `TestFailedTurnCloseEmitsDegradeEvent`
  - `TestInteractionLongerThanPersistenceBudgetStillPersists`（#1596 per-write budget）
  - `TestAgentSpanCarriesDegradedAnswerDeliveredToUser`（整合后契约更新）

### 验证记录（>30s 慢工具）
- API curl 验证：总耗时 **46.412s**，工具 span **35.002s**，trace `94d756760aa5813f9f93e53a5bb196e3`（15 spans， `gen_ai.output.messages` 含最终答案）
- Headless Chrome UI 触发同一工具：后端日志完整 16 个 hook 事件，`tool_call.start/end` 间隔 **35.000s**，总耗时 **45.67s**，trace `27d53703f1fa213e790e8653edd81697`（15 spans）；`Client disconnected` 出现在 27.6s，原因是 headless Chrome CDP 连接在 ~30s 断开（已用最小 keepalive 复现），不是后端超时。
- 日志：`/Users/apple/.claude/jobs/e6f3e78a/tmp/ai-review-slow.log`、`slow_sse.txt`
- 无 WARN/ERROR、无 `failed to persist final answer`、`degraded=false`

## 重建说明
- 原 `review-ai-e2e/ai/component/hooks/otel_remote_itest_tmp_test.go` 临时 E2E 测试文件在误删中丢失，可按需重建（不影响上述已恢复的 fix 与证据）。
- `ui-vue3/node_modules` 尚未恢复；真实 UI 复测前需重新安装依赖。
