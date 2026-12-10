package skill

import "strings"

func normalizeSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "++", "-plus-plus")
	s = strings.ReplaceAll(s, "+", "-plus")
	s = strings.ReplaceAll(s, "#", "-sharp")

	var b strings.Builder
	b.Grow(len(s))

	lastHyphen := false
	for _, r := range s {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if isAlphaNum {
			b.WriteRune(r)
			lastHyphen = false
			continue
		}

		if !lastHyphen && b.Len() > 0 {
			b.WriteByte('-')
			lastHyphen = true
		}
	}

	return strings.TrimRight(b.String(), "-")
}
