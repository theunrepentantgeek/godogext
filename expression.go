package godogext

import (
	"reflect"
	"regexp"
	"strings"
	"unicode"

	"github.com/rotisserie/eris"
)

func stepWords(name string) ([]string, bool) {
	words := splitWords(name)
	if len(words) == 0 {
		return nil, false
	}

	switch words[0] {
	case "Given", "When", "Then":
		return words, true
	default:
		return nil, false
	}
}

func splitWords(name string) []string {
	runes := []rune(name)

	var words []string

	start := 0

	for i := 1; i < len(runes); i++ {
		nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
		if unicode.IsUpper(runes[i]) && (!unicode.IsUpper(runes[i-1]) || nextLower) {
			words = append(words, string(runes[start:i]))
			start = i
		}
	}

	if start < len(runes) {
		words = append(words, string(runes[start:]))
	}

	return words
}

func splitArticles(words []string) []string {
	var result []string

	for _, word := range words {
		protected := len(result) > 0 &&
			(result[len(result)-1] == "The" || result[len(result)-1] == "An")
		if !protected && strings.HasPrefix(word, "A") && acronym(word) {
			result = append(result, "A", strings.TrimPrefix(word, "A"))
		} else {
			result = append(result, word)
		}
	}

	return result
}

func acronym(word string) bool {
	letters := 0

	for _, r := range word {
		if unicode.IsUpper(r) {
			letters++
		} else if !unicode.IsDigit(r) {
			return false
		}
	}

	return letters > 1
}

func expression(words []string, signature reflect.Type) (string, error) {
	if signature.NumIn() == 0 {
		return literalExpression(words), nil
	}

	words = splitArticles(words)

	var parts []string

	parameter := 0

	for i := 0; i < len(words); i++ {
		word := words[i]
		if !article(word) {
			parts = append(parts, literal(word))

			continue
		}

		if i+1 == len(words) {
			return "", eris.New("dangling article without a parameter label")
		}

		capture, err := markerCapture(signature, parameter)
		if err != nil {
			return "", err
		}

		i++
		parts = append(parts, "(?i:"+regexp.QuoteMeta(words[i])+")", capture)
		parameter++
	}

	if parameter != signature.NumIn() {
		return "", eris.New("article marker count does not match parameter count")
	}

	return "^" + strings.Join(parts, " ") + "$", nil
}

func article(word string) bool {
	return word == "A" || word == "An"
}

func literalExpression(words []string) string {
	parts := make([]string, len(words))
	for i, word := range words {
		parts[i] = literal(word)
	}

	return "^" + strings.Join(parts, " ") + "$"
}

func markerCapture(signature reflect.Type, parameter int) (string, error) {
	if parameter == signature.NumIn() {
		return "", eris.New("article marker count exceeds parameter count")
	}

	capture, err := parameterExpression(signature.In(parameter))
	if err != nil {
		return "", eris.Wrapf(err, "parameter %d", parameter+1)
	}

	return capture, nil
}

func literal(word string) string {
	if acronym(word) {
		return "(?i:" + regexp.QuoteMeta(word) + ")"
	}

	runes := []rune(word)
	initial := runes[0]

	return "[" + string(unicode.ToUpper(initial)) + string(unicode.ToLower(initial)) + "]" +
		regexp.QuoteMeta(string(runes[1:]))
}
