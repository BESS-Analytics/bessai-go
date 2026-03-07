// Package bessai provides a Go client for the BESS AI Voice Platform API.
//
// Usage:
//
//	client, err := bessai.NewClient(bessai.WithAPIKey("bess_..."))
//	agents, err := client.Agent.List(ctx, 0, 50)
package bessai

const Version = "0.1.0"
