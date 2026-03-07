# Changelog

All notable changes to the BESS AI Go SDK will be documented in this file.

## [0.1.0] - 2025-03-07

### Added
- Initial release of the BESS AI Go SDK
- 10 resource clients: Agent, Call, PhoneNumber, BatchCall, Workflow, Analytics, Billing, Config, KnowledgeBases, APIKeys
- 95 methods covering the full BESS AI API surface
- Functional options pattern for client configuration
- Retry with exponential backoff and jitter
- Typed error hierarchy (AuthenticationError, NotFoundError, RateLimitError, etc.)
- WebSocket streaming support via nhooyr.io/websocket
- Multipart file upload for agent/workflow import and knowledge base documents
- Full type definitions with JSON struct tags
- context.Context support on all methods
- Environment variable fallback for API key and base URL
