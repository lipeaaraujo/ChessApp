package error

import (
	"fmt"
	"net/http"
)

type HttpError struct {
	Err  string
	Code int
	Msg  string
}

func (e HttpError) Error() string {
	return fmt.Sprintf("message: %s, code: %d", e.Msg, e.Code)
}

func NewHttpError(err error, code int, msg string) HttpError {
	return HttpError{
		Code: code,
		Msg:  msg,
		Err:  err.Error(),
	}
}

func NewDBConnectionError(err error) HttpError {
	return HttpError{
		Code: http.StatusInternalServerError,
		Msg:  "Failed to connect to database",
		Err:  err.Error(),
	}
}

func NewPrepareSQLStatementError(err error) HttpError {
	return HttpError{
		Code: http.StatusInternalServerError,
		Msg:  "Failed to prepare SQL statement",
		Err:  err.Error(),
	}
}

func NewExecSQLStatementError(err error) HttpError {
	return HttpError{
		Code: http.StatusInternalServerError,
		Msg:  "Failed to execute SQL statement",
		Err:  err.Error(),
	}
}
