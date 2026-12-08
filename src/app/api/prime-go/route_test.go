package route

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGET(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		statusCode int
		n          string
		result     string
	}{
		{name: "prime", query: "n=17", statusCode: http.StatusOK, n: "17", result: "true"},
		{name: "composite", query: "n=18", statusCode: http.StatusOK, n: "18", result: "false"},
		{name: "below two", query: "n=1", statusCode: http.StatusOK, n: "1", result: "false"},
		{name: "missing input", query: "", statusCode: http.StatusBadRequest},
		{name: "invalid input", query: "n=abc", statusCode: http.StatusBadRequest},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/prime-go?"+test.query, nil)
			response := httptest.NewRecorder()

			GET(response, request)

			if response.Code != test.statusCode {
				t.Fatalf("status = %d, want %d", response.Code, test.statusCode)
			}
			if test.statusCode != http.StatusOK {
				return
			}

			var body struct {
				Runtime string `json:"runtime"`
				N       string `json:"n"`
				Result  string `json:"resulr"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Runtime == "" || body.N != test.n || body.Result != test.result {
				t.Errorf("body = %+v, want runtime set, n=%q, resulr=%q", body, test.n, test.result)
			}
		})
	}
}
