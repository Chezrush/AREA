package config_test

import (
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/config"
)

type settings struct {
	Addr    string        `env:"ADDR"    envDefault:":50051"`
	Timeout time.Duration `env:"TIMEOUT" envDefault:"10s"`
	Token   string        `env:"TOKEN,required"`
}

func TestLoadReadsThePrefixedVariables(t *testing.T) {
	t.Setenv("DEMO_TOKEN", "abc")
	t.Setenv("DEMO_TIMEOUT", "3s")
	t.Setenv("ADDR", ":1") // without the prefix: ignored

	got, err := config.Load[settings]("DEMO_")
	if err != nil {
		t.Fatal(err)
	}
	if want := (settings{Addr: ":50051", Timeout: 3 * time.Second, Token: "abc"}); got != want {
		t.Fatalf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoadFailsFast(t *testing.T) {
	t.Run("missing variable", func(t *testing.T) {
		if _, err := config.Load[settings]("DEMO_"); err == nil {
			t.Fatal("Load() = nil error")
		}
	})
	t.Run("invalid value", func(t *testing.T) {
		t.Setenv("DEMO_TOKEN", "abc")
		t.Setenv("DEMO_TIMEOUT", "soon")
		if _, err := config.Load[settings]("DEMO_"); err == nil {
			t.Fatal("Load() = nil error")
		}
	})
}
