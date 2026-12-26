# KONKI LOJAS LOCAIS

Vitrine SaaS B2B para lojas de roupas locais. Backend em Go, frontend em Nuxt (pnpm), PostgreSQL. As definições do produto ficam em `docs/`; mantenha-as atualizadas quando algo for decidido.

O projeto é construído passo a passo com o usuário, em português.

A ordem do que falta fazer está em `TODO.md`. Ao concluir ou decidir algo, atualize-o.

## Testes

- Toda funcionalidade do backend é entregue com testes unitários. Só passe para a próxima depois de escrevê-los e de `task check` passar.
- Cubra as regras de negócio, as recusas e o acesso: quem não pode, e quem é de outra loja.
- Correção de defeito começa por um teste que o reproduz.
- Os testes ficam ao lado do código, em `*_test.go`. Os que precisam do PostgreSQL usam um banco temporário, como em `backend/internal/server/equipe_test.go`.

## Fluxo de git

- `main` recebe apenas o que está estável.
- Cada funcionalidade nova é feita em uma branch própria, criada a partir da `main`: `feature/nome-curto`. Correções usam `fix/nome-curto`.
- Uma branch só entra na `main` com `task check` passando e a funcionalidade testada em execução.
- Ao chegar a uma versão funcional, crie na `main` uma tag anotada de release, com versionamento semântico (`v0.1.0`) e um resumo do que ela entrega.

## Comandos

- `task dev`: sobe banco, migrações, API e frontend
- `task check`: vet, testes e checagem de tipos
- `task`: lista todas as tarefas

Nunca altere uma migração que já está na `main`; crie uma nova.
