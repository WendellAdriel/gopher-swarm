package arena

import (
	"slices"
	"strings"
	"unicode"
)

// offensiveParts are rejected anywhere in a name, even when spaces, dots or
// digits hide them, as in "n.a.z.i" or "sh1t".
var offensiveParts = []string{
	"bastard", "bitch", "dildo", "faggot", "fuck", "hitler", "jizz", "nazi", "nigg",
	"penis", "porn", "pussy", "retard", "shit", "slut", "tranny", "twat", "vagina", "whore",
}

// offensiveWords are rejected only as whole words, because they hide inside
// ordinary names such as "Cass", "Peacock" or "Scunthorpe".
var offensiveWords = []string{
	"anal", "ass", "asshole", "chink", "cock", "cum", "cunt", "dick", "dyke", "fag",
	"fags", "kike", "rape", "spic", "tit", "tits", "wank",
}

var lookalikes = strings.NewReplacer("0", "o", "1", "i", "3", "e", "4", "a", "5", "s", "7", "t", "@", "a", "$", "s")

// isOffensive reports whether name reads as a slur or profanity once its
// lookalike characters become the letters they stand for.
func isOffensive(name string) bool {
	plain := lookalikes.Replace(strings.ToLower(name))
	words := strings.FieldsFunc(plain, func(r rune) bool { return !unicode.IsLetter(r) })

	joined := strings.Join(words, "")
	for _, part := range offensiveParts {
		if strings.Contains(joined, part) {
			return true
		}
	}

	return slices.ContainsFunc(words, func(word string) bool { return slices.Contains(offensiveWords, word) })
}
