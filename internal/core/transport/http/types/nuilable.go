package core_http_types

import (
	"encoding/json"

	"github.com/JohnsonRock3000/golang-TODO_app/internal/core/domain"
)

type Nullible[T any] struct {
	domain.Nullable[T]
}

func (n *Nullible[T]) UnmarshalJSON(b []byte) error {
	n.Set = true

	if string(b) == "null" {
		n.Value = nil

		return nil
	}

	var value T

	if err := json.Unmarshal(b, &value); err != nil {
		return err
	}

	n.Value = &value

	return nil
}

func (n *Nullible[T]) ToDomain() domain.Nullable[T] {
	return domain.Nullable[T]{
		Value: n.Value,
		Set:   n.Set,
	}
}
