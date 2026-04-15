package htmlutil

import (
	"github.com/microcosm-cc/bluemonday"
)

var ugc = bluemonday.UGCPolicy()

// SanitizeArticleHTML HTML de artigo (RSS) com tags seguras para o leitor interno.
func SanitizeArticleHTML(s string) string {
	if s == "" {
		return ""
	}
	return ugc.Sanitize(s)
}
