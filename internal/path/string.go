package path

import "strings"

var replacements = map[string]string{
	"":  " ", // long space
	"\\": "-",
	"|":  "-",
	":":  "-",
	"?":  "",
	"<":  "(",
	">":  ")",
	"*":  "",
	"\"": "'",
	"/":  "-",
}

var replacer *strings.Replacer

func Replacer() *strings.Replacer {
	if replacer == nil {
		oldnew := make([]string, 0, 2*len(replacements))
		for k, v := range replacements {
			oldnew = append(oldnew, k, v)
		}
		replacer = strings.NewReplacer(oldnew...)
	}

	return replacer
}

func SanitizeString(s string) string {
	sanitized := Replacer().Replace(s)
	return strings.Trim(sanitized, ". -")
}

func SanitizeSlice(items []string) string {
	sanitized := make([]string, 0, len(items))
	for _, dir := range items {
		s := SanitizeString(dir)
		if s != "" {
			sanitized = append(sanitized, s)
		} else {
			sanitized = append(sanitized, "unknown")
		}
	}
	return strings.Join(sanitized, "/")
}
