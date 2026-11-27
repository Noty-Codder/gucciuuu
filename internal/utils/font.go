package utils

import "strings"

var smallCapsLetters = []string{
	"ᴀ", "ʙ", "ᴄ", "ᴅ", "ᴇ", "ꜰ", "ɢ", "ʜ", "ɪ", "ᴊ", "ᴋ", "ʟ", "ᴍ",
	"ɴ", "ᴏ", "ᴘ", "ǫ", "ʀ", "ꜱ", "ᴛ", "ᴜ", "ᴠ", "ᴡ", "x", "ʏ", "ᴢ",
}

// SC converts plain text to the small-caps font used across the bot.
// Only pass plain labels (never HTML markup).
func SC(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteString(smallCapsLetters[r-'a'])
		case r >= 'A' && r <= 'Z':
			b.WriteString(smallCapsLetters[r-'A'])
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
