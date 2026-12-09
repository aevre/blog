package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"blog-server/internal/platform/config"
	logger "blog-server/internal/platform/logging"
	"blog-server/internal/platform/middleware"
	"blog-server/internal/shared/errx"

	"github.com/labstack/echo/v5"
)

type errorLogRecorder struct {
	logger.Logger
	fields  []logger.Field
	entries [][]logger.Field
}

func (l *errorLogRecorder) With(fields ...logger.Field) logger.Logger {
	l.fields = append(l.fields, fields...)
	return l
}

func (l *errorLogRecorder) WithCallerSkip(int) logger.Logger { return l }

func (l *errorLogRecorder) Warn(_ string, fields ...logger.Field) {
	l.entries = append(l.entries, append(l.fields, fields...))
}

func (l *errorLogRecorder) Error(msg string, fields ...logger.Field) {
	l.Warn(msg, fields...)
}

func TestErrorHandlerLogDetailsByEnvironment(t *testing.T) {
	for _, env := range []string{config.EnvDev, config.EnvProd} {
		for _, status := range []int{
			http.StatusUnauthorized,
			http.StatusInternalServerError,
		} {
			t.Run(env+"/"+http.StatusText(status), func(t *testing.T) {
				log := &errorLogRecorder{}
				cfg := &config.Config{
					App: config.AppConfig{Environment: env},
				}

				e := echo.New()
				e.HTTPErrorHandler = ErrorHandler(cfg, log)
				e.Use(middleware.RequestLogger(log))

				e.GET("/test", func(c *echo.Context) error {
					code := errx.CodeUnauthorized
					if status == http.StatusInternalServerError {
						code = errx.CodeInternalError
					}

					return errx.New(code, errors.New("diagnostic reason"))
				})

				res := httptest.NewRecorder()
				req := httptest.NewRequest(
					http.MethodGet,
					"/test",
					http.NoBody,
				)
				e.ServeHTTP(res, req)

				if res.Code != status {
					t.Fatalf("status = %d, want %d", res.Code, status)
				}

				if len(log.entries) != 1 {
					t.Fatalf("log entries = %d, want 1", len(log.entries))
				}

				fields := make(map[string]any)
				for _, field := range log.entries[0] {
					if _, exists := fields[field.Key]; exists {
						t.Fatalf("duplicate field %q", field.Key)
					}
					fields[field.Key] = field.Value
				}

				assertErrorLogDetails(t, fields, env, status)

				if strings.Contains(res.Body.String(), "diagnostic reason") {
					t.Fatal("internal error leaked into HTTP response")
				}
			})
		}
	}
}

func assertErrorLogDetails(
	t *testing.T,
	fields map[string]any,
	env string,
	status int,
) {
	t.Helper()

	_, hasStack := fields["stack"]
	_, hasError := fields["error"]

	wantStack := env == config.EnvDev || status >= 500
	if hasStack != wantStack || !hasError {
		t.Fatalf("unexpected diagnostic fields: %#v", fields)
	}

	wantCode := errx.CodeUnauthorized
	if status == http.StatusInternalServerError {
		wantCode = errx.CodeInternalError
	}

	if fields["code"] != wantCode {
		t.Fatalf("unexpected error code: %#v", fields["code"])
	}

	diagnostic, ok := fields["error"].(error)
	if !ok || !strings.Contains(diagnostic.Error(), "diagnostic reason") {
		t.Fatalf("missing error details: %#v", fields)
	}

	if hasStack {
		stack, ok := fields["stack"].(string)
		if !ok || !strings.Contains(
			stack,
			"TestErrorHandlerLogDetailsByEnvironment",
		) {
			t.Fatal("stack does not identify the error origin")
		}
	}
}
