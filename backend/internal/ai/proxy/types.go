package proxy

// Message is a single message in a conversation.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// CompletionRequest is the provider-neutral input to the AI proxy.
type CompletionRequest struct {
	UserID      string
	Provider    string // "anthropic", "openai", "deepseek", "groq", "openrouter"
	Model       string
	System      string
	Messages    []Message
	MaxTokens   int
	Temperature float64
}

// CompletionResponse is the provider-neutral output.
type CompletionResponse struct {
	Content      string
	Model        string
	InputTokens  int
	OutputTokens int
	UsedFallback bool // true if mock fallback was used
}

// ProviderConfig holds decrypted credentials for one provider.
type ProviderConfig struct {
	Provider string
	APIKey   string
	Model    string
}
