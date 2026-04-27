package provider

import (
	"net/http"

	"nofx/mcp"
)

const (
	DefaultOpenRouterBaseURL = "https://openrouter.ai/api/v1"
	DefaultOpenRouterModel   = "deepseek/deepseek-v3.2-speciale"
)

func init() {
	mcp.RegisterProvider(mcp.ProviderOpenRouter, func(opts ...mcp.ClientOption) mcp.AIClient {
		return NewOpenRouterClientWithOptions(opts...)
	})
}

type OpenRouterClient struct {
	*mcp.Client
}

func (c *OpenRouterClient) BaseClient() *mcp.Client { return c.Client }

func NewOpenRouterClient() mcp.AIClient {
	return NewOpenRouterClientWithOptions()
}

func NewOpenRouterClientWithOptions(opts ...mcp.ClientOption) mcp.AIClient {
	openRouterOpts := []mcp.ClientOption{
		mcp.WithProvider(mcp.ProviderOpenRouter),
		mcp.WithModel(DefaultOpenRouterModel),
		mcp.WithBaseURL(DefaultOpenRouterBaseURL),
	}

	allOpts := append(openRouterOpts, opts...)
	baseClient := mcp.NewClient(allOpts...).(*mcp.Client)

	openRouterClient := &OpenRouterClient{
		Client: baseClient,
	}

	baseClient.Hooks = openRouterClient
	return openRouterClient
}

func (c *OpenRouterClient) SetAPIKey(apiKey string, customURL string, customModel string) {
	c.APIKey = apiKey

	if len(apiKey) > 8 {
		c.Log.Infof("🔧 [MCP] OpenRouter API Key: %s...%s", apiKey[:4], apiKey[len(apiKey)-4:])
	}
	if customURL != "" {
		c.BaseURL = customURL
		c.Log.Infof("🔧 [MCP] OpenRouter using custom BaseURL: %s", customURL)
	} else {
		c.Log.Infof("🔧 [MCP] OpenRouter using default BaseURL: %s", c.BaseURL)
	}
	if customModel != "" {
		c.Model = customModel
		c.Log.Infof("🔧 [MCP] OpenRouter using custom Model: %s", customModel)
	} else {
		c.Log.Infof("🔧 [MCP] OpenRouter using default Model: %s", c.Model)
	}
}

func (c *OpenRouterClient) SetAuthHeader(reqHeaders http.Header) {
	c.Client.SetAuthHeader(reqHeaders)
}
