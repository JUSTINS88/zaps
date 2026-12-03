package middleware

import "errors"

var ErrNoAuthorizationHeader = errors.New("authorization header not provided")
var ErrInvalidAuthorizationHeader = errors.New("invalid authorization header format")
var ErrUnauthorized = errors.New("Invalid authentication credentia")
var ErrNoUserIDInContext = errors.New("no user ID in context")
