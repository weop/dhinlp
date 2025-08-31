package stopwords

import (
	"strings"
)

type StopWords struct {
	words map[string]bool
}

func New() *StopWords {
	return &StopWords{
		words: getDefaultStopWords(),
	}
}

func NewWithCustomList(customWords []string) *StopWords {
	words := make(map[string]bool)
	for _, word := range customWords {
		words[strings.ToLower(strings.TrimSpace(word))] = true
	}
	return &StopWords{words: words}
}

func (sw *StopWords) IsStopWord(word string) bool {
	return sw.words[strings.ToLower(strings.TrimSpace(word))]
}

func (sw *StopWords) FilterStopWords(words []string) []string {
	result := make([]string, 0, len(words))
	for _, word := range words {
		if !sw.IsStopWord(word) {
			result = append(result, word)
		}
	}
	return result
}

func (sw *StopWords) AddStopWord(word string) {
	sw.words[strings.ToLower(strings.TrimSpace(word))] = true
}

func (sw *StopWords) RemoveStopWord(word string) {
	delete(sw.words, strings.ToLower(strings.TrimSpace(word)))
}

func (sw *StopWords) GetStopWords() []string {
	words := make([]string, 0, len(sw.words))
	for word := range sw.words {
		words = append(words, word)
	}
	return words
}

func getDefaultStopWords() map[string]bool {
	stopWordsList := []string{
		"އަދި", "އެއީ", "އެއް", "އެކަން", "އެކީ", "އެމީހުން", "އެމީހާ", "އެމީހެއް",
		"އެމީހަކު", "އެވެ", "އެހެންކަމުން", "އެހެންނަމަވެސް", "އެހެންވީމާ", "އޭގެ",
		"އޮތް", "އޮތީ", "އޮވެ", "އާއި", "އާދަޔާ", "އީ", "އުޅުމާ", "އުޅެން",
		"ކަމަކު", "ކަމާ", "ކަމުގައި", "ކަމެއް", "ކަމެއްކަން", "ކަންކަން", "ކުރާ",
		"ކުރެ", "ކުރެން", "ކުރި", "ކުރުމަށް", "ކުރުމާ", "ކުރުމުގެ", "ކުރެވެ",
		"ގައި", "ގެ", "ފަދަ", "ފަދައިން", "ނަމަވެސް", "ނުވަތަ", "ނެތް",
		"ނޫން", "ނޫނިއްސާ", "ތަކެއް", "ތަކުގެ", "ތިބި", "ތިން", "ދެން",
		"ވަކި", "ވަނަ", "ވަނީ", "ވެއްޖެ", "ވެސް", "ވީ", "ވީމާ", "ހަމައެކަނި",
		"ހުރި", "ހުރެ", "ހުރުން", "ހެން", "ހޯއްދަވާ", "މި", "މީ", "މިހެން",
		"މިހިރު", "މިއީ", "އަދި", "މަތީގައި", "މާ", "މީގެ", "މީހުން", "މީހާ",
		"މެއް", "މެދު", "މެދުގައި", "ރަށް", "ރަށުން", "ރަށަށް", "އަލް", "އެ",
		"އި", "އު", "ޒަމާން", "ޒަމާނު", "ސަބަބުން", "ހަމަ", "ހަމަހަމައަށް",
		"ދާން", "ދެވެން", "ދެވޭ", "ދެއްކުން", "ބަދަލުގައި", "ބަދަލުގެ",
		"ބަޔަކު", "ބަޔެއް", "ބޭރުން", "ބޭރުއްސުރެ", "ބައެއް", "ބައިތަކުގެ",
		"އެތަކެއް", "އެތަކުން", "އެތަކުގެ", "އެތަނުން", "އެތާ", "އެތި",
		"ތަނަކަށް", "ތަނެއްގަ", "ތަނުގެ", "ތަނުން", "ތާވަލް",
	}
	
	words := make(map[string]bool)
	for _, word := range stopWordsList {
		words[strings.ToLower(word)] = true
	}
	
	return words
}