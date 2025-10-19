package repository

import "errors"

var (
	ErrBookAlreadyRead  = errors.New("this book has already been read")
	ErrBookNotYetRead   = errors.New("this book has not yet been read")
	ErrBookAlreadyExist = errors.New("this book already exist in library")
	ErrBookNotExist     = errors.New("this book not exist in library")
	ErrInvalidParam     = errors.New("invalid sorted library parameter")
)
