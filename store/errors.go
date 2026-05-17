package store

import "errors"

var ErrNoSuchID error = errors.New("Error! There is no such ID!")
var ErrCantRead error = errors.New("Error! I can't read from PG Database!")
