package domain

import (
	"encoding/json"
	"strconv"

	"github.com/siti-nabila/grpc-auth/pkg/types"
)

func (r AuditRecord) legacyIAMSeedSnapshots() (before, after *SafeSnapshot, ok bool) {
	if r.ActorUserID != nil || r.ActorService == nil || *r.ActorService != "database-migration" ||
		r.RequestID == nil || *r.RequestID != "migration:iam-catalog-v1" || r.TargetType != "role" {
		return nil, nil, false
	}
	id, err := strconv.ParseInt(r.TargetID, 10, 32)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != r.TargetID {
		return nil, nil, false
	}

	switch r.Action {
	case "iam.role.created.v1", "iam.role.updated.v1":
		after, code := legacyIAMRole(r.SafeAfter)
		if r.Action == "iam.role.created.v1" {
			return nil, after, r.SafeBefore == nil && after != nil
		}
		before, oldCode := legacyIAMRole(r.SafeBefore)
		return before, after, before != nil && after != nil && oldCode == code
	case "iam.role.permissions_changed.v1":
		beforeFields := exactSnapshotFields(r.SafeBefore, "permission_codes")
		afterFields := exactSnapshotFields(r.SafeAfter, "code", "permission_codes")
		if legacyIAMRoleCode(afterFields) == "" {
			return nil, nil, false
		}
		delete(afterFields, "code")
		before, after = projectSeedSnapshot(beforeFields), projectSeedSnapshot(afterFields)
		return before, after, before != nil && before.PermissionCodes != nil && after != nil && after.PermissionCodes != nil
	default:
		return nil, nil, false
	}
}

func legacyIAMRole(raw *string) (*SafeSnapshot, string) {
	fields := exactSnapshotFields(raw, "code", "name", "description", "status", "is_system")
	code := legacyIAMRoleCode(fields)
	var system *bool
	if code == "" || json.Unmarshal(fields["is_system"], &system) != nil || system == nil {
		return nil, ""
	}
	delete(fields, "code")
	delete(fields, "is_system")
	snapshot := projectSeedSnapshot(fields)
	if snapshot == nil || snapshot.Name == nil || *snapshot.Name == "" ||
		(types.RoleStatus(snapshot.Status) != types.RoleActive && types.RoleStatus(snapshot.Status) != types.RoleDisabled) {
		return nil, ""
	}
	return snapshot, code
}

func legacyIAMRoleCode(fields map[string]json.RawMessage) string {
	var code types.RoleCode
	if json.Unmarshal(fields["code"], &code) == nil {
		switch code {
		case types.RoleIAMMember, types.RoleIAMPlatformAdmin, "iam.auditor":
			return string(code)
		}
	}
	return ""
}

func exactSnapshotFields(raw *string, keys ...string) map[string]json.RawMessage {
	var fields map[string]json.RawMessage
	if raw == nil || json.Unmarshal([]byte(*raw), &fields) != nil || len(fields) != len(keys) {
		return nil
	}
	for _, key := range keys {
		if _, ok := fields[key]; !ok {
			return nil
		}
	}
	return fields
}

func projectSeedSnapshot(fields map[string]json.RawMessage) *SafeSnapshot {
	if fields == nil {
		return nil
	}
	data, err := json.Marshal(fields)
	var snapshot SafeSnapshot
	if err != nil || json.Unmarshal(data, &snapshot) != nil {
		return nil
	}
	return &snapshot
}
