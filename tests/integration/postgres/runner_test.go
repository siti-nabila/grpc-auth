//go:build postgres

package postgres_test

import (
	"testing"

	"github.com/siti-nabila/grpc-auth/tests/integration/postgres/test_scenarios"
	"github.com/siti-nabila/grpc-auth/tests/shared/testutils"
)

func TestPostgresConfiguration(t *testing.T) {
	testutils.Run(t, test_scenarios.Configuration())
}

func TestPostgresRuntimeMetrics(t *testing.T) { testutils.Run(t, test_scenarios.RuntimeMetrics()) }

func TestPostgresRoleSchema(t *testing.T) { testutils.Run(t, test_scenarios.RoleSchema()) }

func TestPostgresIAMBaseline(t *testing.T) { testutils.Run(t, test_scenarios.IAMBaseline()) }

func TestPostgresIAMDelegation(t *testing.T) { testutils.Run(t, test_scenarios.IAMDelegation()) }

func TestPostgresIAMAuditHistory(t *testing.T) { testutils.Run(t, test_scenarios.IAMAuditHistory()) }

func TestPostgresIAMREST(t *testing.T) { testutils.Run(t, test_scenarios.IAMREST()) }

func TestPostgresIAMRevocation(t *testing.T) { testutils.Run(t, test_scenarios.IAMRevocation()) }

func TestPostgresAssignmentSchema(t *testing.T) { testutils.Run(t, test_scenarios.AssignmentSchema()) }

func TestPostgresAssignmentManagement(t *testing.T) {
	testutils.Run(t, test_scenarios.AssignmentManagement())
}

func TestPostgresAssignmentLists(t *testing.T) { testutils.Run(t, test_scenarios.AssignmentLists()) }

func TestPostgresAssignmentConcurrency(t *testing.T) {
	testutils.Run(t, test_scenarios.AssignmentConcurrency())
}

func TestPostgresRolePersistence(t *testing.T) { testutils.Run(t, test_scenarios.RolePersistence()) }

func TestPostgresCatalogSnapshots(t *testing.T) { testutils.Run(t, test_scenarios.CatalogSnapshots()) }

func TestPostgresEnvironment(t *testing.T) {
	testutils.Run(t, test_scenarios.Environment())
}

func TestPostgresFoundationHarness(t *testing.T) {
	testutils.Run(t, test_scenarios.FoundationHarness())
}

func TestPostgresTransactionOwnership(t *testing.T) {
	testutils.Run(t, test_scenarios.TransactionOwnership())
}

func TestPostgresPersistenceCommands(t *testing.T) {
	testutils.Run(t, test_scenarios.PersistenceCommands())
}

func TestPostgresLoginProducer(t *testing.T) {
	testutils.Run(t, test_scenarios.LoginProducer())
}
func TestPostgresSessionFoundation(t *testing.T) {
	testutils.Run(t, test_scenarios.SessionFoundation())
}
func TestPostgresSessionProfileConcurrency(t *testing.T) {
	testutils.Run(t, test_scenarios.SessionProfileConcurrency())
}
func TestPostgresSecurityAttempts(t *testing.T) {
	testutils.Run(t, test_scenarios.SecurityAttemptPersistence())
}

func TestPostgresRegisteredServer(t *testing.T) { testutils.Run(t, test_scenarios.RegisteredServer()) }

func TestPostgresRefreshLifecycle(t *testing.T) { testutils.Run(t, test_scenarios.RefreshLifecycle()) }

func TestPostgresSessionGeneration(t *testing.T) {
	testutils.Run(t, test_scenarios.SessionGeneration())
}

func TestPostgresLogoutLifecycle(t *testing.T) { testutils.Run(t, test_scenarios.LogoutLifecycle()) }

func TestPostgresSelfSessionLifecycle(t *testing.T) {
	testutils.Run(t, test_scenarios.SelfSessionLifecycle())
}

func TestPostgresPasswordLifecycle(t *testing.T) {
	testutils.Run(t, test_scenarios.PasswordLifecycle())
}

func TestPostgresSessionListLifecycle(t *testing.T) {
	testutils.Run(t, test_scenarios.SessionListLifecycle())
}

func TestPostgresAdminSessionLifecycle(t *testing.T) {
	testutils.Run(t, test_scenarios.AdminSessionLifecycle())
}

func TestPostgresUserListLifecycle(t *testing.T) {
	testutils.Run(t, test_scenarios.UserListLifecycle())
}

func TestPostgresRegisteredLifecycle(t *testing.T) {
	testutils.Run(t, test_scenarios.RegisteredLifecycle())
}

func TestPostgresUserManagement(t *testing.T) {
	testutils.Run(t, test_scenarios.UserManagement())
}

func TestPostgresUserManagementConcurrency(t *testing.T) {
	testutils.Run(t, test_scenarios.UserManagementConcurrency())
}

func TestPostgresRoleManagement(t *testing.T) { testutils.Run(t, test_scenarios.RoleManagement()) }

func TestPostgresRoleEvaluation(t *testing.T) { testutils.Run(t, test_scenarios.RoleEvaluation()) }

func TestPostgresRoleConcurrency(t *testing.T) { testutils.Run(t, test_scenarios.RoleConcurrency()) }

func TestPostgresApplicationManagement(t *testing.T) {
	testutils.Run(t, test_scenarios.ApplicationManagement())
}

func TestPostgresApplicationLists(t *testing.T) { testutils.Run(t, test_scenarios.ApplicationLists()) }

func TestPostgresApplicationConcurrency(t *testing.T) {
	testutils.Run(t, test_scenarios.ApplicationConcurrency())
}

func TestPostgresEffectivePermissions(t *testing.T) {
	testutils.Run(t, test_scenarios.EffectivePermissions())
}

func TestPostgresMeAccessSnapshot(t *testing.T) { testutils.Run(t, test_scenarios.MeAccess()) }

func TestPostgresAccessEvaluation(t *testing.T) { testutils.Run(t, test_scenarios.AccessEvaluation()) }

func TestPostgresAuditLogReads(t *testing.T) { testutils.Run(t, test_scenarios.AuditLogReads()) }

func TestPostgresCommitAcknowledgement(t *testing.T) {
	testutils.Run(t, test_scenarios.CommitAcknowledgement())
}
