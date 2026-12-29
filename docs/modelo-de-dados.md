# Modelo de dados

Banco: PostgreSQL. A definição exata está nas migrações, em `backend/migrations/`.

## Relacionamentos

```
identidades >── usuarios

usuarios ──< empresas ──< lojas ──< licencas >── planos
  (dono)                    │
                            ├──< faturas >── planos (e a licença que renova ou cria)
                            │       └──< cobrancas (pagamento online)
                            ├──< loja_usuarios >── usuarios (equipe)
                            │
                            └──< produtos >── subcategorias >── categorias
                                    │
                                    └──< produto_imagens
```

## Tabelas

| Tabela | O que guarda | Observações |
|---|---|---|
| `usuarios` | Quem acessa a administração | `admin_plataforma` identifica quem administra, e `moderador`, quem só trata denúncias; a senha fica no provedor de login |
| `identidades` | Conta de cada pessoa no provedor de login | par emissor (`iss`) e sujeito (`sub`) do OpenID Connect; uma por provedor |
| `empresas` | Quem contrata a plataforma | `owner_id` obrigatório: não existe empresa sem dono |
| `lojas` | Lojas de uma empresa | `slug` único, usado no endereço da página; `ativa` é da plataforma, `exibir` e `ocultos` são da loja |
| `loja_imagens` | Fotos da fachada e do interior | chave no RustFS e ordem; a primeira é a capa |
| `loja_usuarios` | Equipe de cada loja | cargo livre, lista de permissões e bloqueio |
| `aceites_dos_termos` | Qual versão dos termos cada pessoa aceitou, e quando | de um usuário ou de um cliente; some com a conta |
| `auditoria` | Quem alterou o quê | `acao` como `produto.publicou`, e em `dados` o valor anterior e o novo; toda ação nova precisa de texto em `frontend/app/utils/auditoria.ts`; apagada depois de 2 anos; gravada na mesma transação da alteração; o id de quem excluiu a conta permanece, sem levar a ninguém; sai junto com a empresa excluída |
| `planos` | Tipos de licença | limites de produtos, de usuários, de promoções, de cupons, de campanhas, de coleções e de banners (zero: não inclui), preço e período de cobrança (1, 3 ou 12 meses) |
| `licencas` | Plano contratado por uma loja | preço e período contratados, início, fim e dias de tolerância; períodos não se sobrepõem |
| `faturas` | O que cada loja tem a pagar | plano, valor e período do dia da emissão, vencimento, situação e pagamento; no máximo uma aberta por loja; `renova_id` aponta a licença que ela renova, e `licenca_id`, a que o pagamento criou; atrasada é a aberta com vencimento passado; sai junto com a empresa excluída |
| `cobrancas` | Cada tentativa de receber uma fatura pela internet | gateway, id e link dele, situação e o que foi pago; no máximo uma pendente por fatura; `quitou` marca a que criou a licença, e `pendencia`, a que espera uma decisão da plataforma; a fatura que muda põe a pendente em `cancelar`, por gatilho no banco |
| `avisos_pagamento` | Avisos recebidos dos gateways | um por gateway e id do aviso, para não aplicar duas vezes; sem o conteúdo; apagados depois de 90 dias |
| `categorias`, `subcategorias` | Classificação da plataforma | o produto aponta só para a subcategoria |
| `produtos` | Produtos da loja | `variacoes`, `caracteristicas` e as chaves das `tags` ficam no próprio produto; `publicado_ate` é o último dia na vitrine, então o prazo encerra sozinho; `retirado` é da moderação e impede publicar; `conferido_em` fica vazio até alguém da moderação olhar |
| `promocoes` | Descontos da loja por um período | porcentagem ou centavos; `alcance` diz se vale na loja toda, em categorias ou em produtos; nada é gravado no preço do produto |
| `promocao_categorias`, `promocao_subcategorias`, `promocao_produtos` | O que cada promoção alcança | só a tabela do alcance escolhido é usada |
| `cupons` | Códigos de desconto | da loja ou, sem `loja_id`, da plataforma; o código não se repete na loja nem com os da plataforma |
| `cupom_categorias`, `cupom_subcategorias`, `cupom_produtos` | O que cada cupom alcança | como nas promoções |
| `cupom_lojas` | Resposta das lojas aos cupons da plataforma | sem linha, a loja não respondeu; apagada quando as condições mudam |
| `cupom_usos` | Usos registrados pelas lojas | valor e desconto; o telefone só existe com limite por pessoa e é apagado quando o cupom vence |
| `campanhas` | Campanhas das lojas e do site | da loja ou, sem `loja_id`, do site, com espaço e máximo por loja; o endereço não se repete na loja, nem entre as do site |
| `campanha_produtos` | Produtos de cada campanha | escolhidos sempre pelas lojas |
| `campanha_recusas` | Lojas que não participam de uma campanha do site | sem linha e sem produtos, a loja não respondeu |
| `colecoes`, `colecao_produtos` | Grupos de produtos montados pela loja | sem período; o endereço não se repete na loja nem muda depois de criado |
| `banners` | Avisos no topo da página da loja | sem período; imagem opcional |
| `acessos_por_dia` | Visitas, contatos e compartilhamentos, somados | loja, produto (vazio na página da loja), dia, tipo e quantos; nada de quem visitou |
| `casos` | O que a moderação trata | de uma loja ou de um produto; só um aberto por alvo; situação, responsável, prazo e última decisão |
| `denuncias` | O que as pessoas denunciaram | motivo, texto e, até a resposta, o e-mail |
| `caso_eventos` | Histórico de cada caso | quem, o quê e o texto; `para_loja` marca o que a loja vê |
| `configuracoes` | Regras ajustadas pela plataforma | uma linha só: a cidade atendida, os dias na vitrine, a tolerância das próximas licenças, a cobrança (antecedência da fatura e como pagar) e os dados e contatos da empresa |
| `avisos_por_email` | O que cada pessoa já recebeu por e-mail | loja, pessoa e chave do aviso; impede repetir |
| `clientes` | Quem usa o site como cliente | nome, e-mail, bloqueio e último acesso; separada de `usuarios` |
| `identidades_clientes` | Conta do cliente no provedor de login | emissor e sujeito, como em `identidades` |
| `favoritos_produtos`, `favoritos_lojas` | O que o cliente salvou | cliente, produto ou loja, e quando; somem com qualquer um dos dois |
| `registros_de_acesso` | Quando e de onde o site foi usado | data, IP e porta; sem ligação com contas; apagados depois de 6 meses |
| `tags` | Nome exibido de cada tag | a chave, sem acento, junta as grafias; `sugerida` marca as da plataforma |
| `produto_imagens` | Fotos do produto | chave no RustFS, ordem (a primeira é a principal) e a opção da variação que mostra |

A view `lojas_visiveis` traz as lojas ativas, exibidas e com licença vigente ou em tolerância. Toda consulta do cliente deve partir dela.

A view `precos_em_promocao` traz o preço de hoje de cada produto em promoção, já com o menor quando há mais de uma. O prazo encerra sozinho, pela data. Quem a usa ainda precisa respeitar os preços escondidos pela loja.

A view `cupons_valendo` diz quais cupons cada loja aceita agora, já conferidos o período, os usos e o plano. `produtos_do_cupom` diz onde cada um vale. `campanhas_no_ar` faz o mesmo com as campanhas.

## Regras que ficam na API

- Limites de produtos publicados, de usuários, de promoções, de cupons, de campanhas, de coleções e de banners, verificados na mesma transação da alteração.
- Permissões da equipe e acesso do dono às lojas da empresa.
- Tags gravadas em minúsculas e sem repetição, mesmo com outra grafia.

## Separação entre lojas

Ver a proposta em [decisoes/0001-banco-compartilhado.md](decisoes/0001-banco-compartilhado.md).
