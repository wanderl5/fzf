package fzf

import (
	"strings"
	"testing"
)

func TestParseGetParams(t *testing.T) {
	tests := []struct {
		name          string
		query         string
		expectedLimit int
		expectedOffset int
	}{
		{
			name:          "empty query",
			query:         "",
			expectedLimit: defaultLimit,
			expectedOffset: 0,
		},
		{
			name:          "only limit",
			query:         "limit=50",
			expectedLimit: 50,
			expectedOffset: 0,
		},
		{
			name:          "only offset",
			query:         "offset=10",
			expectedLimit: defaultLimit,
			expectedOffset: 10,
		},
		{
			name:          "both limit and offset",
			query:         "limit=50&offset=10",
			expectedLimit: 50,
			expectedOffset: 10,
		},
		{
			name:          "limit=0 should use default",
			query:         "limit=0",
			expectedLimit: defaultLimit,
			expectedOffset: 0,
		},
		{
			name:          "negative limit should use default",
			query:         "limit=-1",
			expectedLimit: defaultLimit,
			expectedOffset: 0,
		},
		{
			name:          "negative offset",
			query:         "offset=-5",
			expectedLimit: defaultLimit,
			expectedOffset: -5,
		},
		{
			name:          "large limit (should not be truncated in parseGetParams)",
			query:         "limit=999999",
			expectedLimit: 999999,
			expectedOffset: 0,
		},
		{
			name:          "maxLimit value",
			query:         "limit=1000",
			expectedLimit: 1000,
			expectedOffset: 0,
		},
		{
			name:          "invalid parameter (ignored)",
			query:         "foo=bar",
			expectedLimit: defaultLimit,
			expectedOffset: 0,
		},
		{
			name:          "invalid limit value (non-numeric)",
			query:         "limit=abc",
			expectedLimit: defaultLimit,
			expectedOffset: 0,
		},
		{
			name:          "invalid offset value (non-numeric)",
			query:         "offset=xyz",
			expectedLimit: defaultLimit,
			expectedOffset: 0,
		},
		{
			name:          "limit with extra params",
			query:         "limit=200&foo=bar&offset=30",
			expectedLimit: 200,
			expectedOffset: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := parseGetParams(tt.query)
			if params.limit != tt.expectedLimit {
				t.Errorf("expected limit=%d, got %d", tt.expectedLimit, params.limit)
			}
			if params.offset != tt.expectedOffset {
				t.Errorf("expected offset=%d, got %d", tt.expectedOffset, params.offset)
			}
		})
	}
}

func TestDefaultLimitAndMaxLimitConstants(t *testing.T) {
	if defaultLimit != 100 {
		t.Errorf("expected defaultLimit=100, got %d", defaultLimit)
	}
	if maxLimit != 1000 {
		t.Errorf("expected maxLimit=1000, got %d", maxLimit)
	}
}

func TestGetRegex(t *testing.T) {
	tests := []struct {
		name           string
		requestLine    string
		shouldMatch    bool
		expectedQuery  string
	}{
		{
			name:          "GET / without query",
			requestLine:   "GET / HTTP/1.1",
			shouldMatch:   true,
			expectedQuery: "",
		},
		{
			name:          "GET / with simple query",
			requestLine:   "GET /?limit=10&offset=5 HTTP/1.1",
			shouldMatch:   true,
			expectedQuery: "limit=10&offset=5",
		},
		{
			name:          "GET / with negative offset",
			requestLine:   "GET /?offset=-1 HTTP/1.1",
			shouldMatch:   true,
			expectedQuery: "offset=-1",
		},
		{
			name:          "GET / with negative offset and limit",
			requestLine:   "GET /?limit=10&offset=-50 HTTP/1.1",
			shouldMatch:   true,
			expectedQuery: "limit=10&offset=-50",
		},
		{
			name:          "GET / with large limit",
			requestLine:   "GET /?limit=999999 HTTP/1.1",
			shouldMatch:   true,
			expectedQuery: "limit=999999",
		},
		{
			name:          "GET / with special chars in query",
			requestLine:   "GET /?limit=100&offset=-10&foo=bar-baz HTTP/1.1",
			shouldMatch:   true,
			expectedQuery: "limit=100&offset=-10&foo=bar-baz",
		},
		{
			name:          "POST request should not match",
			requestLine:   "POST / HTTP/1.1",
			shouldMatch:   false,
			expectedQuery: "",
		},
		{
			name:          "GET with path should not match",
			requestLine:   "GET /api/status HTTP/1.1",
			shouldMatch:   false,
			expectedQuery: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := getRegex.FindStringSubmatch(tt.requestLine)
			
			if tt.shouldMatch {
				if len(matches) == 0 {
					t.Errorf("expected request line to match, but it didn't: %s", tt.requestLine)
					return
				}
				
				query := ""
				if len(matches) > 1 {
					query = matches[1]
				}
				
				if query != tt.expectedQuery {
					t.Errorf("expected query=%q, got %q", tt.expectedQuery, query)
				}
			} else {
				if len(matches) > 0 {
					t.Errorf("expected request line NOT to match, but it did: %s", tt.requestLine)
				}
			}
		})
	}
}

func TestGetRegexEnsuresNegativeOffsetReachesParseGetParams(t *testing.T) {
	requestLine := "GET /?offset=-1 HTTP/1.1"
	matches := getRegex.FindStringSubmatch(requestLine)
	
	if len(matches) == 0 {
		t.Fatal("GET request with negative offset should be matched by getRegex")
	}
	
	query := matches[1]
	if query != "offset=-1" {
		t.Errorf("expected query='offset=-1', got %q", query)
	}
	
	params := parseGetParams(query)
	if params.offset != -1 {
		t.Errorf("expected offset=-1 after parsing, got %d", params.offset)
	}
}

func TestParseGetParamsWithNegativeLimit(t *testing.T) {
	tests := []struct {
		name          string
		query         string
		expectedLimit int
	}{
		{
			name:          "negative limit -1",
			query:         "limit=-1",
			expectedLimit: defaultLimit,
		},
		{
			name:          "negative limit -100",
			query:         "limit=-100",
			expectedLimit: defaultLimit,
		},
		{
			name:          "negative limit with offset",
			query:         "limit=-50&offset=10",
			expectedLimit: defaultLimit,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := parseGetParams(tt.query)
			if params.limit != tt.expectedLimit {
				t.Errorf("expected limit=%d, got %d", tt.expectedLimit, params.limit)
			}
		})
	}
}

func TestGetResponseStructure(t *testing.T) {
	resp := getResponse{
		json:          `{"matchCount":100}`,
		validationErr: nil,
		truncated:     false,
	}
	
	if resp.json != `{"matchCount":100}` {
		t.Errorf("unexpected json content")
	}
	if resp.validationErr != nil {
		t.Errorf("expected nil error")
	}
	if resp.truncated != false {
		t.Errorf("expected truncated=false")
	}
	
	testError := &testError{msg: "offset must be non-negative"}
	respWithErr := getResponse{
		validationErr: testError,
		truncated:     false,
	}
	
	if respWithErr.validationErr == nil {
		t.Errorf("expected non-nil error")
	}
	if respWithErr.validationErr.Error() != "offset must be non-negative" {
		t.Errorf("unexpected error message: %s", respWithErr.validationErr.Error())
	}
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
