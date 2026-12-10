package gateway

import (
	"net/http"
	"time"

	"github.com/rvldodo/pulse/internal/platform/rpc"
)

func (a *API) observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start, id := time.Now(), rpc.NewRequestID()
		w.Header().Set(rpc.HeaderRequestID, id)
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r.WithContext(rpc.WithRequestID(r.Context(), id)))
		a.log.InfoContext(
			r.Context(),
			"http",
			"method",
			r.Method,
			"path",
			r.URL.Path,
			"status",
			rec.status,
			"ms",
			time.Since(start).Milliseconds(),
			"request_id",
			id,
		)
	})
}

type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
