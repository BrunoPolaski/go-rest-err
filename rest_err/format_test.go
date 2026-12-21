package rest_err

import "testing"

func TestConstructorsKeepPercentWithoutArgs(t *testing.T) {
	constructors := map[string]func(string, ...any) *RestErr{
		"BadRequest":           NewBadRequestError,
		"InternalServer":       NewInternalServerError,
		"NotFound":             NewNotFoundError,
		"Forbidden":            NewForbiddenError,
		"Unauthorized":         NewUnauthorizedError,
		"BadGateway":           NewBadGatewayError,
		"Conflict":             NewConflictError,
		"TooManyRequests":      NewTooManyRequestsError,
		"ServiceUnavailable":   NewServiceUnavailableError,
		"GatewayTimeout":       NewGatewayTimeoutError,
		"PreconditionFailed":   NewPreconditionFailedError,
		"NotAcceptable":        NewNotAcceptableError,
		"LengthRequired":       NewLengthRequiredError,
		"UnsupportedMediaType": NewUnsupportedMediaTypeError,
		"ExpectationFailed":    NewExpectationFailedError,
		"RequestTimeout":       NewRequestTimeoutError,
		"HttpVersion":          NewHttpVersionNotSupportedError,
	}

	for name, newErr := range constructors {
		t.Run(name, func(t *testing.T) {
			msg := "discount must be under 50%"
			if got := newErr(msg).Message; got != msg {
				t.Fatalf("got %q", got)
			}
			if got := newErr("user %d not found", 42).Message; got != "user 42 not found" {
				t.Fatalf("got %q", got)
			}
		})
	}
}
