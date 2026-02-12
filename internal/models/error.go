package models

import "errors"



var (
	EmailExist = errors.New("email already exist")
	ErrNotFound = errors.New("resource not found")
	Unautorized = errors.New("Unauthorized")
)