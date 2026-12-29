# Visão geral

## O produto

SaaS B2B para lojas de roupas locais. A plataforma fornece a estrutura, e cada loja cadastra seus produtos e ganha uma página própria. Clientes encontram os produtos buscando em todas as lojas ou em uma loja específica.

A plataforma é **apenas uma vitrine**: não há compra, pagamento nem entrega. A venda acontece diretamente entre o cliente e a loja.

## Usuários

| Quem | O que faz |
|---|---|
| **Plataforma** (nossa empresa) | Cadastra as lojas, define as categorias e administra as licenças |
| **Dono** (quem paga a licença) | Tem uma empresa com uma ou mais lojas, vê todas elas e define a equipe de cada uma |
| **Equipe da loja** | Trabalha nos produtos da própria loja, conforme as permissões dadas pelo dono |
| **Cliente** | Navega e busca produtos, em todas as lojas ou em uma só |

## Modelo de cobrança

Licenças por loja. Cada tipo de licença define a quantidade de produtos publicados e de usuários da equipe.

_A definir: quais planos, com que limites e preços. São cadastrados em `/admin/planos`._

## Primeira versão

### Entra

- Administração da plataforma: empresas, lojas, categorias, subcategorias e licenças
- Administração da loja: produtos, com fotos, e equipe
- Página individual de cada loja e de cada produto
- Busca de produtos em todas as lojas ou em uma específica
- Contato com a loja pelo WhatsApp
- Conta do cliente: cadastro, favoritos e exclusão da conta
- Avisos da loja: licença, limite, prazo dos produtos e troca para um plano menor
- Auditoria: só o registro das alterações, sem tela
- Licenças controladas à mão pela plataforma: o pagamento é combinado por fora

### Não entra

- Compra, carrinho, pagamento e entrega
- Autocadastro de lojas

### Segunda versão

- Promoções, cupons e campanhas, da loja e da plataforma
- Coleções e banners
- Estatísticas da loja e relatórios da plataforma
- Moderação
- Configurações da plataforma e tela de auditoria
- Faturas das licenças, com pagamento registrado pela plataforma
- Pagamento online das faturas, com o Asaas

### Mais adiante

- Avaliações, e preferências, buscas salvas e histórico do cliente
- Importação e exportação de produtos
- Suporte dentro do sistema
