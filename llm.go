package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const openRouterURL = "https://openrouter.ai/api/v1/chat/completions"
const defaultModel = "deepseek/deepseek-v4-flash"

var llmClient = &http.Client{Timeout: 3 * time.Minute}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// handleExplain proxies a chat about one subtitle line to OpenRouter and
// streams the answer back as plain text chunks.
func handleExplain(w http.ResponseWriter, r *http.Request, _ *User) {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		jsonError(w, http.StatusServiceUnavailable, "服务端未配置 OPENROUTER_API_KEY,请在二进制旁边的 .env 文件里设置")
		return
	}

	var req struct {
		Title    string        `json:"title"`
		Sentence string        `json:"sentence"`
		Context  string        `json:"context"`
		Messages []chatMessage `json:"messages"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Sentence == "" || len(req.Messages) == 0 {
		jsonError(w, http.StatusBadRequest, "bad request")
		return
	}

	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = defaultModel
	}

	system := fmt.Sprintf(`你是一名外语精听学习助手。用户正在听的音频是《%s》,当前选中了这句话:

%s

上下文(前后句):
%s

请围绕这句话回答用户的问题:讲清楚句子含义、语法结构、重点词汇和短语的用法,必要时给出例句。用中文回答,用 Markdown 排版,简洁不啰嗦。`, req.Title, req.Sentence, req.Context)

	body, _ := json.Marshal(map[string]any{
		"model":    model,
		"stream":   true,
		"messages": append([]chatMessage{{Role: "system", Content: system}}, req.Messages...),
	})

	apiURL := os.Getenv("OPENROUTER_URL")
	if apiURL == "" {
		apiURL = openRouterURL
	}
	orReq, err := http.NewRequestWithContext(r.Context(), http.MethodPost, apiURL, bytes.NewReader(body))
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	orReq.Header.Set("Authorization", "Bearer "+apiKey)
	orReq.Header.Set("Content-Type", "application/json")

	resp, err := llmClient.Do(orReq)
	if err != nil {
		jsonError(w, http.StatusBadGateway, "无法连接 OpenRouter: "+err.Error())
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		jsonError(w, http.StatusBadGateway, fmt.Sprintf("OpenRouter 错误 (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(detail))))
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Accel-Buffering", "no") // disable nginx buffering if proxied
	flusher, _ := w.(http.Flusher)

	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		data, ok := strings.CutPrefix(line, "data: ")
		if !ok || data == "[DONE]" {
			continue
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil {
			continue
		}
		if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
			io.WriteString(w, chunk.Choices[0].Delta.Content)
			if flusher != nil {
				flusher.Flush()
			}
		}
	}
}
