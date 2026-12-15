package httpx

import (
	"encoding/json"
	"net/http"
)

type Code string

const (
	BadRequest         Code = "BAD_REQUEST"
	ValidationError    Code = "VALIDATION_ERROR"
	Unauthorized       Code = "UNAUTHORIZED"
	Forbidden          Code = "FORBIDDEN"
	NotFound           Code = "NOT_FOUND"
	Conflict           Code = "CONFLICT"
	AlreadyExists      Code = "ALREADY_EXISTS"
	RateLimitExceeded  Code = "RATE_LIMIT_EXCEEDED"
	InternalError      Code = "INTERNAL_ERROR"
	ServiceUnavailable Code = "SERVICE_UNAVAILABLE"
	JsonMalformed      Code = "INVALID_REQUEST_BODY"
)

type errorPayload struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

type errorEnvelope struct {
	Error errorPayload `json:"error"`
}

func AppError(w http.ResponseWriter, statusCode int, errorMsg string, code Code) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	err := errorEnvelope{
		Error: errorPayload{
			Code:    code,
			Message: errorMsg,
		},
	}
	json.NewEncoder(w).Encode(err)
}
