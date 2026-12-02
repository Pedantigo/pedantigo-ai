# Roadmap

`roadmap.md` is the canonical Epic registry. Each `## Epic:` section is one Epic, and each row in its table is one Story. The detail behind every Story (scope, acceptance criteria and the full feature entry) is in the [feature parity catalog](docs/reference/feature-parity-catalog.md).

Pedantigo AI targets full feature parity with Pydantic AI. The Epics follow the build phases in dependency order. Three milestones mark the maturity steps:

- **M1, typed extraction:** end of P4. One prompt in, one validated struct out, with automatic retry.
- **M2, full agent:** end of P7. The model takes multiple actions (tools, streaming) to reach a validated result.
- **M3, production-grade parity:** end of P9. Usage limits, observability, durable execution, provider breadth and ecosystem integrations.

Epic keys (`P0` to `P9`) and Story ids (`P1.1`) are local until `/flow:add-to-roadmap` or `/flow:sync-issues` links them to GitHub issues. The Tracker column stays empty until then.

## Task Tracking

| Scope | Tool | Location | Integration |
| --- | --- | --- | --- |
| local | claude-tasks | Claude Code session | native TaskCreate/TaskUpdate |

## Issue Tracking

| Key | Value |
|-----|-------|
| Tool | github |
| Location | repo=Pedantigo/pedantigo-ai |
| MCP server | none |

## Epic: Scaffolding and module layout — P0

A buildable, lintable, CI-green module.

| # | Title | Description | Status | Tracker |
| --- | --- | --- | --- | --- |
| P0.1 | **Module, tooling and core dependency** | Go module, Makefile, linters and pedantigo v2 wired and passing. | Done | |
| P0.2 | **Package layout** | Create the planned package directories, each with a doc comment. | Open | |
| P0.3 | **CI and coverage badge green** | The first push passes ci.yml and updates the coverage badge. | Open | |

## Epic: Model connectivity — P1

Send a request to one real provider and get a response back.

| # | Title | Description | Status | Tracker |
| --- | --- | --- | --- | --- |
| P1.1 | **Model interface** | Provider-agnostic Request, RequestStream, Name and Profile (catalog 1.1). | Open | |
| P1.2 | **OpenAI wire-format backend** | One backend that speaks the OpenAI chat format (catalog 1.2). | Open | |
| P1.3 | **OpenRouter provider** | Base URL, key and auth over the OpenAI backend (catalog 1.3). | Open | |
| P1.4 | **Model settings** | Pointer-field Settings merged by run, agent and provider (catalog 1.5). | Open | |
| P1.5 | **Default model profile** | Capability descriptor with a schema transformer hook (catalog 1.4). | Open | |
| P1.6 | **HTTP retry transport** | RoundTripper with backoff and Retry-After, separate from ModelRetry (catalog 1.7). | Open | |

## Epic: Test and function models — P2

Make everything after this testable with zero network and zero API keys.

| # | Title | Description | Status | Tracker |
| --- | --- | --- | --- | --- |
| P2.1 | **TestModel** | Schema-valid canned output that implements Model (catalog 8.5). | Open | |
| P2.2 | **FunctionModel** | Scriptable model for exact input and output assertions (catalog 8.5). | Open | |

## Epic: Agent and run loop — P3

A reusable Agent that executes a run against a Model.

| # | Title | Description | Status | Tracker |
| --- | --- | --- | --- | --- |
| P3.1 | **Agent type** | Agent[Deps, Out] binds model, prompts, settings and output (catalog 2.1). | Open | |
| P3.2 | **Run methods** | RunSync, Run and RunStream; Iter per catalog 2.2. | Open | |
| P3.3 | **Run loop and EndStrategy** | State-machine loop with stop-at-first-output or exhaust-tools (catalog 2.3). | Open | |
| P3.4 | **Dependency injection** | RunContext[Deps] carries deps, usage, retry count and messages (catalog 2.4). | Open | |
| P3.5 | **System prompts and instructions** | Static and dynamic prompts; instructions are not persisted (catalog 2.5). | Open | |

## Epic: Structured output and ModelRetry — P4

Typed, validated output with automatic self-correction. Reaching it completes milestone M1.

| # | Title | Description | Status | Tracker |
| --- | --- | --- | --- | --- |
| P4.1 | **Output modes** | Tool, Native, Prompted and Text output strategies (catalog 3.1). | Open | |
| P4.2 | **Schema injection and validation** | Pedantigo schema goes in; unmarshal and validate come out (catalog 3.2). | Open | |
| P4.3 | **Output validator hook** | OutputValidator function that can trigger a retry (catalog 3.2). | Open | |
| P4.4 | **ModelRetry loop** | Feed validation errors back to the model within a retry budget (catalog 3.3). | Open | |
| P4.5 | **Schema transformers** | Per-profile schema rewrites such as inlined defs and strict mode (catalog 3.4). | Open | |

## Epic: Message and multimodal protocol — P5

A fully typed conversation substrate with history.

| # | Title | Description | Status | Tracker |
| --- | --- | --- | --- | --- |
| P5.1 | **Message and Part types** | Typed requests, responses and the parts inside them (catalog 5.1). | Open | |
| P5.2 | **Multimodal content** | Image, audio, video, document and binary content (catalog 5.2). | Open | |
| P5.3 | **History serialization** | JSON round-trip with per-part discriminators and message_history (catalog 5.3). | Open | |
| P5.4 | **Thinking parts** | Reasoning output as its own part type (catalog 5.4). | Open | |

## Epic: Tools — P6

The model can call registered Go functions, and the framework executes them.

| # | Title | Description | Status | Tracker |
| --- | --- | --- | --- | --- |
| P6.1 | **Function tools** | Register Go functions and reflect their schemas through pedantigo (catalog 4.1). | Open | |
| P6.2 | **Tool execution loop** | Execute calls and feed results back until final output (catalog 4.1). | Open | |
| P6.3 | **Toolset combinators** | Combined, filtered, prefixed, prepared and wrapper toolsets (catalog 4.2). | Open | |
| P6.4 | **Deferred tools and approval** | Pause on approval, then resume with approve or deny (catalog 4.3). | Open | |

## Epic: Streaming and events — P7

Stream a whole run as typed events. Reaching it completes milestone M2.

| # | Title | Description | Status | Tracker |
| --- | --- | --- | --- | --- |
| P7.1 | **Run-level event stream** | Typed events for parts, tool calls, results and final output (catalog 6.1). | Open | |
| P7.2 | **Deltas and parts manager** | Text, tool-call and thinking deltas reassembled into parts (catalog 6.2). | Open | |
| P7.3 | **Progressive output validation** | Validate the forming output; pedantigo only validates complete JSON today (catalog 6.1). | Open | |
| P7.4 | **UI streaming adapters** | AG-UI and Vercel AI SSE streams (catalog 6.3). | Open | |

## Epic: Reliability and operations — P8

Production safety and visibility.

| # | Title | Description | Status | Tracker |
| --- | --- | --- | --- | --- |
| P8.1 | **Usage accounting and cost** | Count tokens and requests per run and compute cost (catalog 7.1). | Open | |
| P8.2 | **Usage limits** | Hard caps that abort a run with UsageLimitExceeded (catalog 7.2). | Open | |
| P8.3 | **Error taxonomy** | Typed errors for retry, limits, deferral and model failures (catalog 7.3). | Open | |
| P8.4 | **Fallback models** | Try models in order and aggregate errors with errors.Join (catalog 1.6). | Open | |
| P8.5 | **OpenTelemetry instrumentation** | Instrumented Model decorator emitting spans for runs and tools (catalog 7.4). | Open | |
| P8.6 | **Durable execution with Temporal** | Run graph nodes as Temporal activities that resume after a crash (catalog 7.5). | Open | |

## Epic: Breadth and ecosystem — P9

Feature-complete parity with Pydantic AI.

| # | Title | Description | Status | Tracker |
| --- | --- | --- | --- | --- |
| P9.1 | **Remaining backends and providers** | Every backend and provider beyond OpenAI and OpenRouter (catalog 1.2, 1.3). | Open | |
| P9.2 | **Per-family model profiles** | Capability and schema quirks per model family (catalog 1.4). | Open | |
| P9.3 | **Built-in provider tools** | Web search, code execution and others the provider runs (catalog 4.4). | Open | |
| P9.4 | **Common client-side tools** | Ready-made DuckDuckGo and Tavily search tools (catalog 4.5). | Open | |
| P9.5 | **MCP client** | Expose a Model Context Protocol server's tools as a toolset (catalog 4.6). | Open | |
| P9.6 | **Direct API** | One model request with schemas only, no agent loop (catalog 8.1). | Open | |
| P9.7 | **A2A protocol** | Serve and call agents over the Agent-to-Agent protocol (catalog 8.2). | Open | |
| P9.8 | **External framework integrations** | Adapters for LangChain and ACI tools (catalog 8.3). | Open | |
| P9.9 | **CLI** | A command-line REPL over RunSync and RunStream (catalog 8.4). | Open | |
