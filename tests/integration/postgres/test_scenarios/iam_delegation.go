//go:build postgres

package test_scenarios

import (
	"context"
	"crypto/rand"
	"maps"
	"slices"
	"strconv"
	"testing"
	"time"

	applicationv1 "github.com/siti-nabila/api-contracts/pb/application/v1"
	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	roleerrors "github.com/siti-nabila/api-contracts/pkg/dictionary/role"
	shared "github.com/siti-nabila/grpc-auth/tests/shared/fixtures"
	"github.com/siti-nabila/grpc-auth/tests/shared/testutils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

const (
	iamReadUser   = "iam.user.read"
	iamCreateUser = "iam.user.create"
	iamUpdateUser = "iam.user.update"
)

func IAMDelegation() []testutils.Scenario {
	return []testutils.Scenario{
		{Name: "custom IAM lifecycle delegates only held registered mappings", Run: postgresIAMRoleDelegation},
		{Name: "IAM assignment and user RPCs honor grants not role identity", Run: postgresIAMUserDelegation},
		{Name: "seeded auditor reads users roles and catalogs without mutation authority", Run: postgresIAMAuditor},
		{Name: "platform admin role code without current mapped grants does not authorize", Run: postgresIAMRoleOnly},
	}
}

func IAMAuditHistory() []testutils.Scenario {
	return []testutils.Scenario{{Name: "seeded auditor can read unfiltered audit history", Run: postgresIAMAuditorHistory}}
}

func newIAMHarness(t *testing.T) *roleHarness {
	t.Helper()
	ctx, f := iamFixture(t)
	m := &managementHarness{ctx: ctx, f: f}
	m.clock.Store(shared.ServiceTime.UnixNano())
	methods := slices.Concat(managementMethods(), roleMethods(), assignmentMethods(), applicationMethods(), []string{auditReadMethod})
	// Separate test processes must not reuse session UUID advisory lock keys.
	m.conn, _ = shared.FoundationServer(t, f.DB, m.now, rand.Reader, methods...)
	m.users = userv1.NewUserServiceClient(m.conn)
	m.admin = m.login(t, "iam-admin@example.test", "secret12")
	return &roleHarness{m, rolev1.NewRoleServiceClient(m.conn), permissionv1.NewPermissionServiceClient(m.conn), applicationv1.NewApplicationServiceClient(m.conn)}
}

func iamLogin(t *testing.T, h *roleHarness, name string) (*userv1.UserTokenResponse, uint64) {
	t.Helper()
	login := h.login(t, name+"@example.test", "secret12")
	me, err := h.users.Me(iamActor(h, login, ""), &emptypb.Empty{})
	if err != nil || me.GetId() == 0 {
		t.Fatal("synthetic IAM identity unavailable", err)
	}
	return login, me.Id
}

func iamActor(h *roleHarness, login *userv1.UserTokenResponse, key string) context.Context {
	h.clock.Add(int64(12 * time.Second))
	ctx := shared.RPCContext(h.ctx, login.GetToken())
	if key != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "idempotency-key", key)
	}
	return ctx
}

func iamCreateRole(code string, permissions ...string) *rolev1.CreateRoleRequest {
	return &rolev1.CreateRoleRequest{ApplicationCode: "iam", Code: code, Name: "Custom IAM role", PermissionCodes: permissions}
}

func iamMustCreateRole(t *testing.T, h *roleHarness, actor context.Context, input *rolev1.CreateRoleRequest) *rolev1.RoleSummary {
	t.Helper()
	res, err := h.roles.CreateRole(actor, input)
	r := res.GetRole()
	if err != nil || r.GetId() == 0 || r.GetRoleCode() <= 2 || r.GetCode() != input.Code || r.GetApplicationCode() != "iam" || r.GetVersion() != 1 || r.GetIsSystem() || r.GetStatus() != "ACTIVE" || r.GetAffectedUserCount() != 0 {
		t.Fatalf("custom IAM role %s was not created: %v", input.Code, err)
	}
	return r
}

func iamAssertNoEffect(t *testing.T, h *roleHarness, code codes.Code, reason string, call func() error) {
	t.Helper()
	before := roleBusinessState(t, h)
	err := call()
	if reason != "" {
		assertManagementCatalog(t, err, code, reason)
	} else if status.Code(err) != code {
		t.Fatalf("RPC status = %v, want %v", status.Code(err), code)
	}
	if after := roleBusinessState(t, h); after != before {
		t.Fatal("denied command changed business state, audit, outbox or keyed results")
	}
}

func postgresIAMRoleDelegation(t *testing.T) {
	h := newIAMHarness(t)
	delegate, delegateID := iamLogin(t, h, "iam-multi")
	actor := func(key string) context.Context { return iamActor(h, delegate, key) }
	bootstrap := iamMustCreateRole(t, h, h.actor("bootstrap"), iamCreateRole("iam.test_lifecycle", "iam.role.create", "iam.role.update"))
	if res, err := h.users.GrantUserRoles(h.actor("bootstrap-grant"), assignmentGrant(delegateID, 1, bootstrap.Id)); err != nil || !res.GetChanged() {
		t.Fatal("bootstrap lifecycle delegate", err)
	}
	for _, tc := range []struct {
		name, permission, reason string
		code                     codes.Code
	}{
		{"missing companion key", iamReadUser, common.ErrForbidden.Key(), codes.PermissionDenied},
		{"unknown registry code", "iam.test_unknown", roleerrors.ErrInvalidPermissionSet.Key(), codes.InvalidArgument},
		{"cross application code", "clm.contract.read", roleerrors.ErrInvalidPermissionSet.Key(), codes.InvalidArgument},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Catalog validation is also exercised by an actor holding both command permissions.
			ctx := h.actor("invalid-" + tc.permission)
			if tc.code == codes.PermissionDenied {
				ctx = actor("missing-companion")
			}
			iamAssertNoEffect(t, h, tc.code, tc.reason, func() error {
				_, err := h.roles.CreateRole(ctx, iamCreateRole("iam.test_invalid", tc.permission))
				return err
			})
		})
	}
	iamMustCreateRole(t, h, actor("empty"), iamCreateRole("iam.test_empty"))
	replace := func(id, version uint64, permissions ...string) *rolev1.ReplaceRolePermissionsRequest {
		req := roleReplace(version, permissions...)
		req.RoleId = id
		return req
	}
	if res, err := h.roles.ReplaceRolePermissions(h.actor("bootstrap-mapping"), replace(bootstrap.Id, 1, "iam.role.create", "iam.role.update", "iam.role.permission.update")); err != nil || !res.GetChanged() {
		t.Fatal("bootstrap companion permission", err)
	}
	iamAssertNoEffect(t, h, codes.PermissionDenied, common.ErrForbidden.Key(), func() error {
		_, err := h.roles.CreateRole(actor("unheld"), iamCreateRole("iam.test_invalid", iamUpdateUser))
		return err
	})
	r := iamMustCreateRole(t, h, actor("custom"), iamCreateRole("iam.test_lifecycle_target", iamReadUser, iamReadUser))
	if res, err := h.roles.GetRole(h.actor(""), &rolev1.GetRoleRequest{RoleId: r.Id}); err != nil || len(res.GetPermissions()) != 1 || res.GetPermissions()[0].GetCode() != iamReadUser {
		t.Fatal("registry mapping not persisted exactly once", err)
	}
	if res, err := h.roles.UpdateRole(actor("rename"), roleUpdate(r.Id, 1, "Renamed IAM role")); err != nil || !res.GetChanged() || res.GetRole().GetVersion() != 2 || res.GetRole().GetName() != "Renamed IAM role" {
		t.Fatal("custom IAM metadata update", err)
	}
	if res, err := h.roles.ReplaceRolePermissions(h.actor("add-unheld"), replace(r.Id, 2, iamReadUser, iamUpdateUser)); err != nil || !res.GetChanged() || res.GetRole().GetVersion() != 3 {
		t.Fatal("add catalog permission held by administrator", err)
	}
	changeStatus := func(v uint64, state string) *rolev1.ChangeRoleStatusRequest {
		req := roleStatus(v, state)
		req.RoleId = r.Id
		return req
	}
	if res, err := h.roles.ChangeRoleStatus(actor("disable"), changeStatus(3, "DISABLED")); err != nil || !res.GetChanged() || res.GetVersion() != 4 {
		t.Fatal("disable does not delegate unheld mapping", err)
	}
	iamAssertNoEffect(t, h, codes.PermissionDenied, common.ErrForbidden.Key(), func() error {
		_, err := h.roles.ChangeRoleStatus(actor("enable-denied"), changeStatus(4, "ACTIVE"))
		return err
	})
	if res, err := h.roles.ReplaceRolePermissions(actor("remove-unheld"), replace(r.Id, 4, iamReadUser)); err != nil || !res.GetChanged() || res.GetRole().GetVersion() != 5 {
		t.Fatal("removal-only should not require removed permission", err)
	}
	iamAssertNoEffect(t, h, codes.PermissionDenied, common.ErrForbidden.Key(), func() error {
		_, err := h.roles.ReplaceRolePermissions(actor("restore-denied"), replace(r.Id, 5, iamReadUser, iamUpdateUser))
		return err
	})
	if res, err := h.roles.ChangeRoleStatus(actor("enable"), changeStatus(5, "ACTIVE")); err != nil || !res.GetChanged() || res.GetVersion() != 6 {
		t.Fatal("enable delegates only held mapping", err)
	}
	iamAssertCommand(t, h, delegateID, r.Id, 1, "ROLE_CREATED", "iam.role.created.v1", rolev1.RoleService_CreateRole_FullMethodName, "custom")
	iamAssertCommand(t, h, delegateID, r.Id, 5, "ROLE_PERMISSIONS_CHANGED", "iam.role.permissions_changed.v1", rolev1.RoleService_ReplaceRolePermissions_FullMethodName, "remove-unheld")
	iamAssertCommand(t, h, delegateID, r.Id, 6, "ROLE_UPDATED", "iam.role.updated.v1", rolev1.RoleService_ChangeRoleStatus_FullMethodName, "enable")
	for _, code := range []string{"iam.member", "iam.legacy_9001", "iam.platform_admin"} {
		var id uint64
		var name string
		if err := h.f.DB.QueryRowContext(h.ctx, `SELECT id, role_name FROM role WHERE code=$1`, code).Scan(&id, &name); err != nil {
			t.Fatal("protected fixture role missing")
		}
		iamAssertNoEffect(t, h, codes.FailedPrecondition, roleerrors.ErrSystemRoleProtected.Key(), func() error {
			_, err := h.roles.UpdateRole(h.actor(""), roleUpdate(id, 1, name))
			return err
		})
	}
}

func iamAssertCommand(t *testing.T, h *roleHarness, actorID, targetID, version uint64, action, event, method, key string) {
	t.Helper()
	var audits, events, results int
	// Check attribution, target and committed revision, not just total effects.
	err := h.f.DB.QueryRowContext(h.ctx, `SELECT
	 (SELECT count(*) FROM audit_logs WHERE actor_user_id=$1 AND target_id=$2 AND safe_after->>'version'=$3::bigint::text AND action=$4),
	 (SELECT count(*) FROM outbox_events WHERE aggregate_id=$2 AND aggregate_version=$3 AND event_type=$5 AND published_at IS NULL),
	 (SELECT count(*) FROM idempotency_records WHERE actor_id=$1 AND method=$6 AND key=$7)`, actorID, strconv.FormatUint(targetID, 10), version, action, event, method, key).Scan(&audits, &events, &results)
	if err != nil || audits != 1 || events != 1 || results != 1 {
		t.Fatalf("%s audit/outbox/keyed result = %d/%d/%d, want 1/1/1: %v", action, audits, events, results, err)
	}
}

func postgresIAMUserDelegation(t *testing.T) {
	h := newIAMHarness(t)
	member, memberID := iamLogin(t, h, "iam-member")
	granter, granterID := iamLogin(t, h, "iam-multi")
	operator, operatorID := iamLogin(t, h, "iam-operator")
	custom := iamMustCreateRole(t, h, h.actor("custom"), iamCreateRole("iam.test_equivalent", iamReadUser, iamCreateUser))
	unheld := iamMustCreateRole(t, h, h.actor("unheld"), iamCreateRole("iam.test_unheld", iamUpdateUser))
	var platformID uint64
	if err := h.f.DB.QueryRowContext(h.ctx, `SELECT id FROM role WHERE code='iam.platform_admin'`).Scan(&platformID); err != nil {
		t.Fatal("protected platform role unavailable")
	}
	for _, tc := range []struct {
		name  string
		actor *userv1.UserTokenResponse
		req   *userv1.GrantUserRolesRequest
	}{
		{"missing-command", operator, assignmentGrant(memberID, 1, custom.Id)},
		{"atomic-batch", granter, assignmentGrant(memberID, 1, custom.Id, unheld.Id)},
		{"protected-self", granter, assignmentGrant(granterID, 1, platformID)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			iamAssertNoEffect(t, h, codes.PermissionDenied, common.ErrForbidden.Key(), func() error {
				_, err := h.users.GrantUserRoles(iamActor(h, tc.actor, tc.name), tc.req)
				return err
			})
		})
	}
	iamAssertNoEffect(t, h, codes.PermissionDenied, common.ErrForbidden.Key(), func() error {
		_, err := h.users.GetUser(iamActor(h, member, ""), &userv1.GetUserRequest{Id: operatorID})
		return err
	})
	res, err := h.users.GrantUserRoles(iamActor(h, granter, "grant-subset"), assignmentGrant(memberID, 1, custom.Id))
	if err != nil || res.GetVersion() != 2 || !slices.Equal(res.GetChangedRoleIds(), []uint64{custom.Id}) {
		t.Fatal("grant held IAM subset without IAM application access", err)
	}
	iamAssertCommand(t, h, granterID, memberID, 2, "USER_ROLES_GRANTED", "iam.user.roles_granted.v1", userv1.UserService_GrantUserRoles_FullMethodName, "grant-subset")
	memberCtx, operatorCtx := iamActor(h, member, ""), iamActor(h, operator, "")
	memberMe, err := h.users.Me(memberCtx, &emptypb.Empty{})
	if err != nil || memberMe.GetId() != memberID || len(memberMe.GetApplicationAccess()) != 0 || !slices.Contains(memberMe.GetRoleCodes(), custom.RoleCode) {
		t.Fatal("original bearer did not see committed custom role", err)
	}
	operatorMe, err := h.users.Me(operatorCtx, &emptypb.Empty{})
	if err != nil || slices.Equal(memberMe.GetRoleCodes(), operatorMe.GetRoleCodes()) || slices.Contains(memberMe.GetRoleCodes(), int32(2)) || slices.Contains(operatorMe.GetRoleCodes(), int32(2)) || !maps.Equal(memberMe.GetPermissions(), map[string]bool{iamReadUser: true, iamCreateUser: true}) || !maps.Equal(memberMe.GetPermissions(), operatorMe.GetPermissions()) {
		t.Fatal("same exact grants must not require same role identity", err)
	}
	for _, read := range []struct {
		method string
		call   func(context.Context) (proto.Message, error)
	}{
		{"ListUsers", func(ctx context.Context) (proto.Message, error) {
			return h.users.ListUsers(ctx, &userv1.ListUsersRequest{})
		}},
		{"GetUser", func(ctx context.Context) (proto.Message, error) {
			return h.users.GetUser(ctx, &userv1.GetUserRequest{Id: operatorID})
		}},
	} {
		a, ea := read.call(memberCtx)
		b, eb := read.call(operatorCtx)
		if ea != nil || eb != nil || !proto.Equal(a, b) {
			t.Fatalf("%s differs for equivalent permissions: %v / %v", read.method, ea, eb)
		}
	}
	for _, actor := range []struct {
		login *userv1.UserTokenResponse
		id    uint64
		name  string
	}{{member, memberID, "delegated"}, {operator, operatorID, "operator"}} {
		input := &userv1.CreateUserRequest{Name: "New synthetic user", Email: actor.name + "-created@example.test", Password: "initial-password", Status: managementStatus("ACTIVE")}
		// Add a future/unknown protobuf field with a role ID; it is not assignment input.
		input.ProtoReflect().SetUnknown(protowire.AppendVarint(protowire.AppendTag(nil, 100, protowire.VarintType), platformID))
		created, err := h.users.CreateUser(iamActor(h, actor.login, "create-user"), input)
		u := created.GetUser()
		if err != nil || u.GetId() == 0 || u.GetVersion() != 1 || !u.GetMustChangePassword() || len(u.GetRoles()) != 1 || u.GetRoles()[0].GetCode() != "iam.member" || len(u.GetApplicationAccess()) != 0 {
			t.Fatal("CreateUser must assign only protected Member", err)
		}
		assertManagementSafe(t, u)
		iamAssertCommand(t, h, actor.id, u.Id, 1, "USER_CREATED", "iam.user.created.v1", userv1.UserService_CreateUser_FullMethodName, "create-user")
		var isolated bool
		if err := h.f.DB.QueryRowContext(h.ctx, `SELECT
		 (SELECT count(*) FROM user_role WHERE user_id=$1)=1 AND
		 EXISTS (SELECT 1 FROM user_role ur JOIN role r ON r.id=ur.role_id WHERE ur.user_id=$1 AND ur.status='ACTIVE' AND r.code='iam.member') AND
		 NOT EXISTS (SELECT 1 FROM user_application_access WHERE user_id=$1) AND
		 NOT EXISTS (SELECT 1 FROM sessions WHERE user_id=$1)`, u.Id).Scan(&isolated); err != nil || !isolated {
			t.Fatal("CreateUser persisted extra privilege or a session", err)
		}
	}
	update := &userv1.UpdateUserRequest{UserId: memberID, ExpectedUserVersion: managementVersion(2), Name: proto.String("Changed"), FieldMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}}
	iamAssertNoEffect(t, h, codes.PermissionDenied, common.ErrForbidden.Key(), func() error {
		_, err := h.users.UpdateUser(memberCtx, update)
		return err
	})
	for _, path := range []string{"roles", "permissions", "application_access", "status"} {
		t.Run("forbidden mask "+path, func(t *testing.T) {
			update.FieldMask.Paths = []string{"name", path}
			iamAssertNoEffect(t, h, codes.InvalidArgument, "", func() error {
				_, err := h.users.UpdateUser(h.actor("mask-"+path), update)
				return err
			})
		})
	}
	for _, app := range []struct {
		name string
		call func(context.Context) error
	}{
		{"grant", func(ctx context.Context) error {
			_, err := h.applications.GrantApplicationAccess(ctx, &applicationv1.GrantApplicationAccessRequest{UserId: memberID, ApplicationCode: "clm", RoleIds: []uint64{custom.Id}, ExpectedUserVersion: managementVersion(2), Reason: "Controlled access review"})
			return err
		}},
		{"revoke", func(ctx context.Context) error {
			_, err := h.applications.RevokeApplicationAccess(ctx, &applicationv1.RevokeApplicationAccessRequest{UserId: memberID, ApplicationCode: "clm", ExpectedUserVersion: managementVersion(2), Reason: "Controlled access review"})
			return err
		}},
	} {
		t.Run("unheld app "+app.name, func(t *testing.T) {
			iamAssertNoEffect(t, h, codes.PermissionDenied, common.ErrForbidden.Key(), func() error {
				return app.call(iamActor(h, member, "app-"+app.name))
			})
		})
	}
}

func postgresIAMAuditor(t *testing.T) {
	h := newIAMHarness(t)
	auditor, auditorID := iamLogin(t, h, "iam-auditor")
	ctx := iamActor(h, auditor, "")
	me, err := h.users.Me(ctx, &emptypb.Empty{})
	if err != nil || slices.Contains(me.GetRoleCodes(), int32(2)) || !maps.Equal(me.GetPermissions(), map[string]bool{iamReadUser: true, "iam.role.read": true, "iam.permission.read": true, "iam.audit.read": true}) {
		t.Fatal("seeded Auditor exact permissions", err)
	}
	if res, err := h.users.ListUsers(ctx, &userv1.ListUsersRequest{}); err != nil || len(res.GetItems()) == 0 {
		t.Fatal("Auditor ListUsers", err)
	}
	if res, err := h.users.GetUser(ctx, &userv1.GetUserRequest{Id: auditorID}); err != nil || res.GetUser().GetId() != auditorID {
		t.Fatal("Auditor GetUser", err)
	}
	if res, err := h.roles.ListRoles(ctx, &rolev1.ListRolesRequest{}); err != nil || len(res.GetItems()) == 0 {
		t.Fatal("Auditor ListRoles", err)
	}
	if res, err := h.permissions.ListPermissions(ctx, &permissionv1.ListPermissionsRequest{}); err != nil || len(res.GetItems()) == 0 {
		t.Fatal("Auditor ListPermissions", err)
	}
	if res, err := h.applications.ListApplications(ctx, &applicationv1.ListApplicationsRequest{}); err != nil || len(res.GetItems()) == 0 {
		t.Fatal("Auditor ListApplications", err)
	}
	iamAssertNoEffect(t, h, codes.PermissionDenied, common.ErrForbidden.Key(), func() error {
		_, err := h.users.CreateUser(iamActor(h, auditor, "deny-create"), &userv1.CreateUserRequest{Name: "Denied", Email: "denied@example.test", Password: "initial-password", Status: managementStatus("ACTIVE")})
		return err
	})
	// A runtime event confirms audit entitlement without claiming seeded history works.
	r := iamMustCreateRole(t, h, h.actor("audit-runtime"), iamCreateRole("iam.test_audit_runtime"))
	client := auditv1.NewAuditServiceClient(h.conn)
	filtered, err := client.ListAuditLogs(ctx, &auditv1.ListAuditLogsRequest{Filter: &auditv1.AuditLogFilter{Action: "ROLE_CREATED", TargetType: "role", TargetId: strconv.FormatUint(r.Id, 10)}})
	if err != nil || len(filtered.GetItems()) != 1 {
		t.Fatal("Auditor filtered runtime-event read", err)
	}
}

func postgresIAMRoleOnly(t *testing.T) {
	h := newIAMHarness(t)
	me, err := h.users.Me(h.actor(""), &emptypb.Empty{})
	if err != nil || len(me.GetPermissions()) != 16 || !slices.Contains(me.GetRoleCodes(), int32(2)) {
		t.Fatal("seeded platform administrator grants and metadata", err)
	}
	// Remove only synthetic fixture mappings, keeping the same role and bearer.
	if _, err := h.f.DB.ExecContext(h.ctx, `UPDATE role_permissions SET deleted_at=CURRENT_TIMESTAMP
	 WHERE role_id=(SELECT id FROM role WHERE code='iam.platform_admin')`); err != nil {
		t.Fatal("remove synthetic administrator mappings", err)
	}
	current, err := h.users.Me(h.actor(""), &emptypb.Empty{})
	if err != nil || current.GetId() != me.GetId() || !slices.Equal(current.GetRoleCodes(), me.GetRoleCodes()) || len(current.GetPermissions()) != 0 {
		t.Fatal("role-only session should retain metadata but no grants", err)
	}
	iamAssertNoEffect(t, h, codes.PermissionDenied, common.ErrForbidden.Key(), func() error {
		_, err := h.users.ListUsers(h.actor(""), &userv1.ListUsersRequest{})
		return err
	})
	iamAssertNoEffect(t, h, codes.PermissionDenied, common.ErrForbidden.Key(), func() error {
		_, err := h.roles.CreateRole(h.actor("role-only"), iamCreateRole("iam.test_role_only"))
		return err
	})
}
