# Requisitos

## Funcionalidades

### Lojas

- **Quem usa:** plataforma
- **O que faz:** cadastra e administra as lojas clientes.
- **Regras:** só o administrador da plataforma cadastra lojas. Não há autocadastro.

### Categorias

- **Quem usa:** plataforma
- **O que faz:** cria e mantém as categorias de produtos.
- **Regras:** só a plataforma define categorias. As lojas apenas escolhem entre as existentes.

### Produtos

- **Quem usa:** loja
- **O que faz:** cadastra e mantém os produtos da loja.
- **Regras:**
  - Todo produto pertence a uma loja e é associado a categoria da plataforma.
  - Modelos diferentes são produtos diferentes. Não existem variações de um produto, e cada modelo conta na licença.
  - A loja só altera os próprios produtos.
  - A quantidade de produtos é limitada pela licença da loja.

### Página da loja

- **Quem usa:** consumidor
- **O que faz:** mostra a loja e os produtos dela em uma página individual.

### Busca de produtos

- **Quem usa:** consumidor
- **O que faz:** localiza produtos em todas as lojas ou em uma loja específica.

### Licenças

- **Quem usa:** plataforma e loja
- **O que faz:** define quantos produtos cada loja pode ter.
- **Regras:** tipos de licença diferentes permitem quantidades diferentes.

## Perguntas em aberto

1. O mesmo modelo em outra cor é outro produto? _Proposta: a loja decide. Cor e tamanhos são informações do produto, e cada cadastro conta como 1._
2. Uma loja pode ter vários usuários? Uma pessoa pode ter mais de uma loja? _Proposta: vários usuários por loja, e cada usuário em uma só loja._
3. Um produto pode estar em mais de uma categoria? Existem subcategorias? _Proposta: uma categoria por produto, com subcategorias (Feminino > Vestidos)._
4. O limite conta todos os produtos ou só os publicados? _Proposta: só os publicados._
5. O que acontece quando a licença vence ou a loja muda para uma menor?
6. A busca considera cidade ou distância?
7. A página da loja fica em um caminho (`/lojas/nome`), subdomínio ou domínio próprio? _Proposta: caminho._
8. Quais são os tipos de licença, com limites e preços?
