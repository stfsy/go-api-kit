package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/stfsy/go-api-kit/server/handlers/validation"
)

func ValidatingHandler[T any](handler func(http.ResponseWriter, *http.Request, *T)) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		method := r.Method
		hasBody := false
		validateEmpty := false

		switch method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
			validateEmpty = true
			if r.ContentLength != 0 && r.Body != nil && r.Body != http.NoBody {
				hasBody = true
			}
		case http.MethodDelete:
			if r.ContentLength > 0 {
				hasBody = true
			} else {
				te := strings.ToLower(strings.TrimSpace(r.Header.Get("Transfer-Encoding")))
				if strings.Contains(te, "chunked") {
					hasBody = true
				}
			}
		}

		if !hasBody && !validateEmpty {
			handler(w, r, nil)
			return
		}

		var body T
		if hasBody {
			decoder := json.NewDecoder(r.Body)
			decoder.DisallowUnknownFields()

			if err := decoder.Decode(&body); err != nil {
				if !errors.Is(err, io.EOF) {
					SendBadRequest(w, nil)
					return
				}
				if !validateEmpty {
					handler(w, r, nil)
					return
				}
			}
		}

		validationErrors := validation.ValidateStruct(&body)
		if len(validationErrors) != 0 {
			errorDetails := make(ErrorDetails, len(validationErrors))
			for field, errDetail := range validationErrors {
				errorDetails[field] = ErrorDetail{Message: errDetail.Message}
			}
			SendValidationError(w, errorDetails)
			return
		}

		handler(w, r, &body)
	}
}
