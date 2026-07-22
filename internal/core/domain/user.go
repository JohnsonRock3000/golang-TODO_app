package domain

import (
	"fmt"
	"regexp"

	core_errors "github.com/JohnsonRock3000/golang-TODO_app/internal/core/errors"
)

type User struct {
	ID          int
	Version     int
	FullName    string
	PhoneNumber *string
}

func NewUser(id int, version int, fullName string, phoneNomber *string) User {
	return User{
		ID:          id,
		Version:     version,
		FullName:    fullName,
		PhoneNumber: phoneNomber,
	}
}

func NewUserUninitialized(fullName string, phoneNumber *string) User {
	return User{UninitializedID, UninitializedVersion, fullName, phoneNumber}
}

func (u *User) Validate() error {
	fullNameLen := len([]rune(u.FullName))
	if fullNameLen < 3 || fullNameLen > 100 {
		return fmt.Errorf("invalid `FullName` len: %d: %w", fullNameLen, core_errors.ErrInvalidArgument)
	}

	if u.PhoneNumber != nil {
		phoneNumberLen := len([]rune(*u.PhoneNumber))
		if phoneNumberLen < 10 || phoneNumberLen > 15 {
			return fmt.Errorf("invalid `PhoneNumber` len: %d: %w", phoneNumberLen, core_errors.ErrInvalidArgument)
		}

		re := regexp.MustCompile(`^\+[0-9]+$`)

		if !re.MatchString(*u.PhoneNumber) {
			return fmt.Errorf("invalid `PhoneNumber` format:%w", core_errors.ErrInvalidArgument)
		}
	}

	return nil
}

type UserPatch struct {
	FullName    Nullable[string]
	PhoneNumber Nullable[string]
}

func NewUserPatch(
	fullName Nullable[string],
	phoneNumber Nullable[string],
) UserPatch {
	return UserPatch{
		FullName:    fullName,
		PhoneNumber: phoneNumber,
	}
}

func (p *UserPatch) Validate() error {
	if p.FullName.Set && p.FullName.Value == nil {
		return fmt.Errorf("`FullName` can't be pathced to NULL: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}

func (u *User) ApplyPatch(patch UserPatch) error {
	if err := patch.Validate(); err != nil {
		return fmt.Errorf("validate user patch: %w", err)
	}

	// Apply changes directly to the receiver
	if patch.FullName.Set {
		// FullName.Value must not be nil (validated), but guard defensively
		if patch.FullName.Value != nil {
			u.FullName = *patch.FullName.Value
		} else {
			u.FullName = ""
		}
	}

	if patch.PhoneNumber.Set {
		// PhoneNumber.Value may be nil (means set to NULL)
		u.PhoneNumber = patch.PhoneNumber.Value
	}

	if err := u.Validate(); err != nil {
		return fmt.Errorf("validate patched user: %w", err)
	}

	return nil
}
