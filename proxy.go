package main

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"time"
)

const traceIDHeader = "X-Trace-ID"

func newProxy(cfg config) http.Handler {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(cfg.upstream)
			request.SetXForwarded()
			request.Out.Header.Set(apiKeyHeader, cfg.apiKey)
			request.Out.Header.Set(traceIDHeader, request.In.Header.Get(traceIDHeader))
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.ErrorContext(r.Context(), "upstream request failed",
				"trace_id", r.Header.Get(traceIDHeader),
				"method", r.Method,
				"path", r.URL.Path,
				"status", http.StatusBadGateway,
				"error", err,
			)
			http.Error(w, "upstream service unavailable", http.StatusBadGateway)
		},
	}
	return requestLogger(proxy)
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := r.Header.Get(traceIDHeader)
		if traceID == "" {
			var err error
			traceID, err = newTraceID()
			if err != nil {
				slog.WarnContext(r.Context(), "failed to generate trace ID", "error", err)
			}
		}
		r = r.Clone(r.Context())
		r.Header = r.Header.Clone()
		r.Header.Set(traceIDHeader, traceID)

		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(recorder, r)

		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}
		slog.InfoContext(r.Context(), "HTTP request",
			"trace_id", traceID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func newTraceID() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(id[:]), nil
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func (w *statusRecorder) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
