// Package termos diz qual versão dos termos de uso está valendo.
package termos

import (
	"errors"

	"konkilojaslocais/backend/internal/regras"
)

// Versao que precisa ser aceita. Mudá-la faz todos aceitarem de novo.
// Deve ser igual à de frontend/app/utils/termos.ts, que o site mostra junto do texto.
const Versao = "2026-12-28"

var ErrNaoAceitos = errors.New("termos de uso não aceitos")

// Conferir recusa o aceite de um texto que não é o atual, como o de uma página aberta há dias.
func Conferir(versao string) error {
	if versao != Versao {
		return regras.Recusa("Os termos mudaram. Recarregue a página para ler a versão atual.")
	}
	return nil
}
