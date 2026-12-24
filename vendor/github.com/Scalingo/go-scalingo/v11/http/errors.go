package http

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/Scalingo/go-scalingo/v11/debug"
	"github.com/Scalingo/go-utils/errors/v3"
)

type (
	BadRequestError struct {
		ErrMessage string `json:"error"`
		Code       string `json:"code"`
	}

	PaymentRequiredError struct {
		Name       string `json:"name"`
		ErrMessage string `json:"error"`
		URL        string `json:"url"`
	}

	NotFoundError struct {
		Resource string `json:"resource"`
		Err      string `json:"error"`
	}

	ForbiddenError struct {
		Err  string `json:"error"`
		Code string `json:"code"`
	}

	ConflictError struct {
		Err string `json:"error"`
	}

	UnprocessableEntity struct {
		Errors map[string][]string `json:"errors"`
	}

	TooManyRequestsError struct {
		ErrMessage string `json:"error"`
		Code       string `json:"code"`
	}

	APIError struct {
		Error string `json:"error"`
	}

	RequestFailedError struct {
		Code     int
		APIError error
		Req      *APIRequest
		Message  string
	}
)

var ErrOTPRequired = stderrors.New("OTP Required")

// IsOTPRequired tests if the authentication backend return an OTP Required error
func IsOTPRequired(err error) bool {
	if errors.Is(err, ErrOTPRequired) {
		return true
	}

	rerr, ok := err.(*RequestFailedError)
	if !ok {
		return false
	}

	if rerr.Message == "OTP Required" {
		return true
	}
	return false
}

func (err BadRequestError) Error() string {
	return fmt.Sprintf("400 Bad Request → %v", err.ErrMessage)
}

func (err PaymentRequiredError) Error() string {
	return fmt.Sprintf("%v\n→ %v", err.ErrMessage, err.URL)
}

func (err NotFoundError) Error() string {
	if err.Resource == "app" {
		return "The application was not found, did you make a typo?"
	} else if err.Resource == "container_type" {
		return "This type of container was not found, please ensure it is present in your Procfile\n→ https://doc.scalingo.com/platform/app/procfile"
	} else if err.Resource != "" {
		return fmt.Sprintf("The %s was not found", err.Resource)
	} else {
		// Sometimes the API does not return a resource in the body, but the error
		// message is self-explained.
		return err.Err
	}
}

func (err UnprocessableEntity) Error() string {
	errArray := make([]string, 0, len(err.Errors))
	for attr, attrErrs := range err.Errors {
		errArray = append(errArray, fmt.Sprintf("* %s → %s", attr, strings.Join(attrErrs, ", ")))
	}
	return strings.Join(errArray, "\n")
}

func (err TooManyRequestsError) Error() string {
	return fmt.Sprintf("429 Too Many Requests → %v", err.ErrMessage)
}

func (err ForbiddenError) Error() string {
	return fmt.Sprintf("Request forbidden (403): %v", err.Err)
}

func (err ConflictError) Error() string {
	return fmt.Sprintf("409 Conflict → %v", err.Err)
}

func NewRequestFailedError(ctx context.Context, res *http.Response, req *APIRequest) error {
	debug.Printf("APIRequest Error: [%d] %s %s%s", res.StatusCode, req.Method, req.URL, req.Endpoint)
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusBadRequest: // 400
		var badRequestError BadRequestError
		_, err := parseJSON(ctx, res, &badRequestError)
		if err != nil {
			return err
		}
		return &RequestFailedError{Code: res.StatusCode, APIError: badRequestError, Req: req}
	case http.StatusUnauthorized: // 401
		var apiErr APIError
		_, err := parseJSON(ctx, res, &apiErr)
		if err != nil {
			return err
		}
		return &RequestFailedError{Code: res.StatusCode, APIError: errors.New(ctx, "unauthorized - you are not authorized to do this operation"), Req: req, Message: apiErr.Error}
	case http.StatusPaymentRequired: // 402
		var paymentRequiredErr PaymentRequiredError
		_, err := parseJSON(ctx, res, &paymentRequiredErr)
		if err != nil {
			return err
		}
		return &RequestFailedError{Code: res.StatusCode, APIError: paymentRequiredErr, Req: req}
	case http.StatusForbidden: // 403
		var forbiddenError ForbiddenError
		_, err := parseJSON(ctx, res, &forbiddenError)
		if err != nil {
			return err
		}
		return &RequestFailedError{Code: res.StatusCode, APIError: forbiddenError, Req: req}
	case http.StatusNotFound: // 404
		var notFoundErr NotFoundError
		_, err := parseJSON(ctx, res, &notFoundErr)
		if err != nil {
			return err
		}
		return &RequestFailedError{Code: res.StatusCode, APIError: notFoundErr, Req: req}
	case http.StatusConflict: // 409
		var conflictErr ConflictError
		_, err := parseJSON(ctx, res, &conflictErr)
		if err != nil {
			return err
		}
		return &RequestFailedError{Code: res.StatusCode, APIError: conflictErr, Req: req}
	case http.StatusGone: // 410
		return responseMessageError(ctx, res, req, "the requested resource is no longer available")
	case http.StatusUnprocessableEntity: // 422
		var unprocessableError UnprocessableEntity
		body, err := parseJSON(ctx, res, &unprocessableError)
		if err != nil {
			return err
		}
		if len(unprocessableError.Errors) == 0 {
			return errors.Newf(ctx, "invalid body when returning a 422 Unprocessable Content: %v", body)
		}
		return &RequestFailedError{Code: res.StatusCode, APIError: unprocessableError, Req: req}
	case http.StatusTooManyRequests: // 429
		var tooManyRequestsError TooManyRequestsError
		_, err := parseJSON(ctx, res, &tooManyRequestsError)
		if err != nil {
			return err
		}
		return &RequestFailedError{Code: res.StatusCode, APIError: tooManyRequestsError, Req: req}
	case http.StatusInternalServerError: // 500
		return &RequestFailedError{Code: res.StatusCode, APIError: errors.New(ctx, "server internal error - our team has been notified"), Req: req}
	case http.StatusServiceUnavailable: // 503
		return responseMessageError(ctx, res, req, "upstream provider returned an error, please retry later")
	default:
		return &RequestFailedError{Code: res.StatusCode, APIError: fmt.Errorf("invalid status from server: %v", res.Status), Req: req}
	}
}

func responseMessageError(ctx context.Context, res *http.Response, req *APIRequest, fallback string) *RequestFailedError {
	const maxErrorBodySize = 4 * 1024

	var apiErr APIError
	err := json.NewDecoder(io.LimitReader(res.Body, maxErrorBodySize)).Decode(&apiErr)
	if err == nil && apiErr.Error != "" {
		fallback = apiErr.Error
	}

	return &RequestFailedError{Code: res.StatusCode, APIError: errors.New(ctx, fallback), Req: req}
}

func (err *RequestFailedError) Error() string {
	return err.APIError.Error()
}

func (err *RequestFailedError) String() string {
	return err.APIError.Error()
}

func IsRequestFailedError(err error) bool {
	_, ok := err.(*RequestFailedError)
	return ok
}
