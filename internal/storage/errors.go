package storage

import "errors"

// ErrNotFound means the requested stored object does not exist.
var ErrNotFound = errors.New("storage: object not found")