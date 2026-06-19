package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"strconv"
)

func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logEntry(r)
		next.ServeHTTP(w, r)
	})
}

func logEntry(r *http.Request) {
	buf := &bytes.Buffer{}

	buf.WriteString(r.Method)
	buf.WriteString(" ")
	buf.WriteString(r.URL.String())
	buf.WriteString(" ")
	buf.WriteString(r.Proto)
	buf.WriteString(" ")
	buf.WriteString(strconv.FormatInt(r.ContentLength, 10))
	buf.WriteString(" ")
	buf.WriteString(r.RemoteAddr)

	slog.Debug(buf.String())
}
