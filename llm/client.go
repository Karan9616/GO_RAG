package llm

import (
	"context"
	"Go_RAG/config"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

// Message is one entry in a chat conversation. Role is typically
// "system", "user", or "assistant"; Content is the text payload. We
// keep our own Message type (rather than re-exporting the SDK's
// ChatCompletionMessageParamUnion) so the rest of the codebase —
// internal/chat, internal/web, internal/rag — stays decoupled from any
// one SDK. Translation to the SDK's union type happens inside this
// package, in toSDKMessages.
//
// The three roles, in plain English:
//
//	system     hidden instruction prepended once at the start of a
//	           conversation — defines persona, scope, formatting
//	           rules. Lives in prompts/system.md in this project.
//	user       the human-typed message you want answered.
//	assistant  the model's reply. We append every reply back into
//	           history so the next turn has context to refer to.
//
// (Some APIs add a "tool" role for function-calling responses; we
// don't use it here.)
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Client is a thin wrapper over the openai-go SDK client targeting one
// OpenAI-compatible endpoint. Construct with New; reuse across calls so
// the underlying HTTP client can pool connections.
type Client struct {
	cfg config.Config
	sdk openai.Client
}

func New(cfg config.Config) *Client {
	return NewClient(cfg,cfg.BaseURL,cfg.APIKey)
}

func NewEmbedder(cfg config.Config) *Client {
	return NewEmbedderClient(cfg,cfg.EmbeddingBaseURL,cfg.EmbeddingAPIKey)
}

func NewClient(cfg config.Config,BaseURL string,APIKey string) *Client {
	opts := []option.RequestOption{}

	if BaseURL != "" {
		opts = append(opts, option.WithBaseURL(BaseURL))
	}
	if APIKey != "" {
		opts = append(opts, option.WithAPIKey(APIKey))
	}

	return &Client{cfg: cfg, sdk: openai.NewClient(opts...)}
}

func NewEmbedderClient(cfg config.Config,BaseURL string,APIKey string) *Client {
	opts := []option.RequestOption{}

	if BaseURL != "" {
		opts = append(opts, option.WithBaseURL(BaseURL))
	}
	if APIKey != "" {
		opts = append(opts, option.WithAPIKey(APIKey))
	}

	return &Client{cfg: cfg, sdk: openai.NewClient(opts...)}
}

// ChatStream is the streaming counterpart to Chat. It opens a streaming
// chat-completions request and invokes onDelta with each content
// fragment as it arrives. The fully assembled Message is returned once
// the server signals completion.
func (c *Client) ChatStream(ctx context.Context, messages []Message, onDelta func(string)) (Message, error) {
	stream := c.sdk.Chat.Completions.NewStreaming(ctx, openai.ChatCompletionNewParams{
		Model:    c.cfg.Model,
		Messages: toSDKMessages(messages),
	})
	defer stream.Close()

	var content strings.Builder
	role := "assistant"

	for stream.Next() {
		chunk := stream.Current()
		if len(chunk.Choices) == 0 {
			continue
		}
		delta := chunk.Choices[0].Delta
		if delta.Role != "" {
			role = delta.Role
		}

		if delta.Content != "" {
			content.WriteString(delta.Content)
			if onDelta != nil {
				onDelta(delta.Content)
			}
		}
	}

	if err := stream.Err(); err != nil {
		return Message{}, err
	}

	return Message{Role: role, Content: content.String()}, nil

}

// toSDKMessages converts our role-tagged Message slice to the SDK's
// param-union form.
func toSDKMessages(messages []Message) []openai.ChatCompletionMessageParamUnion {
	out := make([]openai.ChatCompletionMessageParamUnion, 0, len(messages))

	for _, m := range messages {
		switch m.Role {
		case "system":
			out = append(out, openai.SystemMessage(m.Content))
		case "assistant":
			out = append(out, openai.AssistantMessage(m.Content))
		default:
			out = append(out, openai.UserMessage(m.Content))
		}
	}

	return out
}