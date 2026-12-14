package jobposting

import (
	"encoding/hex"
	"strings"

	"github.com/google/uuid"
)

func buildPostingSlug(title string, id uuid.UUID) string {
	base := slugify(title)
	if base == "" {
		base = "job"
	}

	if len(base) > 140 {
		base = strings.TrimRight(base[:140], "-")
	}

	suffix := hex.EncodeToString(id[:4])
	return base + "-" + suffix
}

func slugify(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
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
