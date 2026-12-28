// Package slug transforma nomes no texto usado em endereços.
package slug

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Criar devolve só letras minúsculas sem acento, números e hífens: "Calças & Bermudas" vira "calcas-bermudas".
func Criar(texto string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(texto)) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		case !unicode.Is(unicode.Mn, r): // os acentos somem; o resto separa
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), "-")
}

// Livre devolve a base ou, se já estiver em uso, "base-2", "base-3" e assim por diante.
func Livre(base string, usados []string) string {
	livre := base
	for n := 2; slices.Contains(usados, livre); n++ {
		livre = fmt.Sprintf("%s-%d", base, n)
	}
	return livre
}
