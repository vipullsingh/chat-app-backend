package errorHandler

import "errors"

var (
	ErrNoData           = errors.New("no data found")
	ErrInvalidQRConfig  = errors.New("invalid qr config")
	ErrInvalidInput     = errors.New("invalid input")
	ErrTimeout          = errors.New("timeout error")
	ErrUnexpected       = errors.New("unexpected error")
	ErrRecExists        = errors.New("rec already exists")
	ErrInvalidMongoId   = errors.New("invalid mongo id")
	ErrNoUpdate         = errors.New("updated count is 0")
	ErrNoDelete         = errors.New("deleted count is 0")
	ErrFileMaxSizeLimit = errors.New("file size limit exceeded")
)
