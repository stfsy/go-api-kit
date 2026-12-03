package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const (
	HeaderContentType = "Content-Type"

	ContentTypeText        = "text/plain; charset=utf-8"
	ContentTypeJson        = "application/json"
	ContentTypeProblemJson = "application/problem+json"
)

func send(rw http.ResponseWriter, response []byte, status int) bool {
	rw.WriteHeader(status)
	_, err := rw.Write(response)
	if err != nil {
		logger.Error(fmt.Sprintf("Unable to send response to stream %s", err.Error()))
		return false
	}

	return true
}

// SendText sends a plain text response with HTTP status code 200 OK.
func SendText(rw http.ResponseWriter, response string) {
	SendTextWithStatus(rw, response, http.StatusOK)
}

// SendTextWithStatus sends a plain text response with the specified HTTP status code.
func SendTextWithStatus(rw http.ResponseWriter, response string, status int) {
	rw.Header().Set(HeaderContentType, ContentTypeText)
	_ = send(rw, []byte(response), status)
}

// SendJson sends a JSON response with HTTP status code 200 OK.
func SendJson(rw http.ResponseWriter, response []byte) {
	SendJsonWithStatus(rw, response, http.StatusOK)
}

// SendJsonWithStatus sends a JSON response with the specified HTTP status code.
func SendJsonWithStatus(rw http.ResponseWriter, response []byte, status int) {
	rw.Header().Set(HeaderContentType, ContentTypeJson)
	_ = send(rw, response, status)
}

// SendStructAsJson marshals v to JSON in memory first to avoid partial writes
// and status code corruption if encoding fails. It sets HTTP status code to 200 OK on success.
func SendStructAsJson(rw http.ResponseWriter, v interface{}) {
	SendStructAsJsonWithStatus(rw, v, http.StatusOK)
}

// SendStructAsJsonWithStatus marshals v to JSON in memory first to avoid partial writes
// and status code corruption if encoding fails. It sets the provided HTTP status code on success.
func SendStructAsJsonWithStatus(rw http.ResponseWriter, v interface{}, status int) {
	b, err := json.Marshal(v)
	if err != nil {
		logger.Error(fmt.Sprintf("Unable to encode response as JSON %s", err.Error()))
		SendInternalServerError(rw, nil)
		return
	}
	SendJsonWithStatus(rw, b, status)
}
