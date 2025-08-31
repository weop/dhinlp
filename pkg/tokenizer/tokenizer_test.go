package tokenizer

import (
	"reflect"
	"testing"
)

func TestTokenizeSentences(t *testing.T) {
	tokenizer := New()
	
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "simple sentences",
			input:    "ބުނެފަ އެވެ. އިތުރަށް ހާމައެއް ނުކުރެ އެވެ",
			expected: []string{"ބުނެފަ އެވެ", "އިތުރަށް ހާމައެއް ނުކުރެ އެވެ"},
		},
		{
			name:     "single sentence",
			input:    "ބުނެފަ އެވެ",
			expected: []string{"ބުނެފަ އެވެ"},
		},
		{
			name:     "empty input",
			input:    "",
			expected: []string{},
		},
		{
			name:     "sentence with extra spaces",
			input:    "  ބުނެފަ އެވެ  .  އިތުރަށް ހާމައެއް  ",
			expected: []string{"ބުނެފަ އެވެ", "އިތުރަށް ހާމައެއް"},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tokenizer.TokenizeSentences(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("TokenizeSentences() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestTokenizeWords(t *testing.T) {
	tokenizer := New()
	
	tests := []struct {
		name     string
		input    string
		options  Options
		expected []string
	}{
		{
			name:     "basic tokenization",
			input:    "ބުނެފަ އެވެ. އިތުރަށް ހާމައެއް ނުކުރެ އެވެ",
			options:  Options{},
			expected: []string{"ބުނެފަ", "އެވެ", "އިތުރަށް", "ހާމައެއް", "ނުކުރެ", "އެވެ"},
		},
		{
			name:     "remove punctuation",
			input:    "މާފަ ބުނެފަ އެވެ. އިތުރު 112 ހާމައެއް، ނުކުރެ؟? އެވެ.",
			options:  Options{RemovePunctuation: true},
			expected: []string{"މާފަ", "ބުނެފަ", "އެވެ", "އިތުރު", "112", "ހާމައެއް", "ނުކުރެ", "އެވެ"},
		},
		{
			name:     "remove non-dhivehi numeric",
			input:    "އިތުlރު ހާމައެއް test 112 ނުކުރެ? އެވެ",
			options:  Options{RemoveNonDhivehiNumeric: true},
			expected: []string{"އިތުރު", "ހާމައެއް", "112", "ނުކުރެ", "އެވެ"},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tokenizer.TokenizeWords(tt.input, tt.options)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("TokenizeWords() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestIsDhivehiChar(t *testing.T) {
	tests := []struct {
		char     rune
		expected bool
	}{
		{'ހ', true},   // Dhivehi character
		{'ށ', true},   // Dhivehi character
		{'ޅ', true},   // Dhivehi character
		{'a', false},  // English character
		{'1', false},  // Number (not Dhivehi char but valid in text)
		{'!', false},  // Punctuation
	}
	
	for _, tt := range tests {
		t.Run(string(tt.char), func(t *testing.T) {
			result := IsDhivehiChar(tt.char)
			if result != tt.expected {
				t.Errorf("IsDhivehiChar(%c) = %v, want %v", tt.char, result, tt.expected)
			}
		})
	}
}

func BenchmarkTokenizeWords(b *testing.B) {
	tokenizer := New()
	text := "ބުނެފަ އެވެ. އިތުރަށް ހާމައެއް ނުކުރެ އެވެ. މިއީ ދިވެހި ބަހެކެވެ."
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tokenizer.TokenizeWords(text, Options{})
	}
}