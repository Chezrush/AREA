// Package health vérifie l'état des services internes dont dépend la gateway.
package health

import (
	"context"
	"sync"
	"time"

	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
)

// MaxTimeout is the longest a whole check may take, whatever the configuration asks: /health answers
// within one second, transport included.
const MaxTimeout = 900 * time.Millisecond

// DatabaseName is the entry of the database in a report.
const DatabaseName = "database"

// Dependency est un service interne interrogé via le protocole standard grpc.health.v1.
type Dependency struct {
	Name   string
	Client healthpb.HealthClient
	// Database marks a service that has a database: it is also asked whether it reaches it.
	Database bool
}

// Result is the state of one dependency. Err is a short code (`DeadlineExceeded`, `Unavailable`,
// `NOT_SERVING`): /health is public, so the full error message never leaves through it.
type Result struct {
	OK      bool
	Latency time.Duration
	Err     string
}

// Report is the state of every dependency: the internal services and, through them, the database.
type Report struct {
	OK     bool
	Checks map[string]Result
}

// Checker asks every dependency in parallel, under one deadline for the whole check.
type Checker struct {
	deps    []Dependency
	timeout time.Duration
}

// NewChecker returns a Checker of the dependencies. A timeout above MaxTimeout is lowered to it.
func NewChecker(timeout time.Duration, deps ...Dependency) *Checker {
	return &Checker{deps: deps, timeout: min(timeout, MaxTimeout)}
}

// Check asks every dependency and aggregates their state.
func (c *Checker) Check(ctx context.Context) Report {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	services := make([]Result, len(c.deps))
	databases := make([]Result, len(c.deps))
	var wg sync.WaitGroup
	for i, dep := range c.deps {
		wg.Go(func() { services[i] = ask(ctx, dep.Client, "") })
		if dep.Database {
			wg.Go(func() { databases[i] = ask(ctx, dep.Client, grpcx.DatabaseHealthService) })
		}
	}
	wg.Wait()

	report := Report{OK: true, Checks: make(map[string]Result, len(c.deps)+1)}
	for i, dep := range c.deps {
		report.Checks[dep.Name] = services[i]
		report.OK = report.OK && services[i].OK
	}
	if database, ok := c.database(services, databases); ok {
		report.Checks[DatabaseName] = database
		report.OK = report.OK && database.OK
	}
	return report
}

// database reduces what the services say of the database to one result, absent when none of them has
// one. Only a service that serves is a witness: one that is down has its own entry and says nothing
// of the database. One witness that cannot reach it is a failure, and so is having no witness.
func (c *Checker) database(services, databases []Result) (Result, bool) {
	unknown := Result{Err: healthpb.HealthCheckResponse_UNKNOWN.String()}
	res, used := unknown, false
	for i, dep := range c.deps {
		if !dep.Database {
			continue
		}
		used = true
		if !services[i].OK {
			continue
		}
		if !databases[i].OK {
			return databases[i], true
		}
		res = Result{OK: true, Latency: max(res.Latency, databases[i].Latency)}
	}
	return res, used
}

func ask(ctx context.Context, client healthpb.HealthClient, service string) Result {
	start := time.Now()
	resp, err := client.Check(ctx, &healthpb.HealthCheckRequest{Service: service})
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
