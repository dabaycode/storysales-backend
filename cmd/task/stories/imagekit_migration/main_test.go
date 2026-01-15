package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReplaceURLs(t *testing.T) {
	tests := []struct {
		name     string
		raw      json.RawMessage
		from     []string
		to       string
		expected json.RawMessage
		changed  bool
	}{
		{
			name:     "No change needed",
			raw:      json.RawMessage(`{"url":"https://example.com/image.jpg"}`),
			from:     []string{"https://storysdk.s3.eu-north-1.amazonaws.com", "https://storysdk.imgix.net"},
			to:       "https://ik.imagekit.io/test",
			expected: json.RawMessage(`{"url":"https://example.com/image.jpg"}`),
			changed:  false,
		},
		{
			name:     "Change needed",
			raw:      json.RawMessage(`{"url":"https://storysdk.s3.eu-north-1.amazonaws.com/image.jpg"}`),
			from:     []string{"https://storysdk.s3.eu-north-1.amazonaws.com", "https://storysdk.imgix.net"},
			to:       "https://ik.imagekit.io/test",
			expected: json.RawMessage(`{"url":"https://ik.imagekit.io/test/image.jpg"}`),
			changed:  true,
		},
		{
			name:     "Change needed in nested structure",
			raw:      json.RawMessage(`{"data":{"url":"https://storysdk.imgix.net/image.jpg"}}`),
			from:     []string{"https://storysdk.s3.eu-north-1.amazonaws.com", "https://storysdk.imgix.net"},
			to:       "https://ik.imagekit.io/test",
			expected: json.RawMessage(`{"data":{"url":"https://ik.imagekit.io/test/image.jpg"}}`),
			changed:  true,
		},
		{
			name:     "Change needed in array",
			raw:      json.RawMessage(`[{"url":"https://storysdk.s3.eu-north-1.amazonaws.com/image1.jpg"},{"url":"https://storysdk.imgix.net/image2.jpg"}]`),
			from:     []string{"https://storysdk.s3.eu-north-1.amazonaws.com", "https://storysdk.imgix.net"},
			to:       "https://ik.imagekit.io/test",
			expected: json.RawMessage(`[{"url":"https://ik.imagekit.io/test/image1.jpg"},{"url":"https://ik.imagekit.io/test/image2.jpg"}]`),
			changed:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, changed := replaceURLs(tt.raw, tt.from, tt.to)
			assert.Equal(t, tt.expected, result)
			assert.Equal(t, tt.changed, changed)
		})
	}
}

func TestReplaceURLsInDict(t *testing.T) {
	tests := []struct {
		name           string
		inputDict      map[string]string
		from           []string
		to             string
		expectedDict   map[string]string
		expectedChange bool
	}{
		{
			name: "Replace S3 URLs",
			inputDict: map[string]string{
				"image": "https://storysdk.s3.eu-north-1.amazonaws.com/image.jpg",
				"logo":  "https://example.com/logo.png",
			},
			from: []string{"https://storysdk.s3.eu-north-1.amazonaws.com"},
			to:   "https://ik.imagekit.io/test123",
			expectedDict: map[string]string{
				"image": "https://ik.imagekit.io/test123/image.jpg",
				"logo":  "https://example.com/logo.png",
			},
			expectedChange: true,
		},
		{
			name: "Replace multiple URLs",
			inputDict: map[string]string{
				"image1": "https://d1si975cjir3p3.cloudfront.net/66e596fac377ffb241cf3e0e/1728414012387U7ZaEuavPLQx43W35TYlO.jpeg",
				"image2": "https://storysdk.imgix.net/image2.jpg",
				"other":  "https://example.com/other.png",
			},
			from: []string{
				"https://storysdk.s3.eu-north-1.amazonaws.com",
				"https://storysdk.imgix.net",
				"https://d1si975cjir3p3.cloudfront.net",
			},
			to: "https://ik.imagekit.io/test123",
			expectedDict: map[string]string{
				"image1": "https://ik.imagekit.io/test123/66e596fac377ffb241cf3e0e/1728414012387U7ZaEuavPLQx43W35TYlO.jpeg",
				"image2": "https://ik.imagekit.io/test123/image2.jpg",
				"other":  "https://example.com/other.png",
			},
			expectedChange: true,
		},
		{
			name: "No URLs to replace",
			inputDict: map[string]string{
				"image": "https://example.com/image.jpg",
				"logo":  "https://anothersite.com/logo.png",
			},
			from: []string{"https://storysdk.s3.eu-north-1.amazonaws.com"},
			to:   "https://ik.imagekit.io/test123",
			expectedDict: map[string]string{
				"image": "https://example.com/image.jpg",
				"logo":  "https://anothersite.com/logo.png",
			},
			expectedChange: false,
		},
		{
			name:           "Empty dictionary",
			inputDict:      map[string]string{},
			from:           []string{"https://storysdk.s3.eu-north-1.amazonaws.com"},
			to:             "https://ik.imagekit.io/test123",
			expectedDict:   map[string]string{},
			expectedChange: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resultDict, changed := replaceURLsInDict(tt.inputDict, tt.from, tt.to)

			if changed != tt.expectedChange {
				t.Errorf("replaceURLsInDict() changed = %v, want %v", changed, tt.expectedChange)
			}

			if len(resultDict) != len(tt.expectedDict) {
				t.Errorf("replaceURLsInDict() returned dict with length %d, want %d", len(resultDict), len(tt.expectedDict))
			}

			for key, expectedValue := range tt.expectedDict {
				if resultDict[key] != expectedValue {
					t.Errorf("replaceURLsInDict() for key %s = %v, want %v", key, resultDict[key], expectedValue)
				}
			}
		})
	}
}
