package httpx_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/charmingruby/erebor/httpx"
)

type payload struct {
	Name string `json:"name" validate:"required"`
}

func TestDoResponse(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		body      string
		want      string
		status    int
		wantError bool
	}{
		{name: "json", body: `{"name":"Erebor"}`, status: http.StatusOK, want: "Erebor"},
		{name: "empty", status: http.StatusOK},
		{name: "whitespace", body: " \n\t", status: http.StatusOK},
		{name: "no content", status: http.StatusNoContent},
		{name: "invalid", body: "{", status: http.StatusOK, wantError: true},
		{name: "trailing json", body: "{} {}", status: http.StatusOK, wantError: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(server.Close)

			client := httpx.NewClient()
			result, err := httpx.Do[payload](t.Context(), client, httpx.Request{
				URL: server.URL, Method: http.MethodGet, ExpectedStatus: tc.status,
			})
			if tc.wantError {
				if !errors.Is(err, httpx.ErrDecodeResponse) || result != nil {
					t.Fatalf("result = %+v, err = %v", result, err)
				}
				return
			}
			if err != nil || result == nil || result.Name != tc.want {
				t.Fatalf("result = %+v, err = %v", result, err)
			}
		})
	}
}

func TestParseRequestInvalidBody(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, body string
		wantFields bool
	}{
		{name: "malformed", body: "{"},
		{name: "validation", body: "{}", wantFields: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			recorder := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(tc.body))
			parsed, err := httpx.ParseRequest[payload](recorder, request)
			if parsed != nil || err == nil || recorder.Code != http.StatusBadRequest {
				t.Fatalf("parsed = %+v, err = %v, status = %d", parsed, err, recorder.Code)
			}
			body := recorder.Body.String()
			if !strings.HasPrefix(body, `{"message":"invalid payload: `) ||
				strings.Contains(body, `"fields":`) != tc.wantFields {
				t.Fatalf("unexpected body: %s", body)
			}
		})
	}
}
