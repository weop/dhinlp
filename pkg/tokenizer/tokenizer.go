package tokenizer

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	dhivehiNumericRegex = regexp.MustCompile(`[^\x{0780}-\x{07B1}0-9]+`)
	punctuationRegex    = regexp.MustCompile(`[.(),'"?؟:;،]+`)
	sentenceEndRegex    = regexp.MustCompile(`[.؟!]+`)
)

type Options struct {
	RemovePunctuation        bool
	RemoveNonDhivehiNumeric bool
	PreserveWhitespace       bool
}

type Tokenizer struct{}

func New() *Tokenizer {
	return &Tokenizer{}
}

func (t *Tokenizer) TokenizeSentences(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return []string{}
	}
	
	parts := sentenceEndRegex.Split(text, -1)
	result := make([]string, 0, len(parts))
	
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	
	return result
}

func (t *Tokenizer) TokenizeWords(text string, options Options) []string {
	sentences := t.TokenizeSentences(text)
	tokens := make([]string, 0)
	
	for _, sentence := range sentences {
		words := strings.Fields(sentence)
		
		for _, word := range words {
			token := word
			
			if options.RemoveNonDhivehiNumeric {
				token = dhivehiNumericRegex.ReplaceAllString(token, "")
			} else if options.RemovePunctuation {
				token = punctuationRegex.ReplaceAllString(token, "")
			}
			
			if token != "" {
				tokens = append(tokens, token)
			}
		}
	}
	
	return tokens
}

func (t *Tokenizer) TokenizeWordsSimple(text string) []string {
	return t.TokenizeWords(text, Options{})
}

func IsDhivehiChar(r rune) bool {
	return r >= 0x0780 && r <= 0x07B1
}

func IsValidDhivehiWord(word string) bool {
	for _, r := range word {
		if !IsDhivehiChar(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func FilterDhivehiText(text string) string {
	var result strings.Builder
	
	for _, r := range text {
		if IsDhivehiChar(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			result.WriteRune(r)
		}
	}
	
	return result.String()
}