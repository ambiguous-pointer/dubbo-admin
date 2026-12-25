# AI Agent Trace 证据材料（2026-12-24）

- Trace ID：`06d64698aa301fd7ac9d039673ca0ce0`
- 服务：`dubbo-admin-ai-review`
- 模型：`qwen3.5-plus`（真实 LLM，endpoint `https://cn-beijing.maas.qianwenaiapi.com/compatible-mode/v1`）
- GreptimeDB：`public.opentelemetry_traces`，共 27 个 span
- 时间：2026-12-24 10:49:41 开始，总耗时约 17s（trace 根 span 17.35s）
- 内容：`search_skills`、`dubbo_service_status`、`prometheus_query_service_latency`、`retrieve_basic_concept_from_k8s_doc` 等工具调用；`capture_content: full` 下输入/输出消息、工具入参/返回均为原文落库

## 截图清单

| 文件 | 内容 |
| --- | --- |
| `review-evidence-01-otel-genai-viewer-trace.png` | 本地 OTel GenAI 控制台（`http://127.0.0.1:5173/#/traces/<traceId>`）：完整 span 树概览 + `invoke_agent` 基本信息与 GenAI 属性 |
| `review-evidence-01b-otel-genai-viewer-chat-span.png` | 同页面选中 `chat qwen3.5-plus` span：CLIENT / 6.65s，GenAI 属性 |
| `review-evidence-02-greptime-trace-detail.png` | 远端 GreptimeDB Dashboard Trace Timeline（`http://192.168.0.200:4000/dashboard/#/dashboard/traces/detail/<traceId>?table=opentelemetry_traces&database=public`），27 spans 时间轴 |
| `review-evidence-03-greptime-sql-span-overview.png` | GreptimeDB Query 页执行 span 总览 SQL（27 行） |
| `review-evidence-04-greptime-sql-raw-content.png` | GreptimeDB Query 页执行消息内容 SQL（3 行）：`gen_ai.input.messages` / `gen_ai.output.messages` 原文预览 |
| `review-evidence-05-greptime-sql-tool-content.png` | GreptimeDB Query 页执行工具内容 SQL（4 行）：`gen_ai.tool.call.arguments` / `gen_ai.tool.call.result` 原文 |

## 使用的 SQL

### 1) Span 总览（27 行）

```sql
SELECT span_name, span_kind, span_status_code, duration_nano,
  `span_attributes.gen_ai.operation.name` AS operation,
  `span_attributes.gen_ai.request.model` AS model,
  `span_attributes.gen_ai.tool.name` AS tool_name
FROM public.opentelemetry_traces
WHERE trace_id = '06d64698aa301fd7ac9d039673ca0ce0'
ORDER BY timestamp ASC
```

### 2) LLM 输入/输出消息（3 行）

```sql
SELECT span_name,
  `span_attributes.gen_ai.operation.name` AS operation,
  `span_attributes.gen_ai.request.model` AS model,
  LEFT(CAST(`span_attributes.gen_ai.input.messages` AS STRING), 160) AS input_messages,
  LEFT(CAST(`span_attributes.gen_ai.output.messages` AS STRING), 160) AS output_messages
FROM public.opentelemetry_traces
WHERE trace_id = '06d64698aa301fd7ac9d039673ca0ce0'
  AND `span_attributes.gen_ai.operation.name` IN ('invoke_agent','chat')
ORDER BY timestamp ASC
```

### 3) 工具入参/返回（4 行）

```sql
SELECT span_name,
  `span_attributes.gen_ai.tool.name` AS tool_name,
  `span_attributes.gen_ai.tool.call.arguments` AS tool_arguments,
  `span_attributes.gen_ai.tool.call.result` AS tool_result
FROM public.opentelemetry_traces
WHERE trace_id = '06d64698aa301fd7ac9d039673ca0ce0'
  AND `span_attributes.gen_ai.tool.name` IS NOT NULL
ORDER BY timestamp ASC
```

## 采集方式

- 浏览器：本机 Google Chrome（headless + CDP）
- 链路：UI (`http://127.0.0.1:8881/admin/`) → AI 后端 (`127.0.0.1:8880`) → 真实 LLM → OTel Collector (`127.0.0.1:4000 → 200:4317`) → GreptimeDB `public.opentelemetry_traces`
- 说明：截图中的 `LEFT(..., 160)` 仅用于表格展示截取预览，GreptimeDB 中对应字段存储的是完整原文。
