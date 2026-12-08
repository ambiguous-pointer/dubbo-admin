/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package hooks

import (
	"context"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// TestTracingHookEmitsCompleteSpanTreeWithCaptureNone proves that the content
// policy only removes content attributes: under CaptureNone, the policy ADR
// 0002 fixes for tracing, the hook still opens every span of an interaction
// and keeps the parent/child links of the tree.
func TestTracingHookEmitsCompleteSpanTreeWithCaptureNone(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })
	manager := testManager()
	if err := manager.Register(NewTracingRegistration(provider.Tracer("test"), CaptureNone)); err != nil {
		t.Fatalf("register tracing hook: %v", err)
	}

	// The model call and the tool call are siblings inside one iteration, so
	// each one is emitted from the iteration context, and the end event of a
	// span is emitted from the context that holds that span. This mirrors how
	// the ReAct agent emits the lifecycle events.
	interactionState := State{
		Event: EventInteractionStart, InteractionID: "interaction", SessionID: "session",
	}
	interactionCtx := manager.Emit(context.Background(), interactionState)

	iterationState := State{
		Event: EventIterationStart, InteractionID: "interaction", SessionID: "session", Iteration: 1,
	}
	iterationCtx := manager.Emit(interactionCtx, iterationState)

	modelState := State{
		Event: EventModelCallStart, InteractionID: "interaction", SessionID: "session",
		Iteration: 1, Model: "test/model",
	}
	modelCtx := manager.Emit(iterationCtx, modelState)
	modelState.Event = EventModelCallEnd
	manager.Emit(modelCtx, modelState)

	toolState := State{
		Event: EventToolCallStart, InteractionID: "interaction", SessionID: "session",
		Iteration: 1, ToolName: "lookup", ToolCallID: "call-lookup-1",
	}
	toolCtx := manager.Emit(iterationCtx, toolState)
	toolState.Event = EventToolCallEnd
	manager.Emit(toolCtx, toolState)

	iterationState.Event = EventIterationEnd
	manager.Emit(iterationCtx, iterationState)

	interactionState.Event = EventInteractionEnd
	manager.Emit(interactionCtx, interactionState)

	spans := recorder.Ended()
	// The model span name carries the model part of the identifier
	// ("test/model" -> "model"), as the GenAI semantic conventions ask.
	wantNames := []string{
		"invoke_agent " + AgentName,
		"agent.iteration 1",
		"chat model",
		"execute_tool lookup",
	}
	names := make([]string, 0, len(spans))
	byName := make(map[string]sdktrace.ReadOnlySpan, len(spans))
	for _, span := range spans {
		names = append(names, span.Name())
		byName[span.Name()] = span
	}
	if len(spans) != len(wantNames) {
		t.Fatalf("ended spans = %v, want exactly %v", names, wantNames)
	}
	for _, name := range wantNames {
		if _, ok := byName[name]; !ok {
			t.Fatalf("span %q is missing; ended spans: %v", name, names)
		}
	}

	agent := byName["invoke_agent "+AgentName]
	iteration := byName["agent.iteration 1"]
	model := byName["chat model"]
	tool := byName["execute_tool lookup"]

	if agent.Parent().IsValid() {
		t.Fatalf("agent span has parent %s, want a trace root", agent.Parent().SpanID())
	}
	if got := iteration.Parent().SpanID(); got != agent.SpanContext().SpanID() {
		t.Fatalf("iteration parent = %s, want agent span %s", got, agent.SpanContext().SpanID())
	}
	for _, child := range []sdktrace.ReadOnlySpan{model, tool} {
		if got := child.Parent().SpanID(); got != iteration.SpanContext().SpanID() {
			t.Fatalf("%q parent = %s, want iteration span %s", child.Name(), got, iteration.SpanContext().SpanID())
		}
	}

	// CaptureNone removes the content of the operations; it must not remove a
	// span from the tree.
	for _, span := range spans {
		for _, key := range []string{
			"gen_ai.input.messages",
			"gen_ai.output.messages",
			"gen_ai.tool.call.arguments",
			"gen_ai.tool.call.result",
		} {
			assertNoSpanAttribute(t, span.Attributes(), key)
		}
	}

	// The spans stay metadata-only, not empty: each one still carries the
	// metadata that identifies its operation.
	for _, span := range spans {
		if len(span.Attributes()) == 0 {
			t.Fatalf("span %q carries no attributes", span.Name())
		}
	}
	assertSpanAttribute(t, agent.Attributes(), "gen_ai.operation.name", "invoke_agent")
	assertSpanIntAttribute(t, iteration.Attributes(), "agent.iteration", 1)
	assertSpanAttribute(t, model.Attributes(), "gen_ai.operation.name", "chat")
	assertSpanAttribute(t, tool.Attributes(), "gen_ai.operation.name", "execute_tool")
}
