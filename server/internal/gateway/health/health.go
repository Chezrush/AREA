// Package health vérifie l'état des services internes dont dépend la gateway.
package health

import (
	"context"
	"sync"
	"time"

	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

// Dependency est un service interne interrogé via le protocole standard grpc.health.v1.
type Dependency struct {
	Name   string
	Client healthpb.HealthClient
}

// Result est l'état d'un service interne. Err est un code court (« DeadlineExceeded »,
// « Unavailable », « NOT_SERVING ») : /health est public, le message d'erreur complet n'en sort pas.
type Result struct {
	OK      bool
	Latency time.Duration
	Err     string
}

// Report est l'état de l'ensemble des services internes.
type Report struct {
	OK     bool
	Checks map[string]Result
}

// Checker interroge les dépendances en parallèle, chacune avec son propre délai maximal : un
// service lent ne retarde pas la vérification des autres au-delà de ce délai.
type Checker struct {
	deps    []Dependency
	timeout time.Duration
}

// NewChecker crée un Checker pour les dépendances données.
func NewChecker(timeout time.Duration, deps ...Dependency) *Checker {
	return &Checker{deps: deps, timeout: timeout}
}

// Check interroge toutes les dépendances et agrège leur état.
func (c *Checker) Check(ctx context.Context) Report {
	results := make([]Result, len(c.deps))
	var wg sync.WaitGroup
	for i, dep := range c.deps {
		wg.Go(func() { results[i] = c.checkOne(ctx, dep) })
	}
	wg.Wait()

	report := Report{OK: true, Checks: make(map[string]Result, len(c.deps))}
	for i, dep := range c.deps {
		report.Checks[dep.Name] = results[i]
		report.OK = report.OK && results[i].OK
	}
	return report
}

func (c *Checker) checkOne(ctx context.Context, dep Dependency) Result {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	start := time.Now()
	resp, err := dep.Client.Check(ctx, &healthpb.HealthCheckRequest{})
	res := Result{Latency: time.Since(start)}
	switch {
	case err != nil:
		res.Err = status.Code(err).String()
	case resp.GetStatus() != healthpb.HealthCheckResponse_SERVING:
		res.Err = resp.GetStatus().String()
	default:
		res.OK = true
	}
	return res
}
