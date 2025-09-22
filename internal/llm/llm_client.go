package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type LLMClient struct {
	ApiKey string
	Base   string
	Model  string
}

func NewClient() *LLMClient {
	return &LLMClient{
		ApiKey: os.Getenv("OPENAI_API_KEY"),
		Base:   os.Getenv("OPENAI_API_BASE"),
		Model:  os.Getenv("OPENAI_MODEL"),
	}
}

type LLMRequest struct {
	Prompt string `json:"prompt"`
	Model  string `json:"model"`
}

type LLMResponse struct {
	Choices []struct {
		Text string `json:"text"`
	} `json:"choices"`
}

func (c *LLMClient) SummarizeArticle(title, description string) (string, error) {
	prompt := fmt.Sprintf("Summarize this article in one sentence:\nTitle: %s\nDescription: %s", title, description)
	reqBody := LLMRequest{Prompt: prompt, Model: c.Model}
	data, _ := json.Marshal(reqBody)

	req, err := http.NewRequest("POST", c.Base+"/completions", bytes.NewBuffer(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.ApiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var llmResp LLMResponse
	if err := json.NewDecoder(resp.Body).Decode(&llmResp); err != nil {
		return "", err
	}
	if len(llmResp.Choices) > 0 {
		return llmResp.Choices[0].Text, nil
	}
	return "", nil
}
