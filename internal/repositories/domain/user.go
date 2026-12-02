package domain

import (
	"database/sql"
	"github.com/siti-nabila/grpc-auth/pkg/types"
	"strings"
	"time"

	"github.com/siti-nabila/orm/orm"
)

const (
	UserListCursorField = "auth_id"
	UserListSearchField = "keyword"
)

type (
	UserReader interface {
		SearchUsers(
			opts orm.QueryOptions,
			filter UserListFilter,
		) (orm.PageData[UserSearchRow], error)
	}

	UserListRequest struct {
		Query  orm.QueryOptions
		LastID string
		Filter UserListFilter
	}

	UserListFilter struct {
		CreatedFrom     *time.Time
		CreatedTo       *time.Time
		RoleCodes       []uint64
		Statuses        []types.UserStatus
		ApplicationCode string
	}

	UserSearchRow struct {
		AuthID            int64                 `sql:"column:auth_id" json:"auth_id"`
		Email             string                `sql:"column:email" json:"email"`
		Name              string                `sql:"column:name" json:"name"`
		Address           string                `sql:"column:address" json:"address"`
		Phone             string                `sql:"column:phone" json:"phone"`
		CountryCode       string                `sql:"column:country_code" json:"country_code"`
		Status            types.UserStatus      `sql:"column:status" json:"status"`
		Version           int64                 `sql:"column:version" json:"version"`
		CreatedAt         time.Time             `sql:"column:created_at" json:"created_at"`
		Roles             []UserListRole        `sql:"-" json:"roles"`
		ApplicationAccess []UserListApplication `sql:"-" json:"application_access"`
		NameKey           sql.NullString        `sql:"column:key_name" json:"-"`
		AddressKey        sql.NullString        `sql:"column:key_address" json:"-"`
		PhoneKey          sql.NullString        `sql:"column:key_phone" json:"-"`
		RolesKey          sql.NullString        `sql:"column:key_roles" json:"-"`
		ApplicationsKey   sql.NullString        `sql:"column:key_application_access" json:"-"`
	}

	UserListCursorOptions struct {
		Query      orm.QueryOptions
		GlobalPage int
		Limit      int
	}
)

func (UserSearchRow) TableName() string {
	return "auth a"
}

func IsEmptyUserListLastID(lastIDText string) bool {
	lastIDText = strings.TrimSpace(lastIDText)
	return lastIDText == "" || lastIDText == "0"
}
