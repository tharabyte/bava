package model

import "errors"

// IsCode says whether err carries code.
func IsCode(err error, code string) bool {
	var c *CodeError
	return errors.As(err, &c) && c.Code == code
}
