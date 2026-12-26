// Package regras tem as recusas comuns a todas as funcionalidades. O servidor as traduz em respostas HTTP.
package regras

import "errors"

var (
	ErrNaoEncontrado = errors.New("não encontrado")
	ErrSemPermissao  = errors.New("sem permissão")
)

// Recusa é uma regra de negócio não atendida. O texto pode ir para a tela.
type Recusa string

func (r Recusa) Error() string { return string(r) }
