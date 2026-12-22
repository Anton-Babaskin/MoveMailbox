package redact

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSecrets(t *testing.T) {
	for _, test := range []struct {
		name, value string
		secrets     []string
		want        string
	}{
		{"no secrets", "plain text", nil, "plain text"},
		{"empty secret", "plain text", []string{"", ""}, "plain text"},
		{"no match", "plain text", []string{"secret"}, "plain text"},
		{"both", "a one b two c", []string{"one", "two"}, "a # b # c"},
		{"repeated", "one one", []string{"one"}, "# #"},
		{"adjacent stay separate", "onetwo", []string{"one", "two"}, "##"},
		{"same password twice", "x same y", []string{"same", "same"}, "x # y"},
		{"prefix", "abc123XYZ abc123", []string{"abc123", "abc123XYZ"}, "# #"},
		{"suffix", "XYZabc123 abc123", []string{"abc123", "XYZabc123"}, "# #"},
		{"inside", "XabcY abc", []string{"abc", "XabcY"}, "# #"},
		{"partial overlap", "<abcXdef>", []string{"abcX", "Xdef"}, "<#>"},
		{"self overlap", "ababa", []string{"aba"}, "#"},
		{"self overlap inside text", "xабабаy", []string{"аба"}, "x#y"},
		{"long self overlap chain", "<ababababa>", []string{"aba"}, "<#>"},
		{"adjacent repeats stay separate", "abaaba", []string{"aba"}, "##"},
		{"chain across secrets", "ababab", []string{"aba", "bab"}, "#"},
		{"cyrillic chain across secrets", "xабабабy", []string{"аба", "баб"}, "x#y"},
		{"overlap then separate", "ababa aba", []string{"aba"}, "# #"},
		{"self overlap inside longer secret", "aba ababaX", []string{"aba", "ababaX"}, "# #"},
		{"repeated character", "xaaaaay", []string{"aa"}, "x#y"},
		{"single character", "aab", []string{"a"}, "##b"},
		{"whole value", "secret", []string{"secret"}, "#"},
		{"cyrillic", "пароль: тайна!", []string{"тайна"}, "пароль: #!"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := Secrets(test.value, "#", test.secrets...); got != test.want {
				t.Errorf("Secrets() = %q, want %q", got, test.want)
			}
			reversed := make([]string, 0, len(test.secrets))
			for index := len(test.secrets) - 1; index >= 0; index-- {
				reversed = append(reversed, test.secrets[index])
			}
			if got := Secrets(test.value, "#", reversed...); got != test.want {
				t.Errorf("reversed order: Secrets() = %q, want %q", got, test.want)
			}
		})
	}
}

// Compares every short text over a small alphabet with a direct definition:
// mark all occurrences, then join only the ones that really overlap.
func TestSecretsMatchesDefinitionExhaustively(t *testing.T) {
	words := []string{""}
	for index := 0; index < len(words); index++ {
		if len(words[index]) < 8 {
			words = append(words, words[index]+"a", words[index]+"b")
		}
	}
	reference := func(value string, secrets ...string) string {
		var result strings.Builder
		covered := 0
		for start := 0; start < len(value); start++ {
			end := 0
			for _, secret := range secrets {
				if secret != "" && strings.HasPrefix(value[start:], secret) {
					end = max(end, start+len(secret))
				}
			}
			switch {
			case end > 0 && start >= covered:
				result.WriteByte('#')
				covered = end
			case end > 0:
				covered = max(covered, end)
			case start >= covered:
				result.WriteByte(value[start])
			}
		}
		return result.String()
	}
	for _, value := range words {
		for _, first := range words[:31] {
			for _, second := range words[:31] {
				if got, want := Secrets(value, "#", first, second), reference(value, first, second); got != want {
					t.Fatalf("Secrets(%q, %q, %q) = %q, want %q", value, first, second, got, want)
				}
			}
		}
	}
}

func TestSecretsJoinsOverlapsAcrossLongestLogLine(t *testing.T) {
	line := strings.Repeat("a", 1<<20)
	if got := Secrets(line, Mask, strings.Repeat("a", 4096), "aa"); got != Mask {
		t.Fatalf("result length = %d, want one mask", len(got))
	}
}

func TestTruncate(t *testing.T) {
	for _, test := range []struct {
		value string
		limit int
		want  string
	}{
		{"abc", 3, "abc"}, {"abcd", 3, "abc"}, {"", 0, ""}, {"abc", 0, ""}, {"abc", -1, ""},
		{"яя", 4, "яя"}, {"яя", 3, "я"}, {"яя", 2, "я"}, {"я", 1, ""},
		{"a😀", 4, "a"}, {"a😀", 5, "a😀"},
		{strings.Repeat("\x80", 10), 5, strings.Repeat("\x80", 5)},
	} {
		if got := Truncate(test.value, test.limit); got != test.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", test.value, test.limit, got, test.want)
		}
	}
	mixed := strings.Repeat("aя€😀", 20)
	for limit := 0; limit <= len(mixed); limit++ {
		if got := Truncate(mixed, limit); !utf8.ValidString(got) || len(got) > limit || !strings.HasPrefix(mixed, got) {
			t.Fatalf("limit %d: invalid result %q", limit, got)
		}
	}
}
