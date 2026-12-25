// Package metrics serves the run and queue metrics in the Prometheus text format on /metrics. Run
// metrics are read from the recorded runs, the same rows as the history, and queue metrics from the
// queue itself: a restart loses nothing. Every process serves the same totals, so a query over
// several takes their maximum, not their sum.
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
	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

// queryTimeout bounds the read of one scrape.
const queryTimeout = 5 * time.Second

var (
	totalDesc = prometheus.NewDesc("area_runs_total",
		"Runs that reached a final status.", []string{"status"}, nil)
	durationDesc = prometheus.NewDesc("area_run_duration_seconds",
		"Time from the creation of a run to its final status.", []string{"status"}, nil)
	jobsDesc = prometheus.NewDesc("area_queue_jobs",
		"Jobs in the queue, completed ones excluded.", []string{"kind", "state"}, nil)
	ageDesc = prometheus.NewDesc("area_queue_oldest_available_age_seconds",
		"How long the oldest job waiting for a worker has been due.", []string{"kind"}, nil)
)

// Reader reads the run aggregates, one row per status and duration bucket.
type Reader interface {
	ReadRunStats(ctx context.Context) ([]db.ReadRunStatsRow, error)
}

// Queue reads the state of the work queue.
type Queue interface {
	Stats(ctx context.Context) ([]queue.JobStat, error)
}

// Clock gives the current time.
type Clock interface {
	Now() time.Time
}

// Collector turns the recorded runs and the queue into metrics when they are scraped.
type Collector struct {
	reader Reader
	queue  Queue
	kinds  []string
	clock  Clock
	ttl    time.Duration
	logger *slog.Logger

	mu     sync.Mutex
	rows   []db.ReadRunStatsRow
	jobs   []queue.JobStat
	err    error
	readAt time.Time
}

// New returns a collector that reads the database at most once per ttl, whether the read succeeds or
// not: a database that is slow to answer is not asked again at every scrape. The job kinds given
// are served as zero while they have no job, so that their series always exist.
func New(reader Reader, q Queue, kinds []string, clock Clock, ttl time.Duration, logger *slog.Logger) *Collector {
	return &Collector{reader: reader, queue: q, kinds: kinds, clock: clock, ttl: ttl, logger: logger}
}

// Describe implements prometheus.Collector.
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- totalDesc
	ch <- durationDesc
	ch <- jobsDesc
	ch <- ageDesc
}

// Collect implements prometheus.Collector. A failed read fails the scrape, so that the monitoring
// tool sees the target down rather than stale or empty figures.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	rows, jobs, err := c.read()
	if err != nil {
		c.logger.Warn("engine metrics not readable", slog.Any("error", err))
		ch <- prometheus.NewInvalidMetric(totalDesc, errors.New("engine metrics not readable"))
		return
	}
	c.collectQueue(ch, jobs)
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

func (c *Collector) collectQueue(ch chan<- prometheus.Metric, stats []queue.JobStat) {
	counts := map[[2]string]int64{}
	ages := map[string]time.Duration{}
	for _, kind := range c.kinds {
		ages[kind] = 0
		for _, state := range queue.States() {
			counts[[2]string{kind, state}] = 0
		}
	}
	for _, s := range stats {
		counts[[2]string{s.Kind, s.State}] = s.Count
		ages[s.Kind] = max(ages[s.Kind], s.OldestAge)
	}
	for k, n := range counts {
		ch <- prometheus.MustNewConstMetric(jobsDesc, prometheus.GaugeValue, float64(n), k[0], k[1])
	}
	for kind, age := range ages {
		ch <- prometheus.MustNewConstMetric(ageDesc, prometheus.GaugeValue, age.Seconds(), kind)
	}
}

func (c *Collector) read() ([]db.ReadRunStatsRow, []queue.JobStat, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.clock.Now()
	if !c.readAt.IsZero() && now.Sub(c.readAt) < c.ttl {
		return c.rows, c.jobs, c.err
	}
	// Collect receives no context.
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()
	var jobs []queue.JobStat
	rows, err := c.reader.ReadRunStats(ctx)
	if err != nil {
		err = fmt.Errorf("metrics: read runs: %w", err)
	} else if jobs, err = c.queue.Stats(ctx); err != nil {
		err = fmt.Errorf("metrics: read queue: %w", err)
	}
	if err != nil {
		rows, jobs = nil, nil
	}
	c.rows, c.jobs, c.err, c.readAt = rows, jobs, err, now
	return c.rows, c.jobs, c.err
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
