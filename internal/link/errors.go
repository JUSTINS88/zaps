package link

import "errors"

var ErrSlugNotFound = errors.New("slug not found")
var ErrInvalidInput = errors.New("invalid input")
var ErrSlugConflict = errors.New("slug conflict")
var ErrLinkNotFound = errors.New("link not found")
