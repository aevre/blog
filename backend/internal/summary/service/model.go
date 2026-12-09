// Package service implements summary generation sessions.
package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"blog-server/internal/platform/config"
	logger "blog-server/internal/platform/logging"
	"blog-server/internal/shared/errx"
)

// ModelService defines the interface for LLM-related operations.
type ModelService interface {
	GenerateSummary(ctx context.Context, content string) (<-chan string, <-chan error)
}

// modelService implements the ModelService interface.
type modelService struct {
	cfg *config.Config
	log logger.Logger
}

// NewModelService creates and returns a new ModelService instance.
func NewModelService(cfg *config.Config, log logger.Logger) ModelService {
	return &modelService{cfg: cfg, log: log}
}

// GenerateSummary generates a summary for the given content using LLM streaming.
func (s *modelService) GenerateSummary(
	ctx context.Context,
	content string,
) (text <-chan string, err <-chan error) {
	textCh := make(chan string, 10)
	errCh := make(chan error, 1)

	go func() {
		defer close(textCh)
		defer close(errCh)

		if err := s.streamSummary(ctx, content, textCh); err != nil {
			select {
			case errCh <- err:
			case <-ctx.Done():
			}
		}
	}()

	return textCh, errCh
}

func (s *modelService) streamSummary(
	ctx context.Context,
	content string,
	textCh chan<- string,
) error {
	payload := map[string]any{
		"model": "gpt-4.1-mini",
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": "请为我总结这篇文章（以一百字以内的纯文本格式返回）：" + content,
			},
		},
		"max_tokens": 8000,
		"stream":     true,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return errx.New(
			errx.CodeInternalError,
			fmt.Errorf("marshal llm request payload: %w", err),
		)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"https://models.inference.ai.azure.com/chat/completions",
		bytes.NewReader(body),
	)
	if err != nil {
		return errx.New(
			errx.CodeExternalError,
			fmt.Errorf("create llm request: %w", err),
		)
	}

	req.Header.Set("Authorization", "Bearer "+s.cfg.LLM.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return errx.New(
			errx.CodeExternalError,
			fmt.Errorf("llm request failed: %w", err),
		)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return errx.New(
			errx.CodeExternalError,
			fmt.Errorf("llm request returned status %d", resp.StatusCode),
		)
	}

	return s.readSummaryStream(ctx, resp.Body, textCh)
}

func (s *modelService) readSummaryStream(
	ctx context.Context,
	body io.Reader,
	textCh chan<- string,
) error {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}

		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" {
			continue
		}
		if data == "[DONE]" {
			return sendSummaryText(ctx, textCh, "[DONE]")
		}

		text, err := parseSummaryChunk(data)
		if err != nil {
			s.log.Warn(
				"invalid llm stream chunk",
				logger.String("module", "GenerateSummary"),
				logger.Err(err),
			)
			continue
		}

		if text == "" {
			continue
		}

		if err := sendSummaryText(ctx, textCh, text); err != nil {
			return err
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan llm response: %w", err)
	}

	return nil
}

func parseSummaryChunk(data string) (string, error) {
	var chunk struct {
		Choices []struct {
			Delta struct {
				Content string `json:"content"`
			} `json:"delta"`
		} `json:"choices"`
	}

	if err := json.Unmarshal([]byte(data), &chunk); err != nil {
		return "", err
	}

	if len(chunk.Choices) == 0 {
		return "", nil
	}

	return chunk.Choices[0].Delta.Content, nil
}

func sendSummaryText(
	ctx context.Context,
	textCh chan<- string,
	text string,
) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case textCh <- text:
		return nil
	}
}
