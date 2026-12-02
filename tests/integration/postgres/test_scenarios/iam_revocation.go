//go:build postgres

package test_scenarios

import (
	"slices"
	"testing"

	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/grpc-auth/tests/shared/testutils"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/emptypb"
)

func IAMRevocation() []testutils.Scenario {
	return []testutils.Scenario{{Name: "overlapping IAM grants persist until the last source is revoked on the same bearer", Run: postgresIAMRevocation}}
}

func postgresIAMRevocation(t *testing.T) {
	h := newIAMHarness(t)
	multi, userID := iamLogin(t, h, "iam-multi")
	var sources []uint64
	for _, code := range []string{"iam.test_operator", "iam.test_granter"} {
		var id uint64
		if err := h.f.DB.QueryRowContext(h.ctx, `SELECT id FROM role WHERE code=$1`, code).Scan(&id); err != nil {
			t.Fatal("synthetic IAM role lookup failed")
		}
		sources = append(sources, id)
	}
	assertCurrent := func(want ...uint64) {
		t.Helper()
		actor := iamActor(h, multi, "")
		me, err := h.users.Me(actor, &emptypb.Empty{})
		if err != nil || me.GetPermissions()[iamReadUser] != (len(want) != 0) || !me.GetPermissions()["iam.user.role.revoke"] {
			t.Fatal("Me did not resolve committed IAM union", err)
		}
		page, err := h.users.ListUsers(actor, &userv1.ListUsersRequest{})
		if len(want) == 0 {
			assertManagementCatalog(t, err, codes.PermissionDenied, common.ErrForbidden.Key())
		} else if err != nil || len(page.GetItems()) == 0 {
			t.Fatal("ListUsers lost an overlapping IAM grant", err)
		}
		var roles []uint64
		rows, err := h.f.DB.QueryContext(h.ctx, `SELECT r.id FROM user_role ur JOIN role r ON r.id=ur.role_id
JOIN role_permissions rp ON rp.role_id=r.id JOIN permissions p ON p.id=rp.permission_id
WHERE ur.user_id=$1 AND ur.status='ACTIVE' AND r.status='ACTIVE' AND rp.deleted_at IS NULL AND p.code=$2 ORDER BY r.id`, userID, iamReadUser)
		if err != nil {
			t.Fatal("IAM source lookup failed")
		}
		defer rows.Close()
		for rows.Next() {
			var id uint64
			if err := rows.Scan(&id); err != nil {
				t.Fatal("IAM source scan failed")
			}
			roles = append(roles, id)
		}
		if rows.Err() != nil || !slices.Equal(roles, want) {
			t.Fatal("unexpected active IAM sources")
		}
	}
	slices.Sort(sources)
	assertCurrent(sources...)
	for i, key := range []string{"revoke-first-source", "revoke-final-source"} {
		res, err := h.users.RevokeUserRoles(h.actor(key), assignmentRevoke(userID, uint64(i+1), sources[i]))
		if err != nil || res.GetVersion() != uint64(i+2) || !slices.Equal(res.GetChangedRoleIds(), sources[i:i+1]) {
			t.Fatal("revoke did not commit exactly one IAM assignment", err)
		}
		assertCurrent(sources[i+1:]...)
	}
	var active bool
	if err := h.f.DB.QueryRowContext(h.ctx, `SELECT s.status='ACTIVE' AND s.auth_version=a.auth_version AND a.auth_version=1
FROM sessions s JOIN auth a ON a.id=s.user_id WHERE s.id=$1`, multi.GetSessionId()).Scan(&active); err != nil || !active {
		t.Fatal("IAM revocation altered session or auth generation", err)
	}
}
