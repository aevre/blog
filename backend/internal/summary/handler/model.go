// Package handler exposes summary HTTP and streaming endpoints.
package handler

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	logger "blog-server/internal/platform/logging"
	"blog-server/internal/shared/errx"
	"blog-server/internal/shared/httpx"
	"blog-server/internal/summary/service"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

// ModelHandler defines the interface for model HTTP handlers.
type ModelHandler interface {
	CreateSummarySession(c *echo.Context) error
	SummaryStream(c *echo.Context) error
}

// Session represents an SSE streaming session.
type Session struct {
	Content  string
	TaskType string
	TextCh   <-chan string
	ErrCh    <-chan error
}

// modelHandler implements the ModelHandler interface.
type modelHandler struct {
	log      logger.Logger
	svc      service.ModelService
	sessions *sync.Map
}

// NewModelHandler creates a new model handler instance.
func NewModelHandler(log logger.Logger, svc service.ModelService) ModelHandler {
	return &modelHandler{
		log:      log,
		svc:      svc,
		sessions: &sync.Map{},
	}
}

// CreateSummarySession creates a new summarization session.
func (h *modelHandler) CreateSummarySession(c *echo.Context) error {
	req := new(struct {
		Content string `json:"content" validate:"required"`
	})
	if err := c.Bind(req); err != nil {
		return errx.New(errx.CodeInvalidParam, err)
	}

	sessionID := uuid.New().String()

	session := &Session{
		Content:  req.Content,
		TaskType: "summary",
		TextCh:   nil,
		ErrCh:    nil,
	}

	h.sessions.Store(sessionID, session)

	return httpx.OK(c, map[string]string{
		"sessionId": sessionID,
	})
}

// SummaryStream handles SSE streaming for summarization.
func (h *modelHandler) SummaryStream(c *echo.Context) error {
	sessionID := c.Param("sessionId")
	return h.stream(c, sessionID)
}

// stream handles the SSE streaming logic for a given session.
func (h *modelHandler) stream(c *echo.Context, sessionID string) error {
	session, err := h.loadStreamSession(sessionID)
	if err != nil {
		return err
	}
	defer h.sessions.Delete(sessionID)

	if err := h.initStreamSession(c, sessionID, session); err != nil {
		return err
	}

	return h.writeStream(c, session)
}

func (h *modelHandler) loadStreamSession(sessionID string) (*Session, error) {
	v, ok := h.sessions.Load(sessionID)
	if !ok {
		h.log.Warn("session not found")
		return nil, errx.New(
			errx.CodeNotFound,
			fmt.Errorf("session %s not found", sessionID),
		)
	}

	session, ok := v.(*Session)
	if !ok {
		return nil, errx.New(
			errx.CodeInternalError,
			fmt.Errorf("invalid session type"),
		)
	}

	return session, nil
}

func (h *modelHandler) initStreamSession(
	c *echo.Context,
	sessionID string,
	session *Session,
) error {
	if session.TextCh != nil || session.ErrCh != nil {
		return nil
	}

	switch session.TaskType {
	case "summary":
		session.TextCh, session.ErrCh = h.svc.GenerateSummary(
			c.Request().Context(),
			session.Content,
		)
	default:
		return errx.New(
			errx.CodeInvalidParam,
			fmt.Errorf("unsupported task type"),
		)
	}

	h.sessions.Store(sessionID, session)
	return nil
}

func (h *modelHandler) writeStream(
	c *echo.Context,
	session *Session,
) error {
	w := c.Response()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	rc := http.NewResponseController(w)

	for {
		select {
		case <-c.Request().Context().Done():
			return nil

		case err, ok := <-session.ErrCh:
			if !ok {
				session.ErrCh = nil
				continue
			}
			if err != nil {
				return writeSSEEvent(rc, w, "error", err.Error())
			}

		case text, ok := <-session.TextCh:
			if !ok {
				session.TextCh = nil
				continue
			}
			if err := writeSSEText(rc, w, text); err != nil {
				return err
			}
			if text == "[DONE]" {
				return nil
			}
		}

		if session.TextCh == nil && session.ErrCh == nil {
			return nil
		}
	}
}

func writeSSEEvent(
	rc *http.ResponseController,
	w io.Writer,
	event string,
	data string,
) error {
	if _, err := fmt.Fprintf(
		w,
		"event: %s\ndata: %s\n\n",
		event,
		data,
	); err != nil {
		return err
	}

	return rc.Flush()
}

func writeSSEText(
	rc *http.ResponseController,
	w io.Writer,
	text string,
) error {
	if text == "" {
		return nil
	}

	for line := range strings.SplitSeq(text, "\n") {
		if _, err := fmt.Fprintf(w, "data: %s\n\n", line); err != nil {
			return err
		}
	}

	return rc.Flush()
}

// RegisterModelRoutes registers all model-related routes.
func RegisterModelRoutes(r *echo.Group, h ModelHandler) {
	group := r.Group("/model")
	group.POST("/summarize", h.CreateSummarySession)
	group.GET("/summarize/:sessionId", h.SummaryStream)
}
