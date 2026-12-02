//go:build postgres

package test_scenarios

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	shared "github.com/siti-nabila/grpc-auth/tests/shared/fixtures"
	"github.com/siti-nabila/grpc-auth/tests/shared/testutils"
)

func IAMREST() []testutils.Scenario {
	return []testutils.Scenario{{Name: "REST boundary uses the registered producer on a private IAM schema", Run: postgresIAMREST}}
}

func postgresIAMREST(t *testing.T) {
	restRepo := os.Getenv("GRPC_AUTH_TEST_REST_ORC_DIR")
	if restRepo == "" {
		t.Skip("set GRPC_AUTH_TEST_REST_ORC_DIR to opt in to the paired REST test")
	}
	fixtureCtx, f := iamFixture(t)
	insertLegacyIAMHistory(t, fixtureCtx, f.DB)
	methods := append(shared.LifecycleMethods(), managementMethods()...)
	methods = append(methods, roleMethods()...)
	methods = append(methods, assignmentMethods()...)
	methods = append(methods, applicationMethods()...)
	methods = append(methods, auditv1.AuditService_ListAuditLogs_FullMethodName)
	target, caFile, token := shared.LoopbackFoundationServer(t, f.DB, methods...)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "./test/integration/mvp0", "-run", "^TestMVP0IAM$", "-count=1", "-v")
	cmd.Dir = restRepo
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "GRPC_AUTH_POSTGRES_TEST_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "MVP0_IAM_GRPC_TARGET="+target, "MVP0_IAM_GRPC_CA_FILE="+caFile, "MVP0_IAM_GRPC_SERVICE_TOKEN="+token)
	out, err := cmd.CombinedOutput()
	safe := strings.ReplaceAll(string(out), token, "[redacted]")
	if err != nil || !strings.Contains(safe, "--- PASS: TestMVP0IAM ") {
		t.Fatalf("paired REST verification failed or was not run: %v\n%s", err, safe)
	}
	t.Log(safe)
}
