package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/iklougman/go-url-classifier/internal/model"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

func ClassifyURL(url string) (model.ClassifyResponse, error) {

	apiKey, _ := os.LookupEnv("OPENAI_API_KEY")

	client := openai.NewClient(
		option.WithAPIKey(apiKey),
	)

	params := openai.ChatCompletionNewParams{
		Model: openai.ChatModelGPT4oMini,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage("Classify this URL: https://www.lufthansa.com. Return JSON with issuer, carrier, and type."),
		},
	}

	resp, err := client.Chat.Completions.New(context.Background(), params)
	if err != nil {
		log.Fatalf("Chat completion error: %v", err)
	}

	// Get raw text from model
	raw := resp.Choices[0].Message.Content
	print(raw)
	// Unmarshal into our struct
	var parsed model.ClassifyResponse
	parsed.URL = url
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return model.ClassifyResponse{}, fmt.Errorf("failed to unmarshal JSON: %w\nraw response: %s", err, raw)
	}
	return parsed, nil
}
