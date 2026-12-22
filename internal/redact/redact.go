// Package redact removes known secrets from text and bounds its size. It works
// on plain strings and imports no project package, so every layer can use it.
package redact

import (
	"strings"
	"unicode/utf8"
)

// Mask replaces secrets in errors and events outside the imapsync adapter.
const Mask = "[REDACTED]"

// Secrets replaces every occurrence of the given secrets with mask. Occurrences
// that overlap, including those of one secret with itself, become one mask, so no
// fragment is left between them; adjacent occurrences keep separate masks.
// Redact before truncating, or a secret cut at the limit will not match.
func Secrets(value, mask string, secrets ...string) string {
	var matchers []*matcher
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		if first := strings.Index(value, secret); first >= 0 {
			matchers = append(matchers, newMatcher(value, secret, first))
		}
	}
	if len(matchers) == 0 {
		return value
	}

	// Occurrences are taken in text order and joined on the fly. A log line can
	// hold a million of them, so they are never collected into a list.
	var result strings.Builder
	covered := 0
	for {
		next := matchers[0]
		for _, candidate := range matchers[1:] {
			if candidate.start < next.start {
				next = candidate
			}
		}
		if next.start == len(value) {
			break
		}
		if next.start >= covered {
			result.WriteString(value[covered:next.start])
			result.WriteString(mask)
		}
		covered = max(covered, next.start+len(next.secret))
		next.advance()
	}
	result.WriteString(value[covered:])
	return result.String()
}

// matcher walks over all occurrences of one secret, overlapping ones included.
// It is Knuth-Morris-Pratt: the time stays linear for repetitive text, where
// restarting the search one byte after each match would be quadratic.
type matcher struct {
	value, secret string
	border        []int // longest proper prefix of secret[:i+1] that is also its suffix
	position      int   // next byte of value to read
	matched       int   // length of the secret prefix ending at position
	start         int   // current occurrence, or len(value) when there are no more
}

func newMatcher(value, secret string, first int) *matcher {
	border := make([]int, len(secret))
	for index, length := 1, 0; index < len(secret); index++ {
		for length > 0 && secret[index] != secret[length] {
			length = border[length-1]
		}
		if secret[index] == secret[length] {
			length++
		}
		border[index] = length
	}
	m := &matcher{value: value, secret: secret, border: border, position: first}
	m.advance()
	return m
}

func (m *matcher) advance() {
	for m.position < len(m.value) {
		current := m.value[m.position]
		m.position++
		for m.matched > 0 && current != m.secret[m.matched] {
			m.matched = m.border[m.matched-1]
		}
		if current == m.secret[m.matched] {
			m.matched++
		}
		if m.matched == len(m.secret) {
			m.start = m.position - len(m.secret)
			m.matched = m.border[m.matched-1]
			return
		}
	}
	m.start = len(m.value)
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
