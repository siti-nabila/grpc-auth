//go:build postgres

package test_scenarios

import (
	"context"
	"database/sql"
	"testing"

	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	paginatorv1 "github.com/siti-nabila/api-contracts/pb/paginator/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func insertLegacyIAMHistory(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	const insertLegacy = `INSERT INTO audit_logs(actor_service,action,target_type,target_id,safe_before,safe_after,request_id)
	SELECT 'database-migration', v.action, 'role', r.id::text, v.before_snapshot::jsonb, v.after_snapshot::jsonb, 'migration:iam-catalog-v1'
	FROM role r CROSS JOIN (VALUES
	 ('iam.role.created.v1', NULL, '{"code":"iam.auditor","name":"Old auditor","description":null,"status":"ACTIVE","is_system":true}'),
	 ('iam.role.updated.v1', '{"code":"iam.auditor","name":"Old auditor","description":null,"status":"DISABLED","is_system":false}', '{"code":"iam.auditor","name":"Old auditor","description":null,"status":"ACTIVE","is_system":true}'),
	 ('iam.role.permissions_changed.v1', '{"permission_codes":[]}', '{"code":"iam.auditor","permission_codes":["iam.audit.read"]}')
	) v(action,before_snapshot,after_snapshot) WHERE r.code='iam.auditor'`
	if res, err := db.ExecContext(ctx, insertLegacy); err != nil {
		t.Fatal("insert synthetic historical IAM rows", err)
	} else if n, err := res.RowsAffected(); n != 3 || err != nil {
		t.Fatal("expected three synthetic historical rows")
	}
}

func postgresIAMAuditorHistory(t *testing.T) {
	h := newIAMHarness(t)
	auditor, _ := iamLogin(t, h, "iam-auditor")
	member, _ := iamLogin(t, h, "iam-member")
	iamMustCreateRole(t, h, h.actor("history-runtime"), iamCreateRole("iam.test_history_runtime"))
	insertLegacyIAMHistory(t, h.ctx, h.f.DB)
	stored := func() string {
		t.Helper()
		var checksum string
		if err := h.f.DB.QueryRowContext(h.ctx, `SELECT md5(jsonb_build_array(
		 (SELECT jsonb_agg(to_jsonb(a) ORDER BY a.id) FROM audit_logs a),
		 (SELECT jsonb_agg(to_jsonb(o) ORDER BY o.event_id) FROM outbox_events o)
		)::text)`).Scan(&checksum); err != nil {
			t.Fatal("read audit/outbox fixture checksum", err)
		}
		return checksum
	}
	before := stored()
	client := auditv1.NewAuditServiceClient(h.conn)
	req := &auditv1.ListAuditLogsRequest{Query: &paginatorv1.PageQuery{Limit: 3}}
	seen := map[uint64]bool{}
	var fresh, legacy, runtime int
	for {
		res, err := client.ListAuditLogs(iamActor(h, auditor, ""), req)
		if err != nil || len(res.GetItems()) == 0 || res.GetMeta().GetTotal() < 9 || len(res.GetItems()) > 3 {
			t.Fatal("unfiltered Auditor page on seeded IAM history", err)
		}
		for _, item := range res.Items {
			if seen[item.Id] {
				t.Fatal("duplicate event across cursor pages")
			}
			seen[item.Id] = true
			if item.GetRequestId() == "migration:iam-catalog-v1" {
				if item.GetActorService() != "database-migration" || item.GetTargetType() != "role" || item.SafeAfter == nil {
					t.Fatal("seed row metadata or safe snapshot lost")
				}
				switch {
				case item.GetSafeAfter().GetName() == "Old auditor", item.Action == "iam.role.permissions_changed.v1" && len(item.SafeAfter.PermissionCodes) == 1:
					legacy++
				default:
					fresh++
				}
			} else if item.GetAction() == "ROLE_CREATED" {
				runtime++
			}
		}
		if !res.GetMeta().GetHasNext() {
			if res.GetNextCursor() != "" || int64(len(seen)) != res.GetMeta().GetTotal() {
				t.Fatal("terminal cursor or total inconsistent")
			}
			break
		}
		if res.GetNextCursor() == "" || req.Query.LastId == res.GetNextCursor() {
			t.Fatal("history cursor did not advance")
		}
		req.Query.LastId = res.NextCursor
	}
	if fresh != 5 || legacy != 3 || runtime != 1 || before != stored() {
		t.Fatalf("unexpected fresh/legacy/runtime rows: %d/%d/%d, or persisted history/outbox changed", fresh, legacy, runtime)
	}
	if res, err := client.ListAuditLogs(iamActor(h, member, ""), &auditv1.ListAuditLogsRequest{}); res != nil || status.Code(err) != codes.PermissionDenied {
		t.Fatal("Member was not denied the audit page", err)
	}
	if _, err := h.f.DB.ExecContext(h.ctx, `INSERT INTO audit_logs(actor_service,action,target_type,target_id,safe_after,request_id)
	SELECT 'database-migration','iam.role.created.v1','role',id::text,
	'{"code":"iam.auditor","name":"Old auditor","description":null,"status":"ACTIVE","is_system":true,"access_token":"synthetic"}', 'migration:iam-catalog-v1' FROM role WHERE code='iam.auditor'`); err != nil {
		t.Fatal("insert invalid synthetic historical row", err)
	}
	if res, err := client.ListAuditLogs(iamActor(h, auditor, ""), &auditv1.ListAuditLogsRequest{}); res != nil || status.Code(err) != codes.Unavailable {
		t.Fatal("invalid legacy row did not fail the whole page safely", err)
	}
}
