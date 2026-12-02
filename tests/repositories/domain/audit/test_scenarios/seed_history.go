package test_scenarios

import (
	"errors"
	"strings"
	"testing"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/grpc-auth/internal/repositories/domain"
	"github.com/siti-nabila/grpc-auth/tests/shared/fixtures"
)

func legacyIAMSeedRows(t *testing.T) {
	role := `{"code":"iam.auditor","name":"IAM Auditor","description":null,"status":"ACTIVE","is_system":true}`
	oldRole := strings.Replace(strings.Replace(role, `"ACTIVE"`, `"DISABLED"`, 1), `true`, `false`, 1)
	base := domain.AuditRecord{ID: 1, ActorService: new("database-migration"), RequestID: new("migration:iam-catalog-v1"), Action: "iam.role.created.v1", TargetType: "role", TargetID: "3", OccurredAt: fixtures.ServiceTime, SafeAfter: &role}
	item, err := base.SafeItem()
	if err != nil || item.Before != nil || item.After == nil || item.After.Name == nil || *item.After.Name != "IAM Auditor" || item.After.Description != nil || item.After.Status != "ACTIVE" {
		t.Fatal("created seed snapshot did not project", err)
	}
	updated := base
	updated.Action, updated.SafeBefore = "iam.role.updated.v1", &oldRole
	item, err = updated.SafeItem()
	if err != nil || item.Before == nil || item.Before.Status != "DISABLED" || item.After == nil || item.After.Status != "ACTIVE" {
		t.Fatal("updated seed snapshot pair did not project", err)
	}
	mapped := base
	mapped.Action = "iam.role.permissions_changed.v1"
	mapped.SafeBefore = new(`{"permission_codes":[]}`)
	mapped.SafeAfter = new(`{"code":"iam.auditor","permission_codes":["iam.audit.read"]}`)
	item, err = mapped.SafeItem()
	if err != nil || item.Before == nil || item.Before.PermissionCodes == nil || len(item.Before.PermissionCodes) != 0 || item.After == nil || len(item.After.PermissionCodes) != 1 || item.After.PermissionCodes[0] != "iam.audit.read" {
		t.Fatal("permissions seed snapshot pair did not project", err)
	}
	for name, alter := range map[string]func(*domain.AuditRecord){
		"actor user":     func(r *domain.AuditRecord) { r.ActorUserID = new(uint64(1)) },
		"actor service":  func(r *domain.AuditRecord) { r.ActorService = new("other") },
		"request marker": func(r *domain.AuditRecord) { r.RequestID = new("migration:clm-role-catalog-v1") },
		"target type":    func(r *domain.AuditRecord) { r.TargetType = "user" },
		"target bound":   func(r *domain.AuditRecord) { r.TargetID = "2147483648" },
		"target form":    func(r *domain.AuditRecord) { r.TargetID = "03" },
		"action":         func(r *domain.AuditRecord) { r.Action = "ROLE_CREATED" },
		"create before":  func(r *domain.AuditRecord) { r.SafeBefore = new(`{}`) },
		"mixed pair":     func(r *domain.AuditRecord) { *r = updated; r.SafeBefore = new(`{"name":"safe"}`) },
		"different role": func(r *domain.AuditRecord) {
			*r = updated
			r.SafeBefore = new(strings.Replace(oldRole, "iam.auditor", "iam.member", 1))
		},
		"missing field": func(r *domain.AuditRecord) { r.SafeAfter = new(strings.Replace(role, `,"description":null`, "", 1)) },
		"extra field": func(r *domain.AuditRecord) {
			r.SafeAfter = new(strings.Replace(role, `}`, `,"access_token":"synthetic"}`, 1))
		},
		"wrong key case": func(r *domain.AuditRecord) { r.SafeAfter = new(strings.Replace(role, `"code"`, `"Code"`, 1)) },
		"unknown role": func(r *domain.AuditRecord) {
			r.SafeAfter = new(strings.Replace(role, "iam.auditor", "iam.operator", 1))
		},
		"wrong boolean": func(r *domain.AuditRecord) { r.SafeAfter = new(strings.Replace(role, `true`, `"true"`, 1)) },
		"null boolean":  func(r *domain.AuditRecord) { r.SafeAfter = new(strings.Replace(role, `true`, `null`, 1)) },
		"invalid name": func(r *domain.AuditRecord) {
			r.SafeAfter = new(strings.Replace(role, `"IAM Auditor"`, `"`+strings.Repeat("a", 101)+`"`, 1))
		},
		"invalid status": func(r *domain.AuditRecord) { r.SafeAfter = new(strings.Replace(role, `"ACTIVE"`, `"REVOKED"`, 1)) },
		"null mapping":   func(r *domain.AuditRecord) { *r = mapped; r.SafeBefore = new(`{"permission_codes":null}`) },
		"malformed mapping": func(r *domain.AuditRecord) {
			*r = mapped
			r.SafeAfter = new(`{"code":"iam.auditor","permission_codes":[false]}`)
		},
	} {
		t.Run(name, func(t *testing.T) {
			row := base
			alter(&row)
			if got, err := row.SafeItem(); !errors.Is(err, common.ErrDependencyUnavailable) || got.ID != 0 || got.Before != nil || got.After != nil {
				t.Fatal("invalid legacy pair did not fail closed", err)
			}
		})
	}
}
