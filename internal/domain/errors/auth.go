package errors

import "gitlab.mk-dev.ru/pkg-go/errors"

func Auth(in any, options ...any) errors.Error {
	return errors.New(in, errors.DomainError{
		Service: "auth-provider",
		Domain:  "auth",
	}, options...)
}
