package filetype

import "errors"

var (
	ErrFileNotFound      = errors.New("file_not_found")
	ErrCannotReadHeader  = errors.New("cannot_read_header")
	ErrUnsupportedFormat = errors.New("unsupported_format")
)
