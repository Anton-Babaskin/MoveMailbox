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
