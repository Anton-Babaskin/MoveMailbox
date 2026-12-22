// Package redact removes known secrets from text and bounds its size. It works
// on plain strings and imports no project package, so every layer can use it.
package redact

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// Mask replaces secrets in errors and events outside the imapsync adapter.
const Mask = "[REDACTED]"

type span struct{ start, end int }

// Secrets replaces every occurrence of the given secrets with mask. All matches
// are found in the original text before anything is replaced: sequential
// replacement of overlapping secrets would leave a fragment of one of them.
// Redact before truncating, or a secret cut at the limit will not match.
func Secrets(value, mask string, secrets ...string) string {
	var spans []span
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		for from := 0; ; {
			index := strings.Index(value[from:], secret)
			if index < 0 {
				break
			}
			start := from + index
			from = start + len(secret)
			spans = append(spans, span{start, from})
		}
	}
	if len(spans) == 0 {
		return value
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })

	var result strings.Builder
	copied := 0
	for index := 0; index < len(spans); {
		merged := spans[index]
		for index++; index < len(spans) && spans[index].start < merged.end; index++ {
			merged.end = max(merged.end, spans[index].end)
		}
		result.WriteString(value[copied:merged.start])
		result.WriteString(mask)
		copied = merged.end
	}
	result.WriteString(value[copied:])
	return result.String()
}

// Truncate returns at most limit bytes without splitting a UTF-8 character.
// Text that is already invalid UTF-8 is cut within three bytes of the limit.
func Truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	if limit <= 0 {
		return ""
	}
	for cut := limit; cut > limit-utf8.UTFMax && cut >= 0; cut-- {
		if utf8.RuneStart(value[cut]) {
			return value[:cut]
		}
	}
	return value[:limit]
}
