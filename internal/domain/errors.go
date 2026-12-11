package domain

import "errors"

var ErrNotFound = errors.New("entity not found")
var ErrInvalidUserName = errors.New("invalid username")
var ErrInvalidInput = errors.New("invalid input")
var ErrAlreadyExists = errors.New("user already exist")
