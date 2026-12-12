package godogext

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestSplitWords(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input string
		want  []string
	}{
		"empty": {
			input: "",
			want:  nil,
		},
		"singleton article": {
			input: "A",
			want:  []string{"A"},
		},
		"protected literal and parameter": {
			input: "ThenTheAPIHasAURL",
			want:  []string{"Then", "The", "API", "Has", "A", "URL"},
		},
		"unprotected literal": {
			input: "ThenAPIHasAURL",
			want:  []string{"Then", "A", "PI", "Has", "A", "URL"},
		},
		"bare acronym": {
			input: "ThenHTTPSIsUsedToDownloadAFile",
			want:  []string{"Then", "HTTPS", "Is", "Used", "To", "Download", "A", "File"},
		},
		"label after An": {
			input: "GivenAnAPI",
			want:  []string{"Given", "An", "API"},
		},
		"label after A": {
			input: "GivenAAPI",
			want:  []string{"Given", "A", "API"},
		},
		"legacy capital case": {
			input: "ThenTheApiHasAUrl",
			want:  []string{"Then", "The", "Api", "Has", "A", "Url"},
		},
		"protected repeated A": {
			input: "ThenTheAAPIHasAURL",
			want:  []string{"Then", "The", "AAPI", "Has", "A", "URL"},
		},
		"unicode acronym": {
			input: "ThenThe\u00c4PIHasAURL",
			want:  []string{"Then", "The", "\u00c4PI", "Has", "A", "URL"},
		},
		"attached digits": {
			input: "ThenHTTP2IsReady",
			want:  []string{"Then", "HTTP2", "Is", "Ready"},
		},
		"digit suffixed label": {
			input: "GivenAURL2",
			want:  []string{"Given", "A", "URL2"},
		},
		"single letter with digit": {
			input: "ThenA2IsReady",
			want:  []string{"Then", "A2", "Is", "Ready"},
		},
		"attached underscore": {
			input: "ThenThe_API",
			want:  []string{"Then", "The_", "A", "PI"},
		},
		"adjacent acronyms": {
			input: "ThenHTTPURLIsReady",
			want:  []string{"Then", "HTTPURL", "Is", "Ready"},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			words := splitWords(tc.input)

			g := NewWithT(t)
			g.Expect(words).To(Equal(tc.want))
		})
	}
}
