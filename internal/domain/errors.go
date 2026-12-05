package domain

import "errors"

var ErrNotFound = errors.New("entity not found")
var ErrInvalidUserName = errors.New("invalid username")
