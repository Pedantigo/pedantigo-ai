// Package pai is the root of pedantigo-ai, a type-safe LLM agent framework for
// Go built on github.com/Pedantigo/pedantigo/v2/validator.
//
// pedantigo validates data you already have; pedantigo-ai gets validated data
// out of a model and lets the model take actions to produce it. It reuses
// pedantigo's schema generation and struct-tag validator for tool schemas,
// output schemas, and output validation, and adds the LLM-facing runtime
// (models, the agent run loop, tools, the message protocol, streaming, and
// usage/limits) around them.
//
// During the design phase this package exposes only version information. The
// agent, model, output, tool, and message APIs are under active design; see
// ROADMAP.md for the dependency-ordered build plan.
package pai
