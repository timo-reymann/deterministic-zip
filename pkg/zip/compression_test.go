package zip

import (
	"archive/zip"
	"testing"
)

func TestGetCompressionLevel(t *testing.T) {
	testCases := []struct {
		level       int
		expected    int
		expectedErr error
	}{
		{
			level:    0,
			expected: 0,
		},
		{
			level:    1,
			expected: 1,
		},
		{
			level:    9,
			expected: 9,
		},
		{
			level:       -1,
			expected:    0,
			expectedErr: ErrInvalidCompressionLevel,
		},
		{
			level:       10,
			expected:    0,
			expectedErr: ErrInvalidCompressionLevel,
		},
	}

	for _, tc := range testCases {
		l, err := GetCompressionLevel(tc.level)
		if err != tc.expectedErr {
			t.Fatalf("Expected error %v, but got %v for input %d", tc.expectedErr, err, tc.level)
		}
		if l != tc.expected {
			t.Fatalf("Expected level %d, but got %d for input %d", tc.expected, l, tc.level)
		}
	}
}

func TestGetCompressionMethod(t *testing.T) {
	testCases := []struct {
		method         string
		expectedMethod uint16
	}{
		{
			method:         Store,
			expectedMethod: zip.Store,
		},
		{
			method:         Deflate,
			expectedMethod: zip.Deflate,
		},
		{
			method:         "invalid",
			expectedMethod: 0,
		},
	}

	for _, tc := range testCases {
		m, _ := GetCompressionMethod(tc.method)
		if m != tc.expectedMethod {
			t.Fatalf("Expected method %d, but got %d for input %s", tc.expectedMethod, m, tc.method)
		}
	}
}
