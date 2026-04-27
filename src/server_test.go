package fzf

import (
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
