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

### Campanhas do site

- **Quem usa:** plataforma e loja
- **O que faz:** a plataforma lança uma campanha para o site todo, e as lojas que quiserem indicam produtos para ela.
- **Regras:**
  - A plataforma define título, texto, espaço, período e o máximo de produtos por loja. Não escolhe os produtos.
  - A participação é opcional, e cada loja indica apenas os próprios produtos.
  - A indicação vale na hora, sem aprovação da plataforma.
  - Indica quem tem a permissão de publicar produtos, seja o dono ou não.

### Campanhas da loja

- **Quem usa:** loja
- **O que faz:** a loja cria campanhas próprias, com período e produtos dela, divulgadas na página da loja e por link.
- **Regras:** não aparecem no restante do site.

### Promoções

- **Quem usa:** loja
- **O que faz:** dá desconto, em porcentagem ou reais, na loja toda, em categorias ou em produtos escolhidos, durante um período.
- **Regras:**
  - A vitrine mostra o preço antigo e o novo, e a busca filtra e ordena pelo preço com desconto.
  - Se duas promoções valerem para o mesmo produto, fica o menor preço. Elas não se somam.
  - Por categoria, a loja escolhe categorias inteiras ou só algumas subcategorias. Produtos que entrarem depois também valem.
  - No cadastro, a loja indica se o produto aceita promoções. Quando não aceita, fica fora de todas, inclusive as da loja toda.
  - Produto sem preço não entra em promoção.

### Cupons de desconto

- **Quem usa:** loja e consumidor
- **O que faz:** a loja cria códigos de desconto. O consumidor informa o código no produto, e ele segue na mensagem do WhatsApp.
- **Regras:**
  - Como não há compra na plataforma, a loja confere o cupom e registra o uso no painel.
  - O cupom pode ter compra mínima, limite de usos, e valer na loja toda, em categorias ou em produtos específicos.
  - Pode aparecer na página da loja ou funcionar só para quem tem o código.
  - A loja decide se o cupom soma com promoções.
  - No cadastro, a loja indica se o produto aceita cupons. Quando não aceita, recusa todos. É uma escolha separada da de promoções.
  - Criar promoções e cupons exige uma permissão própria. Conferir cupom e registrar uso está aberto a toda a equipe.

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

### Levantadas pelo protótipo

9. O consumidor terá conta? E avaliações de lojas? _No protótipo, as duas podem ser desligadas._
10. Existe aprovação de lojas se só a plataforma as cadastra? Ou haverá autocadastro?
11. A plataforma analisa os produtos antes de publicar? _No protótipo, vem desligado._
12. As lojas poderão ter categorias personalizadas? Hoje a regra diz que só a plataforma as define.
13. Quais telas do protótipo entram na primeira versão?
14. Como a página inicial vai destacar as melhores lojas e os melhores produtos? _Será trabalhada de outra forma. Até lá, o protótipo mantém os destaques escolhidos pela plataforma._
15. As campanhas da loja estão em todos os planos? Têm limite de quantidade? _No protótipo, estão em todos e sem limite._
16. Os banners da loja continuam, ou as campanhas próprias os substituem? _No protótipo, existem os dois._
17. Haverá cupons da plataforma, válidos em várias lojas? Quem pagaria o desconto? _No protótipo, só a loja cria cupons._
18. Promoções e cupons variam por plano? _No protótipo, promoções estão em todos, e cupons a partir do Vitrine._
19. O cupom pode ter limite por consumidor? _Depende de o consumidor ter conta ou se identificar. No protótipo, há só o limite total._
