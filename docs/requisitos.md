# Requisitos

## Funcionalidades

### Empresas e lojas

- **Quem usa:** plataforma e dono
- **O que faz:** a plataforma cadastra empresas e suas lojas. O dono vê todas as lojas da empresa.
- **Regras:**
  - Só o administrador da plataforma cadastra lojas. Não há autocadastro.
  - Uma empresa pode ter várias lojas.
  - Cada loja acessa apenas os próprios produtos.

### Equipe

- **Quem usa:** dono
- **O que faz:** define quem trabalha em cada loja e o que cada pessoa pode fazer.
- **Regras:**
  - Toda empresa tem um dono, obrigatoriamente.
  - Vendedores e outros cargos só têm as permissões configuradas pelo dono.
  - A quantidade de usuários da loja é limitada pela licença.

### Categorias e subcategorias

- **Quem usa:** plataforma
- **O que faz:** cria e mantém as categorias e subcategorias.
- **Regras:** só a plataforma as define. As lojas escolhem entre as existentes.

### Produtos

- **Quem usa:** loja
- **O que faz:** cadastra e mantém os produtos da loja.
- **Regras:**
  - Todo produto pertence a uma loja e a uma única subcategoria.
  - O produto pode ter tags para classificações adicionais.
  - A loja decide se cadastra produtos separados ou um só, indicando as variações (cor, modelo etc.). Cada cadastro conta como 1 produto.
  - Só produtos publicados contam no limite da licença.

### Página da loja

- **Quem usa:** consumidor
- **O que faz:** mostra a loja e os produtos dela em uma página individual.

### Busca de produtos

- **Quem usa:** consumidor
- **O que faz:** localiza produtos em todas as lojas ou em uma loja específica.

### Contato

- **Quem usa:** consumidor
- **O que faz:** abre uma conversa no WhatsApp da loja sobre o produto.

### Licenças

- **Quem usa:** plataforma
- **O que faz:** define quantos produtos publicados e usuários cada loja pode ter.
- **Regras:**
  - Ao vencer, a loja tem alguns dias de tolerância.
  - Depois da tolerância, a página e os produtos ficam escondidos. Nada é apagado, e tudo volta com a renovação.

## Perguntas em aberto

1. Quantos dias de tolerância? _Proposta: 7, ajustável em cada licença._
2. O dono conta no limite de usuários? _Proposta: não._
3. Quais permissões o dono pode dar? _Proposta: editar produtos, publicar produtos, editar os dados da loja e gerenciar a equipe._
4. O que acontece se a loja mudar para uma licença menor que a quantidade de produtos publicados?
5. As tags são livres? _Proposta: sim, digitadas pela loja._
6. A busca considera cidade ou distância?
7. A página da loja fica em um caminho (`/lojas/nome`), subdomínio ou domínio próprio? _Proposta: caminho._
8. Quais são os tipos de licença, com limites e preços?
