// Package dict contiene il dizionario del gioco: normalizzazione delle parole e trie compatto
// usato sia per validare le parole inviate sia dal risolutore delle griglie.
package dict

import "strings"

// fold riduce le lettere accentate alla lettera base: le tessere non hanno accenti,
// quindi "città" si gioca come CITTA (spec §14).
var fold = map[rune]rune{
	'à': 'a', 'á': 'a', 'â': 'a', 'ä': 'a', 'ã': 'a', 'å': 'a',
	'è': 'e', 'é': 'e', 'ê': 'e', 'ë': 'e',
	'ì': 'i', 'í': 'i', 'î': 'i', 'ï': 'i',
	'ò': 'o', 'ó': 'o', 'ô': 'o', 'ö': 'o', 'õ': 'o',
	'ù': 'u', 'ú': 'u', 'û': 'u', 'ü': 'u',
	'ç': 'c', 'ñ': 'n',
}

// Normalize porta una parola nella forma usata dal gioco: solo lettere A-Z maiuscole,
// accenti rimossi. Restituisce false se la parola contiene altro (spazi, apostrofi,
// trattini, cifre, lettere di altri alfabeti).
func Normalize(s string) (string, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return "", false
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if f, ok := fold[r]; ok {
			r = f
		}
		if r < 'a' || r > 'z' {
			return "", false
		}
		b.WriteByte(byte(r - 'a' + 'A'))
	}
	return b.String(), true
}
