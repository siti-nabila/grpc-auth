package domain

import (
	"database/sql"
	"reflect"
	"regexp"

	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	contractdictionary "github.com/siti-nabila/api-contracts/pkg/dictionary"
	authdictionary "github.com/siti-nabila/api-contracts/pkg/dictionary/auth"
	"github.com/siti-nabila/grpc-auth/pkg/helpers"
	"github.com/siti-nabila/grpc-auth/pkg/types"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type (
	AuthWriterOld interface {
		UseTransaction(tx *sql.Tx)
		Begin() (*sql.Tx, error)

		Register(*AuthRequest) error
		RegisterTx(request *AuthRequest) (err error)
	}
	AuthWriter interface {
		Create(*AuthRequest) error
		// RegisterTx(request *AuthRequest) (err error)
	}

	AuthReader interface {
		GetById(id uint64) (Auth, error)
		GetByEmail(email string) (Auth, error)
	}

	AuthRequest struct {
		Id       uint64 `sql:"column:id;primaryKey" json:"id"`
		Email    string `sql:"column:email" json:"email"`
		Password string `sql:"column:password" json:"password"`
	}
	Auth struct {
		Id                 uint64           `sql:"column:id;primaryKey" json:"id"`
		Email              string           `sql:"column:email" json:"email"`
		Password           string           `sql:"column:password" json:"password"`
		CreatedAt          sql.NullTime     `sql:"column:created_at" json:"created_at"`
		UpdatedAt          sql.NullTime     `sql:"column:updated_at" json:"updated_at"`
		DeletedAt          sql.NullTime     `sql:"column:deleted_at" json:"deleted_at"`
		Status             types.UserStatus `sql:"column:status" json:"status"`
		AuthVersion        int64            `sql:"column:auth_version" json:"-"`
		Version            int64            `sql:"column:version" json:"version"`
		MustChangePassword bool             `sql:"column:must_change_password" json:"must_change_password"`
		PasswordChangedAt  sql.NullTime     `sql:"column:password_changed_at" json:"-"`
	}

	AuthResponse struct {
		Id        uint64       `sql:"column:id;primaryKey" json:"id"`
		Email     string       `sql:"column:email" json:"email"`
		Password  string       `sql:"column:password" json:"password"`
		CreatedAt sql.NullTime `sql:"column:created_at" json:"created_at"`
		UpdatedAt sql.NullTime `sql:"column:updated_at" json:"updated_at"`
		DeletedAt sql.NullTime `sql:"column:deleted_at" json:"deleted_at"`
	}
)

var emailRegex = regexp.MustCompile(
	`^[A-Za-z0-9](?:[A-Za-z0-9._~\-]*[A-Za-z0-9])?@` +
		`[A-Za-z0-9](?:[A-Za-z0-9._~\-]*[A-Za-z0-9])?(?:\.[A-Za-z0-9](?:[A-Za-z0-9._~\-]*[A-Za-z0-9])?)+$`,
)

func (a Auth) ToUserDataResponse() *userv1.UserResponse {
	return &userv1.UserResponse{
		Id:        a.Id,
		Email:     a.Email,
		CreatedAt: timestamppb.New(a.CreatedAt.Time),
	}

}

func (a *AuthRequest) Validate() error {
	errs := a.validateEmail()
	addLegacyPasswordErrors(errs, helpers.PasswordJsonTag, a.Password)
	if errs.Empty() {
		return nil
	}
	return errs
}

// ValidateLogin accepts the union of credentials issued by Register and CreateUser.
func (a *AuthRequest) ValidateLogin() error {
	errs := contractdictionary.FieldErrors{}
	if !managementEmail(a.Email) {
		errs = a.validateEmail()
	}
	if !userText(a.Password, 6, 50) {
		addLegacyPasswordErrors(errs, helpers.PasswordJsonTag, a.Password)
	}
	if errs.Empty() {
		return nil
	}
	return errs
}

func (a *AuthRequest) validateEmail() contractdictionary.FieldErrors {
	errs := contractdictionary.FieldErrors{}

	if a.Email == "" {
		errs.Add(helpers.EmailJsonTag, authdictionary.ErrRequired)
	}
	if len(a.Email) < 6 {
		errs.Add(helpers.EmailJsonTag, authdictionary.ErrMinLength(6))
	}
	if len(a.Email) > 50 {
		errs.Add(helpers.EmailJsonTag, authdictionary.ErrMaxLength(50))
	}
	if !isValidEmail(a.Email) && a.Email != "" {
		errs.Add(helpers.EmailJsonTag, authdictionary.ErrInvalidEmail)
	}
	return errs
}

func (a *AuthRequest) GetJSONTags() map[string]string {
	t := reflect.TypeOf(a)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	tags := make(map[string]string)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		jsonTag := field.Tag.Get("json")
		tags[field.Name] = jsonTag
	}
	return tags
}

func (a *AuthRequest) TableName() string {
	return "auth"
}

func (a *Auth) TableName() string {
	return "auth"
}
func isValidEmail(email string) bool {
	return emailRegex.MatchString(email)
}
