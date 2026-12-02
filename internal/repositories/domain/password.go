package domain

import (
	"github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/auth"
)

type ChangePasswordInput struct {
	CurrentPassword string `json:"-"`
	NewPassword     string `json:"-"`
}

func (r ChangePasswordInput) Validate() error {
	errs := dictionary.FieldErrors{}
	if !userText(r.CurrentPassword, 6, 50) {
		addLegacyPasswordErrors(errs, "current_password", r.CurrentPassword)
	}
	addLegacyPasswordErrors(errs, "new_password", r.NewPassword)
	if errs.Empty() {
		return nil
	}
	return errs
}

func addLegacyPasswordErrors(errs dictionary.FieldErrors, field, value string) {
	if value == "" {
		errs.Add(field, auth.ErrRequired)
	}
	if len(value) < 6 {
		errs.Add(field, auth.ErrMinLength(6))
	}
	if len(value) > 50 {
		errs.Add(field, auth.ErrMaxLength(50))
	}
}
