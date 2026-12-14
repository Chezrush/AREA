// Package metrics counts the runs that end and serves them in the Prometheus
// text format on /metrics.
package metrics

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Final statuses a run can end with today; each starts at zero, so that a
// failure rate can be computed before the first failure.
var statuses = []string{"succeeded", "failed"}

// Runs holds the run metrics of one process.
type Runs struct {
	registry *prometheus.Registry
	total    *prometheus.CounterVec
	duration *prometheus.HistogramVec
}

// New returns run metrics on their own registry.
func New() *Runs {
	r := &Runs{
		registry: prometheus.NewRegistry(),
		total: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "area_runs_total",
			Help: "Runs that reached a final status.",
		}, []string{"status"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "area_run_duration_seconds",
			Help: "Time from the creation of a run to its final status.",
			// From a run of one fast reaction to one whose steps were retried for minutes.
			Buckets: []float64{0.1, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300, 600, 1800, 3600},
		}, []string{"status"}),
	}
	r.registry.MustRegister(r.total, r.duration)
	for _, s := range statuses {
		r.total.WithLabelValues(s)
		r.duration.WithLabelValues(s)
	}
	return r
}

// RunFinished records a run that reached status after d.
func (r *Runs) RunFinished(status string, d time.Duration) {
	r.total.WithLabelValues(status).Inc()
	r.duration.WithLabelValues(status).Observe(max(d, 0).Seconds())
}

// Handler serves the metrics on /metrics only.
func (r *Runs) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(r.registry, promhttp.HandlerOpts{}))
	return mux
}

// Server serves a handler until its context is done.
type Server struct {
	srv *http.Server
	lis net.Listener
}

// Listen opens addr now, so that a wrong or taken address stops the start.
func Listen(ctx context.Context, addr string, h http.Handler, logger *slog.Logger) (*Server, error) {
	lis, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("metrics: listen on %s: %w", addr, err)
	}
	return &Server{
		lis: lis,
		srv: &http.Server{
			Handler:           h,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
			ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
		},
	}, nil
}

// Addr is the address the server listens on.
func (s *Server) Addr() string { return s.lis.Addr().String() }

// Run serves until ctx is done, then gives requests in flight up to
// shutdownTimeout.
func (s *Server) Run(ctx context.Context, shutdownTimeout time.Duration) error {
	serveErr := make(chan error, 1)
	go func() { serveErr <- s.srv.Serve(s.lis) }()
	select {
	case err := <-serveErr:
		return fmt.Errorf("metrics: serve: %w", err)
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := s.srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("metrics: shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("metrics: serve: %w", err)
	}
	return nil
}

// Close releases the listener of a server that never ran.
func (s *Server) Close() error {
	return s.lis.Close()
}
