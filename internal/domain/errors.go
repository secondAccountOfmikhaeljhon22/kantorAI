package domain

import "errors"

// Error umum domain. Repository menerjemahkan error database (mis. sql.ErrNoRows)
// ke error ini, sehingga service dan handler tidak bergantung pada detail SQL.
var (
	ErrNotFound      = errors.New("resource not found")
	ErrAlreadyExists = errors.New("resource already exists")
	ErrInvalidInput  = errors.New("invalid input")
)
