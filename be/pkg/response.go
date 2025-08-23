package pkg

import (
	"log"
	"runtime"
)

type ErrorResponse struct {
	StatusCode int    `json:"status_code"`
	Error      error  `json:"-"`
	Message    string `json:"-"`
}

func NewErrorResponse(statusCode int, err error) *ErrorResponse {
	pc, file, line, ok := runtime.Caller(1)
	if !ok {
		return &ErrorResponse{
			StatusCode: statusCode,
			Error:      err,
			Message:    err.Error(),
		}
	}

	fn := runtime.FuncForPC(pc)
	funcName := ""
	if fn != nil {
		funcName = fn.Name()
	}

	log.Printf("error: {\"message\": \"%s\", \"file\": \"%s:%d\", \"func\": \"%s\"}\n", err.Error(), file, line, funcName)
	return &ErrorResponse{
		StatusCode: statusCode,
		Error:      err,
		Message:    err.Error(),
	}
}
