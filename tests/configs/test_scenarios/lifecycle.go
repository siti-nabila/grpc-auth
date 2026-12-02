package test_scenarios

import (
	"context"
	"strings"
	"testing"
	"time"

	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/grpc-auth/internal/configs"
	"github.com/siti-nabila/grpc-auth/internal/serviceauth"
	"github.com/siti-nabila/grpc-auth/pkg/database"
	"github.com/siti-nabila/grpc-auth/tests/shared/fixtures"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"
)

func limiterWorkerLifecycle(t *testing.T) {
	for _, failure := range []bool{false, true} {
		t.Run(map[bool]string{false: "shutdown", true: "listen failure"}[failure], func(t *testing.T) {
			cfg, _ := serverConfig(t)
			pipeline := serverPipeline(t, func(*grpc.Server) {})
			started, canceled, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
			pipeline.Cleanup = func(ctx context.Context) { close(started); <-ctx.Done(); close(canceled); <-release; close(finished) }
			server, err := configs.NewGRPCServer(cfg, pipeline)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			defer server.Stop()
			defer close(release)
			select {
			case <-started:
			case <-ctx.Done():
				t.Fatal("worker did not start")
			}
			stopped := make(chan error, 1)
			go func() {
				if failure {
					cfg.Host = "127.0.0.1"
					cfg.Port = -1
					stopped <- server.Start()
					return
				}
				server.GracefulStop()
				stopped <- nil
			}()
			select {
			case <-canceled:
			case <-ctx.Done():
				t.Fatal("worker was not canceled")
			}
			select {
			case <-stopped:
				t.Fatal("server returned before cleanup joined")
			default:
			}
			release <- struct{}{}
			select {
			case err := <-stopped:
				if failure && err == nil || !failure && err != nil {
					t.Fatal("shutdown result", err)
				}
			case <-ctx.Done():
				t.Fatal("worker did not join")
			}
			select {
			case <-finished:
			default:
				t.Fatal("worker still running")
			}
			server.GracefulStop()
			server.Stop()
		})
	}
}

func rejectIncompletePipeline(t *testing.T) {
	for _, field := range []string{"register", "attempt", "session", "rate", "cleanup", "clock"} {
		t.Run(field, func(t *testing.T) {
			cfg, _ := serverConfig(t)
			p := serverPipeline(t, func(*grpc.Server) { t.Fatal("incomplete pipeline registered") })
			switch field {
			case "register":
				p.Register = nil
			case "attempt":
				p.Attempt = nil
			case "session":
				p.Session = nil
			case "rate":
				p.Rate = nil
			case "cleanup":
				p.Cleanup = nil
			case "clock":
				p.Now = nil
			}
			if s, err := configs.NewGRPCServer(cfg, p); s != nil || err == nil {
				t.Fatal("incomplete pipeline accepted")
			}
		})
	}
}

type drainingUserServer struct {
	userv1.UnimplementedUserServiceServer
	entered, canceled chan struct{}
}

func (s drainingUserServer) TesRPC(ctx context.Context, _ *emptypb.Empty) (*userv1.TestRPC, error) {
	close(s.entered)
	<-ctx.Done()
	close(s.canceled)
	return nil, ctx.Err()
}

func rpcDrain(t *testing.T) {
	for _, force := range []bool{false, true} {
		t.Run(map[bool]string{false: "drain deadline", true: "concurrent stop"}[force], func(t *testing.T) {
			cfg, cert := serverConfig(t)
			h := drainingUserServer{entered: make(chan struct{}), canceled: make(chan struct{})}
			s, err := configs.NewGRPCServer(cfg, serverPipeline(t, func(server *grpc.Server) {
				userv1.RegisterUserServiceServer(server, h)
			}))
			if err != nil {
				t.Fatal(err)
			}
			listener := bufconn.Listen(1 << 20)
			defer listener.Close()
			go func() { _ = s.Server.Serve(listener) }()
			defer s.Stop()
			conn := memoryClient(t, listener, credentials.NewTLS(clientTLS(cert, "auth.test")))
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			ctx = metadata.AppendToOutgoingContext(ctx, serviceauth.MetadataKey, fixtures.ServiceToken(1))
			go func() {
				_ = conn.Invoke(ctx, userv1.UserService_TesRPC_FullMethodName, &emptypb.Empty{}, &userv1.TestRPC{})
			}()
			select {
			case <-h.entered:
			case <-ctx.Done():
				t.Fatal("RPC did not reach handler")
			}
			drained := make(chan struct{})
			go func() { s.GracefulStop(); close(drained) }()
			bound := 8 * time.Second
			if force {
				bound = 3 * time.Second
				go s.Stop()
			}
			deadline := time.NewTimer(bound)
			defer deadline.Stop()
			select {
			case <-drained:
			case <-deadline.C:
				t.Fatal("RPC drain did not finish within its bound")
			}
			select {
			case <-h.canceled:
			default:
				t.Fatal("request cleanup did not finish before shutdown")
			}
		})
	}
}

func postgresTransportConfig(t *testing.T) {
	for _, tc := range []struct {
		host, mode string
		valid      bool
	}{
		{"localhost", "", true}, {"127.0.0.42", "disable", true}, {"[::1]", "", true},
		{"/tmp/fixture socket", "", true}, {"db.example.test", "verify-full", true},
		{"db.example.test", "", false}, {"db.example.test", "disable", false},
		{"db.example.test", "require", false}, {"localhost", "verify-ca", false},
		{"localhost,db.example.test", "disable", false}, {"", "", false},
	} {
		cfg := database.DBConfig{Host: tc.host, SSLMode: tc.mode, User: "fixture user", Name: "fixture db/@",
			Port: "5432", Password: `fixture ' @? \`}
		err := cfg.ValidatePostgres()
		if (err == nil) != tc.valid || err != nil && strings.Contains(err.Error(), cfg.Password) {
			t.Fatalf("host %q, mode %q: unexpected validation: %v", tc.host, tc.mode, err)
		}
	}
	t.Setenv("PGHOSTADDR", "203.0.113.1")
	cfg := database.DBConfig{Host: "localhost", User: "fixture", Name: "fixture", Port: "5432"}
	if err := cfg.ValidatePostgres(); err == nil {
		t.Fatal("ambient host override changed a local connection target")
	}
}
