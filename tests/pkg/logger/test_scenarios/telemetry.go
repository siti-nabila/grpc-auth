package test_scenarios

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/sirupsen/logrus"
	"github.com/siti-nabila/grpc-auth/internal/telemetry"
	"github.com/siti-nabila/grpc-auth/pkg/logger"
	"github.com/siti-nabila/grpc-auth/tests/pkg/logger/mocks"
	"github.com/siti-nabila/grpc-auth/tests/shared/fixtures"
	"github.com/siti-nabila/grpc-auth/tests/shared/testutils"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func All() []testutils.Scenario {
	return []testutils.Scenario{
		{Name: "independent logger formats and legacy defaults", Run: configuredFormats},
		{Name: "file logs rotate once and compress retained backups", Run: fileRotation},
		{Name: "safe stable worst-case summary uses existing hooks and fixed payload", Run: summary},
		{Name: "formatter and writer failures return safely without recursive logging", Run: logFailures},
	}
}

func summary(t *testing.T) {
	l := logrus.New()
	w := new(mocks.Writer)
	l.AddHook(logger.NewWriterHook(w, &logrus.JSONFormatter{}))
	emit := logger.NewTelemetryWriter(l, func() time.Time { return fixtures.ServiceTime })
	v := fixtures.MaxTelemetrySnapshot()
	payload, e := json.Marshal(v)
	if e != nil || len(payload) > telemetry.MaxPayloadBytes {
		t.Fatal("unbounded numeric schema", len(payload))
	}
	if err := emit(v); err != nil {
		t.Fatal(err)
	}
	first := append([]byte(nil), w.Buffer.Bytes()...)
	if err := emit(v); err != nil || w.Calls != 2 {
		t.Fatal("hook count", err)
	}
	if !bytes.Equal(w.Buffer.Bytes()[:len(first)], w.Buffer.Bytes()[len(first):]) {
		t.Fatal("unstable event")
	}
	if !strings.Contains(string(first), "runtime_metrics") || strings.Contains(string(first), "private") {
		t.Fatal("unsafe event")
	}
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := emit(v); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if w.Calls != 22 {
		t.Fatal("concurrent sink calls")
	}
}

func logFailures(t *testing.T) {
	cause := errors.New("private-log-credential-sentinel")
	for _, kind := range []string{"formatter", "writer", "panic"} {
		t.Run(kind, func(t *testing.T) {
			l := logrus.New()
			w := new(mocks.Writer)
			var f logrus.Formatter = &logrus.JSONFormatter{}
			if kind == "formatter" {
				f = mocks.Formatter{Error: cause}
			} else if kind == "panic" {
				w.Panic = true
			} else {
				w.Error = cause
			}
			l.AddHook(logger.NewFileHook(w, f))
			emit := logger.NewTelemetryWriter(l, func() time.Time { return fixtures.ServiceTime })
			err := emit(telemetry.Snapshot{})
			if err == nil || strings.Contains(err.Error(), cause.Error()) || w.Calls > 1 || w.Buffer.Len() != 0 {
				t.Fatal("unsafe failure", err)
			}
		})
	}
	if logger.NewTelemetryWriter(nil, nil)(telemetry.Snapshot{}) == nil {
		t.Fatal("missing sink false success")
	}
}

func configuredFormats(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Cleanup(func() {
		if err := logger.CloseLog(); err != nil {
			t.Error(err)
		}
	})
	if err := os.WriteFile("logs", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := logger.InitLogFormats("json", "text"); err == nil {
		t.Fatal("accepted a file in place of the log directory")
	}
	if err := os.Remove("logs"); err != nil {
		t.Fatal(err)
	}
	if err := logger.InitLogFormats("json", "text"); err != nil {
		t.Fatal(err)
	}
	logger.Logs.HTTP.Info("fixture http")
	logger.Logs.DB.Info("fixture db")
	http, httpErr := os.ReadFile("logs/http.log")
	db, dbErr := os.ReadFile("logs/db.log")
	if httpErr != nil || dbErr != nil || !json.Valid(http) || json.Valid(db) || !bytes.Contains(db, []byte("fixture db")) {
		t.Fatal("independent formats did not reach the file sinks")
	}
	files, err := filepath.Glob("logs/*")
	if err != nil || !slices.Equal(files, []string{"logs/db.log", "logs/http.log"}) {
		t.Fatalf("expected one active file per logger, got %v (%v)", files, err)
	}
	if err := logger.InitLogFormats("", "stdout"); err != nil {
		t.Fatal(err)
	}
	logger.Logs.DB.Info("legacy stdout")
	db, err = os.ReadFile("logs/db.log")
	if err != nil || !bytes.Contains(db, []byte("msg=\"legacy stdout\"")) {
		t.Fatal("stdout alias did not retain text")
	}
	if err := logger.InitLogFormats("bad-private-sentinel", "json"); err == nil || strings.Contains(err.Error(), "bad-private-sentinel") {
		t.Fatal("invalid format did not yield a redacted error")
	}
	if err := logger.InitLog(logger.TextMode, logger.JSONMode); err != nil {
		t.Fatal(err)
	}
	logger.Logs.DB.Info("legacy caller")
	db, err = os.ReadFile("logs/db.log")
	if _, last, _ := bytes.Cut(db, []byte("{")); err != nil || !json.Valid(append([]byte("{"), last...)) {
		t.Fatal("legacy InitLog did not select JSON for both loggers")
	}
}

func fileRotation(t *testing.T) {
	t.Run("count limit", func(t *testing.T) { assertFileRotation(t, 10) })
	t.Run("age limit below count limit", func(t *testing.T) { assertFileRotation(t, 1) })
}

func assertFileRotation(t *testing.T, recent int) {
	t.Chdir(t.TempDir())
	if err := logger.InitLogFormats("json", "text"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := logger.CloseLog(); err != nil {
			t.Error(err)
		}
	})
	const active = "logs/http.log"
	if err := os.WriteFile(active, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(active, 20<<20); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for i := 1; i <= recent; i++ {
		name := fmt.Sprintf("logs/http-%s.log", now.Add(-time.Duration(i)*time.Hour).Format("2006-01-02T15-04-05.000"))
		if err := os.WriteFile(name, []byte("old entry\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	expired := "logs/http-" + now.AddDate(0, 0, -31).Format("2006-01-02T15-04-05.000") + ".log"
	if err := os.WriteFile(expired, []byte("expired\n"), 0600); err != nil {
		t.Fatal(err)
	}
	logger.Logs.HTTP.Info("post rotation")
	data, err := os.ReadFile(active)
	if err != nil || !json.Valid(data) || !bytes.Contains(data, []byte("post rotation")) {
		t.Fatal("active file was not replaced at the size limit", err)
	}
	// Lumberjack compresses and prunes backups asynchronously after rotation.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		backups, err := filepath.Glob("logs/http-*.log*")
		if err != nil {
			t.Fatal(err)
		}
		if len(backups) == min(recent+1, 10) && !slices.ContainsFunc(backups, func(name string) bool { return !strings.HasSuffix(name, ".gz") }) {
			if _, err := os.Stat(expired + ".gz"); !os.IsNotExist(err) {
				t.Fatal("expired backup was retained", err)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("backup compression or retention did not finish")
}
