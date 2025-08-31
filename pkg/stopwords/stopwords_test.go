package stopwords

import (
	"reflect"
	"sort"
	"testing"
)

func TestIsStopWord(t *testing.T) {
	sw := New()
	
	tests := []struct {
		name     string
		word     string
		expected bool
	}{
		{
			name:     "common stopword",
			word:     "އަދި",
			expected: true,
		},
		{
			name:     "case insensitive",
			word:     "އަދި",
			expected: true,
		},
		{
			name:     "not a stopword",
			word:     "ކުއްޖަކު",
			expected: false,
		},
		{
			name:     "empty string",
			word:     "",
			expected: false,
		},
		{
			name:     "whitespace only",
			word:     "   ",
			expected: false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sw.IsStopWord(tt.word)
			if result != tt.expected {
				t.Errorf("IsStopWord(%q) = %v, want %v", tt.word, result, tt.expected)
			}
		})
	}
}

func TestFilterStopWords(t *testing.T) {
	sw := New()
	
	input := []string{"މި", "ކުއްޖަކު", "އަދި", "އަންހެންކުއްޖަކު", "ވެސް", "ފިރިހެންކުއްޖަކު"}
	expected := []string{"ކުއްޖަކު", "އަންހެންކުއްޖަކު", "ފިރިހެންކުއްޖަކު"}
	
	result := sw.FilterStopWords(input)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("FilterStopWords() = %v, want %v", result, expected)
	}
}

func TestCustomStopWords(t *testing.T) {
	customWords := []string{"ކުއްޖަކު", "އަންހެންކުއްޖަކު"}
	sw := NewWithCustomList(customWords)
	
	if !sw.IsStopWord("ކުއްޖަކު") {
		t.Error("Custom stopword not recognized")
	}
	
	if sw.IsStopWord("އަދި") {
		t.Error("Default stopword should not be in custom list")
	}
}

func TestAddRemoveStopWord(t *testing.T) {
	sw := New()
	
	newWord := "ނުވާ"
	sw.AddStopWord(newWord)
	
	if !sw.IsStopWord(newWord) {
		t.Error("Added stopword not recognized")
	}
	
	sw.RemoveStopWord(newWord)
	
	if sw.IsStopWord(newWord) {
		t.Error("Removed stopword still recognized")
	}
}

func TestGetStopWords(t *testing.T) {
	sw := New()
	words := sw.GetStopWords()
	
	if len(words) == 0 {
		t.Error("No stopwords returned")
	}
	
	// Check for a few known stopwords
	sort.Strings(words)
	found := false
	for _, word := range words {
		if word == "އަދި" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected stopword 'އަދި' not found in list")
	}
}

func BenchmarkIsStopWord(b *testing.B) {
	sw := New()
	word := "އަދި"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sw.IsStopWord(word)
	}
}

func BenchmarkFilterStopWords(b *testing.B) {
	sw := New()
	words := []string{"މި", "ކުއްޖަކު", "އަދި", "އަންހެންކުއްޖަކު", "ވެސް", "ފިރިހެންކުއްޖަކު"}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sw.FilterStopWords(words)
	}
}