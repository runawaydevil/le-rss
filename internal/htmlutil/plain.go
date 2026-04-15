package htmlutil

import (
	"html"
	"regexp"
	"strings"
)

var (
	reStripTags = regexp.MustCompile(`(?s)<script[^>]*>.*?</script>|<style[^>]*>.*?</style>|<[^>]+>`)
	reSpaces    = regexp.MustCompile(`\s+`)
)

// ToPlainText remove tags e compacta espaços (para pré-visualização / leitura texto).
func ToPlainText(s string) string {
	if s == "" {
		return ""
	}
	t := reStripTags.ReplaceAllString(s, " ")
	t = html.UnescapeString(t)
	t = reSpaces.ReplaceAllString(strings.TrimSpace(t), " ")
	return t
}
