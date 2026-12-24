# 0001: Banco compartilhado entre as lojas

- **Data:** 2026-12-24
- **Situação:** proposta

## Contexto

Os dados de cada loja precisam ficar protegidos das outras, mas o consumidor busca produtos em todas as lojas ao mesmo tempo.

## Decisão

Todas as lojas usam as mesmas tabelas, e cada registro de loja guarda o `loja_id`. Na área administrativa, a API confere em toda requisição se o usuário autenticado é dono da empresa daquela loja ou faz parte da equipe dela.

## Consequências

- A busca em todas as lojas é uma consulta simples, e filtrar por loja é só uma condição a mais.
- Uma única migração atualiza todas as lojas.
- Uma consulta administrativa sem o filtro de loja exporia dados de outra loja. Isso precisa ser coberto por testes.
