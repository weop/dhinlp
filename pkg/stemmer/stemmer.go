package stemmer

import (
	"regexp"
	"strings"
)

type Rule struct {
	Pattern     *regexp.Regexp
	Replacement string
	Description string
}

type Stemmer struct {
	rules []Rule
}

func New() *Stemmer {
	return &Stemmer{
		rules: getDefaultRules(),
	}
}

func (s *Stemmer) Stem(word string) string {
	word = strings.TrimSpace(word)
	if word == "" {
		return word
	}
	
	stemmed := word
	for _, rule := range s.rules {
		if rule.Pattern.MatchString(stemmed) {
			stemmed = rule.Pattern.ReplaceAllString(stemmed, rule.Replacement)
			break
		}
	}
	
	return stemmed
}

func (s *Stemmer) StemBatch(words []string) []string {
	result := make([]string, len(words))
	for i, word := range words {
		result[i] = s.Stem(word)
	}
	return result
}

func getDefaultRules() []Rule {
	rules := []Rule{
		{
			Pattern:     regexp.MustCompile(`ތަކެއް$`),
			Replacement: "",
			Description: "Remove suffix ތަކެއް (plural)",
		},
		{
			Pattern:     regexp.MustCompile(`ތަކަކު$`),
			Replacement: "",
			Description: "Remove suffix ތަކަކު (plural)",
		},
		{
			Pattern:     regexp.MustCompile(`ކަން$`),
			Replacement: "",
			Description: "Remove suffix ކަން",
		},
		{
			Pattern:     regexp.MustCompile(`ތަށް$`),
			Replacement: "ތް",
			Description: "Remove suffix ތަށް",
		},
		{
			Pattern:     regexp.MustCompile(`އަށް$`),
			Replacement: "",
			Description: "Remove suffix އަށް",
		},
		{
			Pattern:     regexp.MustCompile(`އިން$`),
			Replacement: "",
			Description: "Remove suffix އިން",
		},
		{
			Pattern:     regexp.MustCompile(`ވަނަ$`),
			Replacement: "",
			Description: "Remove suffix ވަނަ (ordinal)",
		},
		{
			Pattern:     regexp.MustCompile(`ގެ$`),
			Replacement: "",
			Description: "Remove suffix ގެ (possessive)",
		},
		{
			Pattern:     regexp.MustCompile(`އެއް$`),
			Replacement: "",
			Description: "Remove suffix އެއް",
		},
		{
			Pattern:     regexp.MustCompile(`ކު$`),
			Replacement: "",
			Description: "Remove suffix ކު",
		},
		{
			Pattern:     regexp.MustCompile(`ން$`),
			Replacement: "",
			Description: "Remove suffix ން",
		},
	}
	
	return rules
}