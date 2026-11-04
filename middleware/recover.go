package middleware

import (
	"log/slog"
	"net/http"
	"runtime"
)

const (
	attrErr        = "error"
	attrStackTrace = "stack_trace"
	attrHTTPMethod = "http_method"
	attrPath       = "path"
)

func Recover(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					buf := make([]byte, 4096)
					n := runtime.Stack(buf, false)
					stackTrace := string(buf[:n])

					log.Error(
						"request panic",
						attrErr, err,
						attrHTTPMethod, r.Method,
						attrPath, r.URL.Path,
						attrStackTrace, stackTrace,
					)

					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				}

			}()

			next.ServeHTTP(w, r)
		})
	}
}
