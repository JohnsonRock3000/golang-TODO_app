package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/JohnsonRock3000/golang-TODO_app/internal/core/domain"
	core_errors "github.com/JohnsonRock3000/golang-TODO_app/internal/core/errors"
	core_postgres_pool "github.com/JohnsonRock3000/golang-TODO_app/internal/core/repository/postgres/pool"
)

func (r *UsersRepository) GetUser(
	ctx context.Context,
	id int,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()
	querty := `
	SELECT id, version, full_name, phone_number
	FROM todoapp.users
	WHERE id=$1;
	`

	row := r.pool.QueryRow(ctx, querty, id)

	var userModal UserModel

	err := row.Scan(
		&userModal.ID,
		&userModal.Version,
		&userModal.FullName,
		&userModal.PhoneNumber,
	)

	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.User{}, fmt.Errorf("user with id=%d: %w", id, core_errors.ErrNotFound)
		}

		return domain.User{}, fmt.Errorf("scan error: %w", err)
	}

	userDomain := domain.NewUser(
		userModal.ID,
		userModal.Version,
		userModal.FullName,
		userModal.PhoneNumber,
	)

	return userDomain, nil
}
