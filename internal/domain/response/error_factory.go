package response

import (
	"fmt"
)

func NewErrorResponse(message string, code int) *ErrorResponse {
	return &ErrorResponse{
		Status:  "error",
		Message: message,
		Code:    code,
	}
}

func ToGraphqlErrorFromErrorResponse(errResp *ErrorResponse) error {
	if errResp == nil {
		return nil
	}

	if errResp.Message == "" {
		errResp.Message = "unknown error occurred"
	}
	return fmt.Errorf("graphql error: [%d] %s - %s", errResp.Code, errResp.Status, errResp.Message)
}

func NewGraphqlError(statusText string, message string, code int) error {
	errResp := &ErrorResponse{
		Status:  statusText,
		Message: message,
		Code:    code,
	}

	return fmt.Errorf("graphql error: [%d] %s - %s", errResp.Code, errResp.Status, errResp.Message)
}
