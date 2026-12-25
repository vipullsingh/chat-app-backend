package errorHandler

import "errors"

var (
	ErrInvalidMongoId  = errors.New("invalid mongo id")
	ErrInvalidToken    = errors.New("invalid token")
	ErrNoData          = errors.New("no data found")
	ErrInvalidQRConfig = errors.New("invalid qr config")
	ErrInvalidInput    = errors.New("invalid input")
	ErrTimeout         = errors.New("timeout error")
	ErrUnexpected      = errors.New("unexpected error")
	ErrRecExists       = errors.New("rec already exists")
)
