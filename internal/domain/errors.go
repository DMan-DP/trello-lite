package domain

import "errors"

var ErrEmailAlreadyExists = errors.New("email already exists")
var ErrNotFound = errors.New("not found")
var ErrListNotFound = errors.New("list not found")
