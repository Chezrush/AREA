// Package metrics serves the run metrics in the Prometheus text format on /metrics. They are read
// from the recorded runs, the same rows as the history: a restart loses nothing. Every process serves
// the same totals, so a query over several takes their maximum, not their sum.
package metrics

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/Chezrush/AREA/server/internal/engine/store/db"
)

// queryTimeout bounds the read of one scrape.
const queryTimeout = 5 * time.Second

var (
	totalDesc = prometheus.NewDesc("area_runs_total",
		"Runs that reached a final status.", []string{"status"}, nil)
	durationDesc = prometheus.NewDesc("area_run_duration_seconds",
		"Time from the creation of a run to its final status.", []string{"status"}, nil)
)

// Reader reads the run aggregates, one row per status and duration bucket.
type Reader interface {
	ReadRunStats(ctx context.Context) ([]db.ReadRunStatsRow, error)
}

// Clock gives the current time.
type Clock interface {
	Now() time.Time
}

// Collector turns the recorded runs into metrics when they are scraped.
type Collector struct {
	reader Reader
	clock  Clock
	ttl    time.Duration
	logger *slog.Logger

	mu     sync.Mutex
	rows   []db.ReadRunStatsRow
	err    error
	readAt time.Time
}

// New returns a collector that reads the database at most once per ttl, whether the read succeeds or
// not: a database that is slow to answer is not asked again at every scrape.
func New(reader Reader, clock Clock, ttl time.Duration, logger *slog.Logger) *Collector {
	return &Collector{reader: reader, clock: clock, ttl: ttl, logger: logger}
}

// Describe implements prometheus.Collector.
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- totalDesc
	ch <- durationDesc
}

// Collect implements prometheus.Collector. A failed read fails the scrape, so that the monitoring
// tool sees the target down rather than stale or empty figures.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	rows, err := c.read()
	if err != nil {
		c.logger.Warn("run metrics not readable", slog.Any("error", err))
		ch <- prometheus.NewInvalidMetric(totalDesc, errors.New("run metrics not readable"))
		return
	}
	for start := 0; start < len(rows); {
		end := start
		buckets := map[float64]uint64{}
		for ; end < len(rows) && rows[end].Status == rows[start].Status; end++ {
			buckets[rows[end].Le] = uint64(max(rows[end].BucketRuns, 0))
		}
		status, count := rows[start].Status, uint64(max(rows[start].Runs, 0))
		ch <- prometheus.MustNewConstMetric(totalDesc, prometheus.CounterValue, float64(count), status)
		ch <- prometheus.MustNewConstHistogram(durationDesc, count, rows[start].DurationSumSeconds, buckets, status)
		start = end
	}
}

func (c *Collector) read() ([]db.ReadRunStatsRow, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.clock.Now()
	if !c.readAt.IsZero() && now.Sub(c.readAt) < c.ttl {
		return c.rows, c.err
	}
	// Collect receives no context.
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()
	rows, err := c.reader.ReadRunStats(ctx)
	if err != nil {
		rows, err = nil, fmt.Errorf("metrics: read runs: %w", err)
	}
	c.rows, c.err, c.readAt = rows, err, now
	return c.rows, c.err
}

// Handler serves the metrics on /metrics only.
func (c *Collector) Handler() http.Handler {
	registry := prometheus.NewRegistry()
	registry.MustRegister(c)
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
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
