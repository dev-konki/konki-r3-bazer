# Modelo de dados

Banco: PostgreSQL. As migrações ficam em `backend/migrations/`.

> **Situação: proposta.** Segue as propostas das perguntas em aberto em [requisitos.md](requisitos.md).

## Relacionamentos

```
planos ──< licencas >── lojas ──< usuarios
                          │
                          └──< produtos >── categorias
                                  │
                                  └──< produto_imagens
```

## Tabelas

Todas têm `id`, `criado_em` e `atualizado_em`.

| Tabela | Campos principais | Observações |
|---|---|---|
| `lojas` | nome, slug, descrição, logo, WhatsApp, endereço, cidade, UF, ativa | `slug` único, usado no endereço da página |
| `usuarios` | nome, e-mail, hash da senha, papel, `loja_id` | papel: `admin` (sem loja) ou `lojista` (com loja) |
| `categorias` | nome, slug, `categoria_pai_id`, ordem, ativa | só a plataforma altera |
| `produtos` | `loja_id`, `categoria_id`, nome, descrição, preço, cor, tamanhos, publicado | cada modelo é um produto; não há tabela de variações |
| `produto_imagens` | `produto_id`, arquivo, ordem | |
| `planos` | nome, limite de produtos, preço, ativo | tipos de licença |
| `licencas` | `loja_id`, `plano_id`, início, fim | uma licença vigente por loja |

## Limite de produtos

A API verifica o limite da licença vigente ao publicar um produto, na mesma transação, para que duas publicações simultâneas não ultrapassem o limite.

## Separação entre lojas

Ver a proposta em [decisoes/0001-banco-compartilhado.md](decisoes/0001-banco-compartilhado.md).
