//go:build postgres

package test_scenarios

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/lib/pq"
	"github.com/siti-nabila/grpc-auth/tests/integration/postgres/fixtures"
	shared "github.com/siti-nabila/grpc-auth/tests/shared/fixtures"
	"github.com/siti-nabila/grpc-auth/tests/shared/testutils"
)

func IAMBaseline() []testutils.Scenario {
	return []testutils.Scenario{{Name: "isolated IAM schema with authoritative catalog and synthetic actors", Run: func(t *testing.T) {
		ctx, f := iamFixture(t)
		if n := iamBaselineRecordCount(t, ctx, f); n == 0 {
			t.Fatal("official seed did not record audit and outbox changes")
		} else {
			seedIAMCatalog(t, ctx, f)
			if got := iamBaselineRecordCount(t, ctx, f); got != n {
				t.Fatal("unchanged reseed recorded new effects")
			}
		}
		var compatible bool
		if err := f.DB.QueryRowContext(ctx, `SELECT count(*) = 5 AND coalesce(bool_and(
		 a.action = o.event_type AND a.target_id = o.aggregate_id AND
		 a.safe_after = (o.payload->'data') - 'code'::text - 'is_system'::text AND
		 o.payload->'data'->>'code' IN ('iam.member','iam.platform_admin','iam.auditor') AND
		 (a.action = 'iam.role.permissions_changed.v1' OR o.payload->'data'->'is_system' = 'true'::jsonb)),false)
		 FROM audit_logs a JOIN outbox_events o ON a.target_id=o.aggregate_id AND a.action=o.event_type`).Scan(&compatible); err != nil || !compatible {
			t.Fatal("seed audit projection or original outbox data changed unexpectedly", err)
		}
		if _, err := f.DB.ExecContext(ctx, `UPDATE role SET role_name='Old fixture auditor' WHERE code='iam.auditor'`); err != nil {
			t.Fatal("prepare isolated IAM role drift", err)
		}
		seedIAMCatalog(t, ctx, f)
		var updates int
		if err := f.DB.QueryRowContext(ctx, `SELECT count(*), coalesce(bool_and(
		 a.safe_before->>'name'='Old fixture auditor' AND a.safe_after->>'name'='IAM Auditor' AND
		 NOT (a.safe_before ?| ARRAY['code','is_system']) AND
		 a.safe_after=(o.payload->'data') - 'code'::text - 'is_system'::text AND
		 o.payload->'data'->>'code'='iam.auditor' AND o.payload->'data'->'is_system'='true'::jsonb), false)
		 FROM audit_logs a JOIN outbox_events o ON a.target_id=o.aggregate_id AND a.action=o.event_type
		 WHERE a.action='iam.role.updated.v1' AND o.payload->'data'->>'code'='iam.auditor'`).Scan(&updates, &compatible); err != nil || updates != 1 || !compatible {
			t.Fatalf("seed update did not retain safe before/after and original outbox data (count=%d): %v", updates, err)
		}
	}}}
}

func seedIAMCatalog(t *testing.T, ctx context.Context, f *fixtures.Schema) {
	t.Helper()
	source, err := os.ReadFile("../../../docs/sql/user-management/02_seed_catalog.sql")
	if err != nil {
		t.Fatal("authoritative IAM seed unavailable")
	}
	// Re-review schema references and side effects before executing an edited seed.
	digest := sha256.Sum256(source)
	if hex.EncodeToString(digest[:]) != "1748ea1ad47499c48c6ee7f55a8384a3be3fd7748166e1c84d3912d256db146a" {
		t.Fatal("authoritative IAM seed changed; review fixture isolation before updating its digest")
	}
	seed := strings.TrimSpace(string(source))
	before, body, hasBegin := strings.Cut(seed, "\nBEGIN;\n")
	body, hasCommit := strings.CutSuffix(body, "\nCOMMIT;")
	if !hasBegin || !hasCommit || strings.Contains(before, ";") || !strings.HasPrefix(f.Name, "grpc_auth_test_") {
		t.Fatal("unexpected seed transaction or fixture namespace")
	}
	body = strings.ReplaceAll(body, "public.", pq.QuoteIdentifier(f.Name)+".")
	tx, err := f.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("IAM seed transaction unavailable")
	}
	defer tx.Rollback()
	var isolated bool
	if err = tx.QueryRowContext(ctx, `SELECT current_schema() = $1 AND current_schemas(true) = ARRAY[$1::name, 'pg_catalog'::name]`, f.Name).Scan(&isolated); err != nil || !isolated {
		t.Fatal("IAM seed transaction is not isolated")
	}
	if _, err = tx.ExecContext(ctx, body); err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			t.Fatalf("authoritative IAM seed failed in owned fixture (SQLSTATE %s, internal position %s): %s", pgErr.Code, pgErr.InternalPosition, pgErr.Message)
		}
		t.Fatal("authoritative IAM seed failed in the owned fixture")
	}
	if err = tx.Commit(); err != nil {
		t.Fatal("IAM seed commit failed")
	}
}

func iamFixture(t *testing.T) (context.Context, *fixtures.Schema) {
	t.Helper()
	ctx, _, f := dedicatedFixture(t)
	seedIAMCatalog(t, ctx, f)
	const syntheticRoles = `
CREATE INDEX permissions_application_idx ON permissions(application_id, id);
CREATE INDEX role_permissions_permission_idx ON role_permissions(permission_id, role_id);
ALTER SEQUENCE role_numeric_code_seq OWNED BY role.role_code;
INSERT INTO role(role_name, application_id, code, is_system)
SELECT r.name, a.id, r.code, r.is_system
FROM applications a CROSS JOIN (VALUES
 ('Legacy fixture', 'iam.legacy_9001', true),
 ('Read and create', 'iam.test_operator', false),
 ('Read and grant', 'iam.test_granter', false),
 ('Revoke role', 'iam.test_revoker', false)
) r(name, code, is_system) WHERE a.code='iam';
INSERT INTO role_permissions(role_id, permission_id)
SELECT r.id, p.id FROM (VALUES
 ('iam.test_operator','iam.user.read'), ('iam.test_operator','iam.user.create'),
 ('iam.test_granter','iam.user.read'), ('iam.test_granter','iam.user.role.grant'),
 ('iam.test_revoker','iam.user.role.revoke')
) m(role_code, permission_code) JOIN role r ON r.code=m.role_code
JOIN permissions p ON p.code=m.permission_code AND p.application_id=r.application_id;
`
	if _, err := f.DB.ExecContext(ctx, syntheticRoles); err != nil {
		t.Fatal("synthetic IAM role setup failed")
	}
	const syntheticUsers = `WITH accounts AS (
 INSERT INTO auth(email, password, status)
 SELECT login || '@example.test', $1, 'ACTIVE' FROM unnest(ARRAY['iam-admin','iam-auditor','iam-operator','iam-multi','iam-member']) login
 RETURNING id, email
), profiles AS (
 INSERT INTO profile(user_id, name, address, phone) SELECT id, split_part(email,'@',1), '', '' FROM accounts
)
INSERT INTO user_role(user_id,role_id)
SELECT a.id,r.id FROM accounts a JOIN role r ON r.code='iam.member'
 OR (split_part(a.email,'@',1), r.code) IN (
 ('iam-admin','iam.platform_admin'), ('iam-auditor','iam.auditor'), ('iam-operator','iam.test_operator'),
 ('iam-multi','iam.test_granter'), ('iam-multi','iam.test_revoker'), ('iam-multi','iam.test_operator')
 );`
	if _, err := f.DB.ExecContext(ctx, syntheticUsers, shared.LoginPasswordHash()); err != nil {
		t.Fatal("synthetic IAM account setup failed")
	}
	verifyIAMBaseline(t, ctx, f)
	return ctx, f
}

func verifyIAMBaseline(t *testing.T, ctx context.Context, f *fixtures.Schema) {
	t.Helper()
	const check = `SELECT
 (SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
  WHERE n.nspname=current_schema() AND c.relkind='r' AND c.relname IN
  ('auth','applications','role','permissions','role_permissions','user_role','profile','user_application_access','sessions','refresh_tokens','admin_guard','audit_logs','outbox_events','idempotency_records')) = 14,
 (SELECT count(*) FROM permissions p JOIN applications a ON a.id=p.application_id WHERE a.code='iam')=16,
 (SELECT count(*) FROM permissions p JOIN applications a ON a.id=p.application_id WHERE a.code='clm')=8,
 (SELECT count(*) FROM role r JOIN applications a ON a.id=r.application_id WHERE a.code='iam' AND a.is_system AND a.status='ACTIVE' AND r.status='ACTIVE' AND r.is_system AND (
   (r.code='iam.member' AND r.role_code=1) OR (r.code='iam.platform_admin' AND r.role_code=2) OR r.code IN ('iam.auditor','iam.legacy_9001')))=4,
 (SELECT count(DISTINCT role_code)=count(*) AND min(role_code)>0 FROM role),
 (SELECT count(*) FROM admin_guard WHERE id=1)=1,
 (SELECT count(*) FROM auth a JOIN user_role ur ON ur.user_id=a.id JOIN role r ON r.id=ur.role_id
   WHERE a.status='ACTIVE' AND a.deleted_at IS NULL AND a.auth_version=1 AND a.version=1 AND ur.status='ACTIVE' AND r.status='ACTIVE' AND r.code='iam.platform_admin')=1,
 (SELECT count(*) FROM auth a JOIN user_role ur ON ur.user_id=a.id JOIN role r ON r.id=ur.role_id
   WHERE r.code='iam.member' AND ur.status='ACTIVE')=(SELECT count(*) FROM auth),
 NOT EXISTS (SELECT 1 FROM user_application_access),
 (SELECT count(*) FROM user_role ur JOIN auth a ON a.id=ur.user_id WHERE a.email='iam-multi@example.test' AND ur.status='ACTIVE')=4,
 (SELECT count(*) FROM user_role ur JOIN auth a ON a.id=ur.user_id WHERE a.email='iam-member@example.test' AND ur.status='ACTIVE')=1`
	checks := []string{"required tables", "IAM catalog", "CLM catalog", "protected roles and IAM application", "numeric roles", "admin guard", "recovery admin", "default Member assignment", "no application access", "multi-role user", "unprivileged user"}
	valid := make([]bool, len(checks))
	dest := make([]any, len(checks))
	for i := range valid {
		dest[i] = &valid[i]
	}
	if err := f.DB.QueryRowContext(ctx, check).Scan(dest...); err != nil {
		t.Fatal("IAM baseline verification query failed")
	}
	for i, name := range checks {
		if !valid[i] {
			t.Errorf("IAM baseline invariant failed: %s", name)
		}
	}
	for role, permissions := range map[string]string{
		"iam.member": "", "iam.legacy_9001": "",
		"iam.auditor":        "iam.audit.read,iam.permission.read,iam.role.read,iam.user.read",
		"iam.platform_admin": "iam.audit.read,iam.permission.read,iam.role.create,iam.role.permission.update,iam.role.read,iam.role.update,iam.session.read,iam.session.revoke,iam.user.application.grant,iam.user.application.revoke,iam.user.create,iam.user.read,iam.user.role.grant,iam.user.role.revoke,iam.user.status.update,iam.user.update",
		"iam.test_operator":  "iam.user.create,iam.user.read",
		"iam.test_granter":   "iam.user.read,iam.user.role.grant", "iam.test_revoker": "iam.user.role.revoke",
	} {
		var got string
		if err := f.DB.QueryRowContext(ctx, `SELECT coalesce(string_agg(p.code, ',' ORDER BY p.code COLLATE "C"),'')
 FROM role r LEFT JOIN role_permissions rp ON r.id=rp.role_id AND rp.deleted_at IS NULL LEFT JOIN permissions p ON p.id=rp.permission_id
 WHERE r.code=$1 GROUP BY r.id`, role).Scan(&got); err != nil || got != permissions {
			t.Errorf("IAM baseline mapping mismatch: %s", role)
		}
	}
	if t.Failed() {
		t.FailNow()
	}
}

func iamBaselineRecordCount(t *testing.T, ctx context.Context, f *fixtures.Schema) int {
	t.Helper()
	var audit, outbox int
	if err := f.DB.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM audit_logs), (SELECT count(*) FROM outbox_events)`).Scan(&audit, &outbox); err != nil || audit != outbox {
		t.Fatal("official seed audit and outbox count mismatch")
	}
	return audit
}
