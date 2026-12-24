# Telas

> **Situação: proposta.** O protótipo usa dados fictícios de `frontend/app/mocks/dados.ts`. As alterações valem até recarregar a página, e nada chega à API.

## Consumidor

| Endereço | Tela |
|---|---|
| `/` | Início: busca, categorias, produtos e lojas |
| `/buscar` | Busca com filtros por loja, categoria, subcategoria e tag |
| `/lojas` | Lista de lojas |
| `/lojas/[loja]` | Página da loja |
| `/lojas/[loja]/[produto]` | Produto, com contato pelo WhatsApp |

## Loja

| Endereço | Tela |
|---|---|
| `/entrar` | Login |
| `/painel` | Lojas do dono, com uso e situação da licença |
| `/painel/[loja]/produtos` | Produtos: buscar, publicar e tirar da vitrine |
| `/painel/[loja]/produtos/[id]` | Cadastro e edição (`novo` para cadastrar) |
| `/painel/[loja]/equipe` | Pessoas e permissões |
| `/painel/[loja]/dados` | Dados da página e WhatsApp |

## Plataforma

| Endereço | Tela |
|---|---|
| `/admin` | Empresas e lojas |
| `/admin/nova-loja` | Cadastro de loja, em empresa nova ou existente |
| `/admin/categorias` | Categorias e subcategorias |
| `/admin/licencas` | Tipos de licença, vencimentos e renovação |
