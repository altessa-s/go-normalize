// Copyright 2026 ALTESSA SOLUTIONS INC.
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package modifiers

import (
	"reflect"
	"strconv"
	"strings"
	"unicode"
)

//go:generate go -C ../text run generate_slugdata.go

// Slug applies [Slugify] to strings. The optional sep parameter defaults to
// "-". The optional max parameter limits the result in bytes and must be a
// non-negative integer, otherwise Slug returns [ErrInvalidParameter].
func Slug(v reflect.Value, params map[string]string) Result {
	limit := -1

	if raw, ok := params["max"]; ok {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return invalidParameter(v, "max must be a non-negative integer")
		}

		limit = n
	}

	return ApplyString(v, func(s string) (string, bool) {
		out := Slugify(s, params["sep"], limit)
		return out, out != s
	})
}

// Slugify applies Unicode NFKD, drops combining marks and transliterates
// Russian, Ukrainian, Belarusian and Kazakh Cyrillic using the package's
// ICAO-style table. Common Latin letters such as ø and ß also fold to ASCII.
// Runs outside a-z and 0-9 in the lowercased result are replaced with sep.
// An empty sep uses "-". Separators are inserted only between words.
//
// A negative limit allows any length. Otherwise Slugify keeps the longest
// prefix of complete words that fits within the limit in bytes, including separators.
// It returns an empty string if the first word does not fit.
func Slugify(s, sep string, limit int) string {
	if sep == "" {
		sep = "-"
	}

	w := slugWriter{sep: sep, limit: limit}
	for _, r := range s {
		if decomposition, ok := slugDecompositions[r]; ok {
			for _, part := range decomposition {
				if !w.write(part) {
					return w.out.String()[:w.wordEnd]
				}
			}
		} else if !w.write(r) {
			return w.out.String()[:w.wordEnd]
		}
	}

	return w.out.String()
}

type slugWriter struct {
	out     strings.Builder
	sep     string
	limit   int
	wordEnd int // End of the most recent complete word.
}

// write returns false once the current word cannot fit in the remaining space.
func (w *slugWriter) write(r rune) bool {
	r = unicode.ToLower(r)

	var part string

	switch {
	case 'a' <= r && r <= 'z', '0' <= r && r <= '9':
		part = string(r)
	case unicode.IsMark(r):
		return true
	default:
		var ok bool

		part, ok = slugTransliterations[r]
		if !ok {
			w.wordEnd = w.out.Len()
			return true
		}

		if part == "" {
			return true
		}
	}

	// A boundary is pending when the output ends at the last complete word.
	sep := ""
	if w.wordEnd > 0 && w.wordEnd == w.out.Len() {
		sep = w.sep
	}

	if w.limit >= 0 && len(part) > w.limit-w.out.Len()-len(sep) {
		return false
	}

	w.out.WriteString(sep)
	w.out.WriteString(part)

	return true
}

// Cyrillic entries are shared across languages and positions. NFKD plus mark
// removal handles ё, й, ї and ў as е, и, і and у. See README.md for the full table.
var slugTransliterations = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ж': "zh", 'з': "z",
	'и': "i", 'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o", 'п': "p", 'р': "r",
	'с': "s", 'т': "t", 'у': "u", 'ф': "f", 'х': "kh", 'ц': "ts", 'ч': "ch", 'ш': "sh",
	'щ': "shch", 'ъ': "ie", 'ы': "y", 'ь': "", 'э': "e", 'ю': "iu", 'я': "ia",
	'є': "ie", 'і': "i", 'ґ': "g", 'ә': "a", 'ғ': "g", 'қ': "k", 'ң': "n",
	'ө': "o", 'ұ': "u", 'ү': "u", 'һ': "h",
	'æ': "ae", 'ð': "d", 'đ': "d", 'ħ': "h", 'ı': "i", 'ł': "l", 'ø': "o", 'œ': "oe",
	'ß': "ss", 'þ': "th",
}
