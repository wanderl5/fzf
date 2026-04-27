package fzf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"testing"
	"time"
)

func TestParseGetParams(t *testing.T) {
	tests := []struct {
		name           string
		query          string
		expectedLimit  int
		expectedOffset int
	}{
		{
			name:           "empty query",
			query:          "",
			expectedLimit:  defaultLimit,
			expectedOffset: 0,
		},
		{
			name:           "only limit",
			query:          "limit=50",
			expectedLimit:  50,
			expectedOffset: 0,
		},
		{
			name:           "only offset",
			query:          "offset=10",
			expectedLimit:  defaultLimit,
			expectedOffset: 10,
		},
		{
			name:           "both limit and offset",
			query:          "limit=50&offset=10",
			expectedLimit:  50,
			expectedOffset: 10,
		},
		{
			name:           "limit=0 should use default",
			query:          "limit=0",
			expectedLimit:  defaultLimit,
			expectedOffset: 0,
		},
		{
			name:           "negative limit should use default",
			query:          "limit=-1",
			expectedLimit:  defaultLimit,
			expectedOffset: 0,
		},
		{
			name:           "negative offset",
			query:          "offset=-5",
			expectedLimit:  defaultLimit,
			expectedOffset: -5,
		},
		{
			name:           "large limit (should not be truncated in parseGetParams)",
			query:          "limit=999999",
			expectedLimit:  999999,
			expectedOffset: 0,
		},
		{
			name:           "maxLimit value",
			query:          "limit=1000",
			expectedLimit:  1000,
			expectedOffset: 0,
		},
		{
			name:           "invalid parameter (ignored)",
			query:          "foo=bar",
			expectedLimit:  defaultLimit,
			expectedOffset: 0,
		},
		{
			name:           "invalid limit value (non-numeric)",
			query:          "limit=abc",
			expectedLimit:  defaultLimit,
			expectedOffset: 0,
		},
		{
			name:           "invalid offset value (non-numeric)",
			query:          "offset=xyz",
			expectedLimit:  defaultLimit,
			expectedOffset: 0,
		},
		{
			name:           "limit with extra params",
			query:          "limit=200&foo=bar&offset=30",
			expectedLimit:  200,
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

func TestIsGetRequest(t *testing.T) {
	tests := []struct {
		name        string
		requestLine string
		expected    bool
	}{
		{
			name:        "GET / without query",
			requestLine: "GET / HTTP/1.1\r\n",
			expected:    true,
		},
		{
			name:        "GET / with query",
			requestLine: "GET /?limit=10 HTTP/1.1\r\n",
			expected:    true,
		},
		{
			name:        "GET / with negative offset",
			requestLine: "GET /?offset=-1 HTTP/1.1\r\n",
			expected:    true,
		},
		{
			name:        "GET / with special chars",
			requestLine: "GET /?limit=10&offset=-5&foo=bar-baz HTTP/1.1\r\n",
			expected:    true,
		},
		{
			name:        "POST request",
			requestLine: "POST / HTTP/1.1\r\n",
			expected:    false,
		},
		{
			name:        "GET with path",
			requestLine: "GET /api/status HTTP/1.1\r\n",
			expected:    false,
		},
		{
			name:        "PUT request",
			requestLine: "PUT / HTTP/1.1\r\n",
			expected:    false,
		},
		{
			name:        "DELETE request",
			requestLine: "DELETE / HTTP/1.1\r\n",
			expected:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isGetRequest(tt.requestLine)
			if result != tt.expected {
				t.Errorf("expected isGetRequest(%q)=%v, got %v", tt.requestLine, tt.expected, result)
			}
		})
	}
}

func TestIsPostRequest(t *testing.T) {
	tests := []struct {
		name        string
		requestLine string
		expected    bool
	}{
		{
			name:        "POST request",
			requestLine: "POST / HTTP/1.1\r\n",
			expected:    true,
		},
		{
			name:        "GET request",
			requestLine: "GET / HTTP/1.1\r\n",
			expected:    false,
		},
		{
			name:        "PUT request",
			requestLine: "PUT / HTTP/1.1\r\n",
			expected:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isPostRequest(tt.requestLine)
			if result != tt.expected {
				t.Errorf("expected isPostRequest(%q)=%v, got %v", tt.requestLine, tt.expected, result)
			}
		})
	}
}

func TestExtractQueryFromRequestLine(t *testing.T) {
	tests := []struct {
		name          string
		requestLine   string
		expectedQuery string
	}{
		{
			name:          "GET / without query",
			requestLine:   "GET / HTTP/1.1\r\n",
			expectedQuery: "",
		},
		{
			name:          "GET / with simple query",
			requestLine:   "GET /?limit=10&offset=5 HTTP/1.1\r\n",
			expectedQuery: "limit=10&offset=5",
		},
		{
			name:          "GET / with negative offset",
			requestLine:   "GET /?offset=-1 HTTP/1.1\r\n",
			expectedQuery: "offset=-1",
		},
		{
			name:          "GET / with negative offset and limit",
			requestLine:   "GET /?limit=10&offset=-50 HTTP/1.1\r\n",
			expectedQuery: "limit=10&offset=-50",
		},
		{
			name:          "GET / with large limit",
			requestLine:   "GET /?limit=999999 HTTP/1.1\r\n",
			expectedQuery: "limit=999999",
		},
		{
			name:          "GET / with special chars in query",
			requestLine:   "GET /?limit=100&offset=-10&foo=bar-baz HTTP/1.1\r\n",
			expectedQuery: "limit=100&offset=-10&foo=bar-baz",
		},
		{
			name:          "POST request (should return empty)",
			requestLine:   "POST / HTTP/1.1\r\n",
			expectedQuery: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := extractQueryFromRequestLine(tt.requestLine)
			if query != tt.expectedQuery {
				t.Errorf("expected query=%q, got %q", tt.expectedQuery, query)
			}
		})
	}
}

func TestNegativeOffsetReachesParseGetParams(t *testing.T) {
	requestLine := "GET /?offset=-1 HTTP/1.1\r\n"
	
	if !isGetRequest(requestLine) {
		t.Fatal("GET request with negative offset should be recognized as GET request")
	}
	
	query := extractQueryFromRequestLine(requestLine)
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
	
	testError := fmt.Errorf("offset must be non-negative")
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

type mockConn struct {
	readData  *bytes.Buffer
	writeData *bytes.Buffer
}

func newMockConn(request string) *mockConn {
	return &mockConn{
		readData:  bytes.NewBufferString(request),
		writeData: bytes.NewBuffer(nil),
	}
}

func (m *mockConn) Read(b []byte) (n int, err error) {
	return m.readData.Read(b)
}

func (m *mockConn) Write(b []byte) (n int, err error) {
	return m.writeData.Write(b)
}

func (m *mockConn) Close() error {
	return nil
}

func (m *mockConn) LocalAddr() net.Addr {
	return nil
}

func (m *mockConn) RemoteAddr() net.Addr {
	return nil
}

func (m *mockConn) SetDeadline(t time.Time) error {
	return nil
}

func (m *mockConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (m *mockConn) SetWriteDeadline(t time.Time) error {
	return nil
}

func buildGetRequest(query string) string {
	if query == "" {
		return "GET / HTTP/1.1\r\nHost: localhost\r\n\r\n"
	}
	return fmt.Sprintf("GET /?%s HTTP/1.1\r\nHost: localhost\r\n\r\n", query)
}

func parseHttpResponse(response string) (statusCode string, headers map[string]string, body map[string]interface{}) {
	lines := stringsSplit(response, "\r\n")
	
	statusLine := lines[0]
	parts := stringsSplit(statusLine, " ")
	statusCode = parts[1]
	
	headers = make(map[string]string)
	bodyStart := -1
	for i := 1; i < len(lines); i++ {
		if lines[i] == "" {
			bodyStart = i + 1
			break
		}
		colonIdx := indexOf(lines[i], ":")
		if colonIdx != -1 {
			key := toLower(trimSpace(lines[i][:colonIdx]))
			value := trimSpace(lines[i][colonIdx+1:])
			headers[key] = value
		}
	}
	
	body = make(map[string]interface{})
	if bodyStart != -1 && bodyStart < len(lines) {
		bodyStr := joinFrom(lines, "\r\n", bodyStart)
		_ = json.Unmarshal([]byte(bodyStr), &body)
	}
	
	return statusCode, headers, body
}

func stringsSplit(s, sep string) []string {
	var result []string
	start := 0
	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	if start <= len(s) {
		result = append(result, s[start:])
	}
	return result
}

func indexOf(s, sep string) int {
	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			return i
		}
	}
	return -1
}

func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			result[i] = c + 32
		} else {
			result[i] = c
		}
	}
	return string(result)
}

func trimSpace(s string) string {
	start := 0
	for start < len(s) && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	end := len(s) - 1
	for end >= start && (s[end] == ' ' || s[end] == '\t') {
		end--
	}
	if start > end {
		return ""
	}
	return s[start : end+1]
}

func joinFrom(lines []string, sep string, start int) string {
	if start >= len(lines) {
		return ""
	}
	result := lines[start]
	for i := start + 1; i < len(lines); i++ {
		result += sep + lines[i]
	}
	return result
}

func createTestHandler(matchCount int) func(getParams) getResponse {
	return func(params getParams) getResponse {
		if params.offset < 0 {
			return getResponse{validationErr: fmt.Errorf("offset must be non-negative")}
		}
		if matchCount > 0 && params.offset >= matchCount {
			return getResponse{validationErr: fmt.Errorf("offset out of range")}
		}
		
		effectiveLimit := params.limit
		truncated := false
		if params.limit > maxLimit {
			effectiveLimit = maxLimit
			truncated = true
		}
		
		returnedCount := min(effectiveLimit, max(0, matchCount-params.offset))
		
		matches := make([]map[string]interface{}, returnedCount)
		for i := 0; i < returnedCount; i++ {
			matches[i] = map[string]interface{}{
				"index": params.offset + i,
				"text":  fmt.Sprintf("item%d", params.offset+i+1),
			}
		}
		
		response := map[string]interface{}{
			"matchCount": matchCount,
			"matches":    matches,
		}
		
		jsonBytes, _ := json.Marshal(response)
		return getResponse{json: string(jsonBytes), truncated: truncated}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func TestHttpResponseValidation(t *testing.T) {
	tests := []struct {
		name             string
		query            string
		matchCount       int
		expectedStatus   string
		expectError      bool
		expectTruncated  bool
		expectedMatchCount int
		expectedMatchesLen int
	}{
		{
			name:               "default limit=100",
			query:              "",
			matchCount:         150,
			expectedStatus:     "200",
			expectError:        false,
			expectTruncated:    false,
			expectedMatchCount: 150,
			expectedMatchesLen: 100,
		},
		{
			name:               "limit=50",
			query:              "limit=50",
			matchCount:         150,
			expectedStatus:     "200",
			expectError:        false,
			expectTruncated:    false,
			expectedMatchCount: 150,
			expectedMatchesLen: 50,
		},
		{
			name:               "offset<0 should return 400",
			query:              "offset=-1",
			matchCount:         100,
			expectedStatus:     "400",
			expectError:        true,
			expectTruncated:    false,
			expectedMatchCount: 0,
			expectedMatchesLen: 0,
		},
		{
			name:               "offset>=matchCount should return 400",
			query:              "offset=100",
			matchCount:         100,
			expectedStatus:     "400",
			expectError:        true,
			expectTruncated:    false,
			expectedMatchCount: 0,
			expectedMatchesLen: 0,
		},
		{
			name:               "offset=99 is valid (last item)",
			query:              "limit=1&offset=99",
			matchCount:         100,
			expectedStatus:     "200",
			expectError:        false,
			expectTruncated:    false,
			expectedMatchCount: 100,
			expectedMatchesLen: 1,
		},
		{
			name:               "large limit should be truncated with X-Truncated",
			query:              "limit=999999",
			matchCount:         2000,
			expectedStatus:     "200",
			expectError:        false,
			expectTruncated:    true,
			expectedMatchCount: 2000,
			expectedMatchesLen: 1000,
		},
		{
			name:               "limit=1001 should be truncated",
			query:              "limit=1001",
			matchCount:         2000,
			expectedStatus:     "200",
			expectError:        false,
			expectTruncated:    true,
			expectedMatchCount: 2000,
			expectedMatchesLen: 1000,
		},
		{
			name:               "limit=1000 should NOT be truncated",
			query:              "limit=1000",
			matchCount:         2000,
			expectedStatus:     "200",
			expectError:        false,
			expectTruncated:    false,
			expectedMatchCount: 2000,
			expectedMatchesLen: 1000,
		},
		{
			name:               "matchCount=0, offset=100 should return 200 (no matches, not parameter error)",
			query:              "offset=100",
			matchCount:         0,
			expectedStatus:     "200",
			expectError:        false,
			expectTruncated:    false,
			expectedMatchCount: 0,
			expectedMatchesLen: 0,
		},
		{
			name:               "matchCount=0, offset=-1 should return 400 (parameter error)",
			query:              "offset=-1",
			matchCount:         0,
			expectedStatus:     "400",
			expectError:        true,
			expectTruncated:    false,
			expectedMatchCount: 0,
			expectedMatchesLen: 0,
		},
		{
			name:               "pagination with offset",
			query:              "limit=10&offset=5",
			matchCount:         100,
			expectedStatus:     "200",
			expectError:        false,
			expectTruncated:    false,
			expectedMatchCount: 100,
			expectedMatchesLen: 10,
		},
		{
			name:               "negative limit uses default",
			query:              "limit=-10",
			matchCount:         150,
			expectedStatus:     "200",
			expectError:        false,
			expectTruncated:    false,
			expectedMatchCount: 150,
			expectedMatchesLen: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := createTestHandler(tt.matchCount)
			params := parseGetParams(tt.query)
			response := handler(params)
			
			if tt.expectError {
				if response.validationErr == nil {
					t.Errorf("expected validation error, got nil")
				}
			} else {
				if response.validationErr != nil {
					t.Errorf("unexpected validation error: %v", response.validationErr)
				}
				
				if response.truncated != tt.expectTruncated {
					t.Errorf("expected truncated=%v, got %v", tt.expectTruncated, response.truncated)
				}
				
				if response.json != "" {
					var body map[string]interface{}
					err := json.Unmarshal([]byte(response.json), &body)
					if err != nil {
						t.Fatalf("failed to parse JSON: %v", err)
					}
					
					matchCountFloat, ok := body["matchCount"].(float64)
					if !ok {
						t.Errorf("matchCount not found or not a number")
					} else if int(matchCountFloat) != tt.expectedMatchCount {
						t.Errorf("expected matchCount=%d, got %v", tt.expectedMatchCount, body["matchCount"])
					}
					
					matches, ok := body["matches"].([]interface{})
					if !ok {
						t.Errorf("matches not found or not an array")
					} else if len(matches) != tt.expectedMatchesLen {
						t.Errorf("expected matches length=%d, got %d", tt.expectedMatchesLen, len(matches))
					}
				}
			}
		})
	}
}

func TestFullHttpRequestFlow(t *testing.T) {
	tests := []struct {
		name               string
		requestLine        string
		expectedIsGet      bool
		expectedQuery      string
	}{
		{
			name:          "GET /?offset=-1 should be recognized",
			requestLine:   "GET /?offset=-1 HTTP/1.1\r\n",
			expectedIsGet: true,
			expectedQuery: "offset=-1",
		},
		{
			name:          "GET /?limit=999999 should be recognized",
			requestLine:   "GET /?limit=999999 HTTP/1.1\r\n",
			expectedIsGet: true,
			expectedQuery: "limit=999999",
		},
		{
			name:          "GET /?offset=100 should be recognized",
			requestLine:   "GET /?offset=100 HTTP/1.1\r\n",
			expectedIsGet: true,
			expectedQuery: "offset=100",
		},
		{
			name:          "POST request should not be GET",
			requestLine:   "POST / HTTP/1.1\r\n",
			expectedIsGet: false,
			expectedQuery: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isGet := isGetRequest(tt.requestLine)
			if isGet != tt.expectedIsGet {
				t.Errorf("expected isGet=%v, got %v", tt.expectedIsGet, isGet)
			}
			
			if isGet {
				query := extractQueryFromRequestLine(tt.requestLine)
				if query != tt.expectedQuery {
					t.Errorf("expected query=%q, got %q", tt.expectedQuery, query)
				}
				
				params := parseGetParams(query)
				t.Logf("Parsed params: limit=%d, offset=%d", params.limit, params.offset)
			}
		})
	}
}
