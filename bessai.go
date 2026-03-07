package bessai

// Client is the main entry point for the BESS AI SDK.
//
// Usage:
//
//	client, err := bessai.NewClient(bessai.WithAPIKey("bess_..."))
//	if err != nil { log.Fatal(err) }
//
//	agents, err := client.Agent.List(ctx, 0, 50)
type Client struct {
	HTTP *HTTPClient

	Agent          *AgentResource
	Call           *CallResource
	PhoneNumber    *PhoneNumberResource
	BatchCall      *BatchCallResource
	Workflow       *WorkflowResource
	Analytics      *AnalyticsResource
	Billing        *BillingResource
	Config         *ConfigResource
	KnowledgeBases *KnowledgeBasesResource
	APIKeys        *APIKeysResource
}

// NewClient creates a new BESS AI client with the given options.
func NewClient(opts ...Option) (*Client, error) {
	cfg, err := resolveConfig(opts...)
	if err != nil {
		return nil, err
	}

	httpClient := newHTTPClient(cfg)

	c := &Client{
		HTTP: httpClient,
	}

	c.Agent = &AgentResource{client: httpClient}
	c.Call = &CallResource{client: httpClient}
	c.PhoneNumber = &PhoneNumberResource{client: httpClient}
	c.BatchCall = &BatchCallResource{client: httpClient}
	c.Workflow = &WorkflowResource{client: httpClient}
	c.Analytics = &AnalyticsResource{client: httpClient}
	c.Billing = &BillingResource{client: httpClient}
	c.Config = &ConfigResource{client: httpClient}
	c.KnowledgeBases = &KnowledgeBasesResource{client: httpClient}
	c.APIKeys = &APIKeysResource{client: httpClient}

	return c, nil
}
