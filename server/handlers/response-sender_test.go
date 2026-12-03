package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	a "github.com/stretchr/testify/assert"
)

type failingResponseWriter struct {
	header     http.Header
	statusCode int
	writeErr   error
}

func newFailingResponseWriter(writeErr error) *failingResponseWriter {
	return &failingResponseWriter{
		header:   make(http.Header),
		writeErr: writeErr,
	}
}

func (f *failingResponseWriter) Header() http.Header {
	return f.header
}

func (f *failingResponseWriter) WriteHeader(statusCode int) {
	f.statusCode = statusCode
}

func (f *failingResponseWriter) Write(_ []byte) (int, error) {
	return 0, f.writeErr
}

type failingMarshaler struct{}

func (failingMarshaler) MarshalJSON() ([]byte, error) {
	return nil, errors.New("marshal failure")
}

func TestSend(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		assert := a.New(t)
		recorder := httptest.NewRecorder()

		ok := send(recorder, []byte("hello"), http.StatusCreated)
		res := recorder.Result()
		body, err := io.ReadAll(res.Body)

		assert.True(ok)
		assert.NoError(err)
		assert.Equal(http.StatusCreated, res.StatusCode)
		assert.Equal([]byte("hello"), body)
	})

	t.Run("empty and nil payload", func(t *testing.T) {
		assert := a.New(t)
		recorder := httptest.NewRecorder()

		ok := send(recorder, nil, http.StatusOK)
		res := recorder.Result()
		body, err := io.ReadAll(res.Body)

		assert.True(ok)
		assert.NoError(err)
		assert.Equal(http.StatusOK, res.StatusCode)
		assert.Empty(body)
	})

	t.Run("write error returns false", func(t *testing.T) {
		assert := a.New(t)
		rw := newFailingResponseWriter(errors.New("write failed"))

		ok := send(rw, []byte("hello"), http.StatusOK)

		assert.False(ok)
		assert.Equal(http.StatusOK, rw.statusCode)
	})
}

func TestSendJson(t *testing.T) {
	assert := a.New(t)

	recorder := httptest.NewRecorder()
	SendJson(recorder, []byte(`{ "status": 200, "title": "Thank you" }`))
	res := recorder.Result()

	assert.Equal(http.StatusOK, res.StatusCode)
	assert.Equal(ContentTypeJson, res.Header.Get(HeaderContentType))

	// Check response body
	var payload HttpError
	err := json.NewDecoder(res.Body).Decode(&payload)
	assert.NoError(err)

	assert.Equal(200, payload.Status)
	assert.Equal("Thank you", payload.Title)
}

func TestSendJsonWithStatus(t *testing.T) {
	tests := []struct {
		name           string
		payload        []byte
		status         int
		presetCT       string
		expectedBody   string
		expectedStatus int
	}{
		{
			name:           "created with json object",
			payload:        []byte(`{"id":1}`),
			status:         http.StatusCreated,
			expectedBody:   `{"id":1}`,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "overwrites existing content type",
			payload:        []byte(`[1,2,3]`),
			status:         http.StatusAccepted,
			presetCT:       ContentTypeText,
			expectedBody:   `[1,2,3]`,
			expectedStatus: http.StatusAccepted,
		},
		{
			name:           "nil payload with no content status",
			payload:        nil,
			status:         http.StatusNoContent,
			expectedBody:   "",
			expectedStatus: http.StatusNoContent,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert := a.New(t)
			recorder := httptest.NewRecorder()
			if tc.presetCT != "" {
				recorder.Header().Set(HeaderContentType, tc.presetCT)
			}

			SendJsonWithStatus(recorder, tc.payload, tc.status)
			res := recorder.Result()
			body, err := io.ReadAll(res.Body)

			assert.NoError(err)
			assert.Equal(tc.expectedStatus, res.StatusCode)
			assert.Equal(ContentTypeJson, res.Header.Get(HeaderContentType))
			assert.Equal(tc.expectedBody, string(body))
		})
	}
}

func TestSendText(t *testing.T) {
	assert := a.New(t)

	recorder := httptest.NewRecorder()
	SendText(recorder, "Ok")
	res := recorder.Result()

	assert.Equal(http.StatusOK, res.StatusCode)
	assert.Equal(ContentTypeText, res.Header.Get(HeaderContentType))

	body, err := io.ReadAll(res.Body)
	assert.NoError(err)
	assert.Equal([]byte("Ok"), body)
}

func TestSendTextWithStatus(t *testing.T) {
	tests := []struct {
		name           string
		response       string
		status         int
		presetCT       string
		expectedBody   string
		expectedStatus int
	}{
		{
			name:           "created text response",
			response:       "created",
			status:         http.StatusCreated,
			expectedBody:   "created",
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "empty string with no content",
			response:       "",
			status:         http.StatusNoContent,
			expectedBody:   "",
			expectedStatus: http.StatusNoContent,
		},
		{
			name:           "unicode text overwrites content type",
			response:       "Héllo, 世界!",
			status:         http.StatusTeapot,
			presetCT:       ContentTypeJson,
			expectedBody:   "Héllo, 世界!",
			expectedStatus: http.StatusTeapot,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert := a.New(t)
			recorder := httptest.NewRecorder()
			if tc.presetCT != "" {
				recorder.Header().Set(HeaderContentType, tc.presetCT)
			}

			SendTextWithStatus(recorder, tc.response, tc.status)
			res := recorder.Result()
			body, err := io.ReadAll(res.Body)

			assert.NoError(err)
			assert.Equal(tc.expectedStatus, res.StatusCode)
			assert.Equal(ContentTypeText, res.Header.Get(HeaderContentType))
			assert.Equal(tc.expectedBody, string(body))
		})
	}
}

func TestSendJsonStruct(t *testing.T) {
	assert := a.New(t)

	type testStruct struct {
		Status int    `json:"status"`
		Title  string `json:"title"`
	}

	payload := testStruct{Status: 201, Title: "Created"}
	recorder := httptest.NewRecorder()
	SendStructAsJson(recorder, payload)
	res := recorder.Result()

	assert.Equal(http.StatusOK, res.StatusCode)
	assert.Equal(ContentTypeJson, res.Header.Get(HeaderContentType))

	var decoded testStruct
	err := json.NewDecoder(res.Body).Decode(&decoded)
	assert.NoError(err)
	assert.Equal(201, decoded.Status)
	assert.Equal("Created", decoded.Title)
}

func TestSendJsonStruct_NilAndCollections(t *testing.T) {
	t.Run("nil value marshals to null", func(t *testing.T) {
		assert := a.New(t)
		recorder := httptest.NewRecorder()

		SendStructAsJson(recorder, nil)
		res := recorder.Result()
		body, err := io.ReadAll(res.Body)

		assert.NoError(err)
		assert.Equal(http.StatusOK, res.StatusCode)
		assert.Equal(ContentTypeJson, res.Header.Get(HeaderContentType))
		assert.Equal("null", string(body))
	})

	t.Run("slice value marshals to json array", func(t *testing.T) {
		assert := a.New(t)
		recorder := httptest.NewRecorder()

		SendStructAsJson(recorder, []string{"a", "b"})
		res := recorder.Result()
		body, err := io.ReadAll(res.Body)

		assert.NoError(err)
		assert.Equal(http.StatusOK, res.StatusCode)
		assert.Equal(ContentTypeJson, res.Header.Get(HeaderContentType))
		assert.Equal(`["a","b"]`, string(body))
	})
}

func TestSendJsonStructWithStatus(t *testing.T) {
	assert := a.New(t)

	type testStruct struct {
		Status int    `json:"status"`
		Title  string `json:"title"`
	}

	payload := testStruct{Status: 202, Title: "Accepted"}
	recorder := httptest.NewRecorder()
	SendStructAsJsonWithStatus(recorder, payload, http.StatusAccepted)
	res := recorder.Result()

	assert.Equal(http.StatusAccepted, res.StatusCode)
	assert.Equal(ContentTypeJson, res.Header.Get(HeaderContentType))

	var decoded testStruct
	err := json.NewDecoder(res.Body).Decode(&decoded)
	assert.NoError(err)
	assert.Equal(202, decoded.Status)
	assert.Equal("Accepted", decoded.Title)
}

func TestSendJsonStruct_MarshalError(t *testing.T) {
	tests := []struct {
		name    string
		payload interface{}
		status  int
	}{
		{
			name:    "channel cannot be marshaled",
			payload: make(chan int),
			status:  http.StatusOK,
		},
		{
			name:    "NaN float cannot be marshaled and does not corrupt custom status",
			payload: math.NaN(),
			status:  http.StatusCreated,
		},
		{
			name:    "custom marshaler error falls back to 500 problem+json",
			payload: failingMarshaler{},
			status:  http.StatusAccepted,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert := a.New(t)
			recorder := httptest.NewRecorder()

			SendStructAsJsonWithStatus(recorder, tc.payload, tc.status)
			res := recorder.Result()

			assert.Equal(http.StatusInternalServerError, res.StatusCode)
			assert.Equal(ContentTypeProblemJson, res.Header.Get(HeaderContentType))

			var errPayload HttpError
			err := json.NewDecoder(res.Body).Decode(&errPayload)
			assert.NoError(err)
			assert.Equal(http.StatusInternalServerError, errPayload.Status)
			assert.Equal("Internal Server Error", errPayload.Title)
		})
	}
}
