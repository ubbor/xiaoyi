package service

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"xiaoyi-backend/config"
	"xiaoyi-backend/internal/store"
)

type ChatService struct {
	store      *store.Store
	httpClient *http.Client
}

func NewChatService(s *store.Store) *ChatService {
	return &ChatService{
		store: s,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

type ChatReq struct {
	Model    string    `json:"model"`
	Messages []MsgItem `json:"messages"`
	Stream   bool      `json:"stream"`
}

type MsgItem struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type StreamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
}

type SendMessageResult struct {
	ConversationID uint64
	ContentCh      <-chan string
	ErrCh          <-chan error
}

func (s *ChatService) SendMessage(userID, convID uint64, message string) (*SendMessageResult, error) {
	if convID == 0 {
		conv, err := s.store.CreateConversation(userID, trunc(message, 32))
		if err != nil {
			return nil, fmt.Errorf("create conversation: %w", err)
		}
		convID = conv.ID
	} else if _, ok := s.store.GetConversation(convID, userID); !ok {
		conv, err := s.store.CreateConversation(userID, trunc(message, 32))
		if err != nil {
			return nil, fmt.Errorf("create conversation: %w", err)
		}
		convID = conv.ID
	}

	s.store.SaveMessage(&store.Message{
		ConversationID: convID,
		Role:           "user",
		Content:        message,
	})

	history := s.store.ListMessages(convID)
	messages := []MsgItem{{Role: "system", Content: config.SystemPrompt}}
	for _, h := range history {
		messages = append(messages, MsgItem{Role: h.Role, Content: h.Content})
	}

	contentCh := make(chan string, 100)
	errCh := make(chan error, 1)

	go func() {
		defer close(contentCh)
		defer close(errCh)
		fullContent, err := s.callDeepSeekStream(messages, contentCh)
		if err != nil {
			errCh <- err
			return
		}
		s.store.SaveMessage(&store.Message{
			ConversationID: convID,
			Role:           "assistant",
			Content:        fullContent,
		})
	}()

	return &SendMessageResult{ConversationID: convID, ContentCh: contentCh, ErrCh: errCh}, nil
}

func (s *ChatService) callDeepSeekStream(messages []MsgItem, contentCh chan<- string) (string, error) {
	reqBody := ChatReq{Model: config.LLMModel, Messages: messages, Stream: true}
	bodyBytes, _ := json.Marshal(reqBody)

	u := strings.TrimRight(config.LLMBaseURL, "/") + "/chat/completions"
	req, err := http.NewRequest("POST", u, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+config.LLMApiKey)
	req.Header.Set("Accept", "text/event-stream")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("llm request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("llm error %d: %s", resp.StatusCode, string(body))
	}

	var fullContent strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 64*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || line == "data: [DONE]" {
			continue
		}
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var chunk StreamChunk
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &chunk); err != nil {
			continue
		}
		if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
			content := chunk.Choices[0].Delta.Content
			fullContent.WriteString(content)
			contentCh <- content
		}
	}
	if err := scanner.Err(); err != nil {
		return fullContent.String(), fmt.Errorf("scan: %w", err)
	}
	return fullContent.String(), nil
}

func (s *ChatService) GetHistory(convID, userID uint64) ([]*store.Message, error) {
	if _, ok := s.store.GetConversation(convID, userID); !ok {
		return nil, fmt.Errorf("conversation not found")
	}
	return s.store.ListMessages(convID), nil
}

func (s *ChatService) ListConversations(userID uint64) []*store.Conversation {
	return s.store.ListConversations(userID)
}

func (s *ChatService) DeleteConversation(convID, userID uint64) {
	s.store.DeleteConversation(convID, userID)
}

func trunc(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
