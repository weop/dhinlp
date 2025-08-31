package stemmer

import (
	"reflect"
	"testing"
)

func TestStem(t *testing.T) {
	stemmer := New()
	
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "remove kan suffix",
			input:    "ކަމެއްކަން",
			expected: "ކަމެއް",
		},
		{
			name:     "remove in suffix",
			input:    "ދަނީއިން",
			expected: "ދަނީ",
		},
		{
			name:     "remove tash suffix",
			input:    "ފަރާތަށް",
			expected: "ފަރާތް",
		},
		{
			name:     "remove plural takeh",
			input:    "ކުޑަކުޑިންތަކެއް",
			expected: "ކުޑަކުޑިން",
		},
		{
			name:     "remove possessive ge",
			input:    "ބަޔަކުގެ",
			expected: "ބަޔަކު",
		},
		{
			name:     "remove ku suffix",
			input:    "ކުއްޖަކު",
			expected: "ކުއްޖަ",
		},
		{
			name:     "empty input",
			input:    "",
			expected: "",
		},
		{
			name:     "whitespace only",
			input:    "   ",
			expected: "",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := stemmer.Stem(tt.input)
			if result != tt.expected {
				t.Errorf("Stem(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestStemBatch(t *testing.T) {
	stemmer := New()
	
	input := []string{"ކަމެއްކަން", "ދަނީއިން", "ކުއްޖަކު"}
	expected := []string{"ކަމެއް", "ދަނީ", "ކުއްޖަ"}
	
	result := stemmer.StemBatch(input)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("StemBatch() = %v, want %v", result, expected)
	}
}

func BenchmarkStem(b *testing.B) {
	stemmer := New()
	word := "ކަމެއްކަން"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stemmer.Stem(word)
	}
}

func BenchmarkStemBatch(b *testing.B) {
	stemmer := New()
	words := []string{"ކަމެއްކަން", "ދަނީއިން", "ފަރާތަށް", "ކުޑަކުޑިންތަކެއް", "ބަޔަކުގެ"}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stemmer.StemBatch(words)
	}
}