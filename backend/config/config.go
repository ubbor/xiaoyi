package config

import (
	"bufio"
	"os"
	"strings"
)

var (
	ServerPort   string
	LLMApiKey    string
	LLMBaseURL   string
	LLMModel     string
	SystemPrompt string
)

func Load() {
	loadDotEnv()

	ServerPort = getEnv("SERVER_PORT", "8080")
	LLMApiKey = os.Getenv("LLM_API_KEY")
	LLMBaseURL = os.Getenv("LLM_BASE_URL")
	LLMModel = getEnv("LLM_MODEL", "deepseek-chat")

	SystemPrompt = getEnv("SYSTEM_PROMPT",
		"你是一个友好、有帮助的 AI 助手。你可以回答各类问题，帮助用户完成任务。"+
			"请用简洁清晰的中文回复，适当使用 Markdown 格式让内容更易读。"+
			"对于复杂问题，可以分点回答。保持亲切自然的语气。")
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func loadDotEnv() {
	f, err := os.Open(".env")
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key, val := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
}
