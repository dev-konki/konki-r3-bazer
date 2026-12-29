# Telas

> As telas marcadas com _(protótipo)_ são propostas, com dados fictícios de `frontend/app/mocks/dados.ts`. Elas ficam escondidas: fora do menu, e o endereço responde "não encontrado". Para vê-las em desenvolvimento, ponha `PROTOTIPO=true` no `.env` e rode `docker compose up -d frontend`. Nelas, as alterações valem até recarregar a página, e nada chega à API. A lista está em `frontend/nuxt.config.ts`.

Os painéis pedem login. As contas de teste estão em [contas-de-teste.md](contas-de-teste.md); cada uma vê só o que pode. Com o protótipo ligado, as partes propostas do painel da loja só aparecem nas quatro lojas de teste, que também existem nos dados fictícios.

O topo do site é uma faixa só, com o logotipo, o menu, a busca e os ícones da conta e dos favoritos. O menu tem Campanhas, as categorias com produtos na vitrine, Lojas e, no fim e em vermelho, Promoções. No computador, cada categoria abre um painel da largura da página, com as suas subcategorias, as promoções dela e fotos. No celular e no tablet, o botão de menu abre as categorias em sanfona, e o site tem uma barra de atalhos embaixo, os filtros da busca abrem em uma janela, e a página do produto troca a barra pelo preço com o botão do WhatsApp. Nos painéis, a barra de atalhos traz o que mais se usa em cada área, com o cadastro de produto no meio, e o resto abre no menu lateral. Nos formulários longos, o botão de salvar fica sempre à vista. Nas listas, as ações menos usadas ficam no botão de três pontos.

## Cliente

| Endereço | Tela |
|---|---|
| `/` | Início: campanhas do site, atalhos das subcategorias com a foto de um produto e uma chamada para `/lojas`. Produtos, lojas e coleções não são listados aqui. Destaques e mais vistos ficam para a segunda versão |
| `/buscar` | Busca por nome, marca, referência e tags, com filtros de categoria, preço, promoção, loja, bairro e tag, e ordem por data ou preço |
| `/lojas` | Lojas por nome, segmento e bairro |
| `/lojas/[loja]` | Página da loja: capa, fotos, contatos, banners, campanhas, cupons públicos, coleções e produtos, com filtro por subcategoria. As avaliações voltam na segunda versão |
| `/lojas/[loja]/[produto]` | Fotos, preço com a promoção, campo de cupom, variações, características, contatos e compartilhar. Se o produto saiu da vitrine, avisa e leva à loja |
| `/campanhas` | Campanhas do site que estão no ar, pelo menu. As das lojas ficam na página de cada uma |
| `/campanhas/[campanha]` | Produtos de uma campanha do site |
| `/lojas/[loja]/campanhas/[campanha]` | Produtos de uma campanha da loja |
| `/lojas/[loja]/colecoes/[colecao]` | Produtos de uma coleção |
| `/denunciar` | Denúncia de um produto ou de uma loja, sem precisar de conta |
| `/favoritos` | Produtos e lojas salvos, com o que saiu da vitrine à parte. Exige entrar como cliente |
| `/entrar` | Escolha entre entrar como cliente ou como lojista. O login, o cadastro e a recuperação de senha ficam no Zitadel |
| `/conta` | Dados do cliente, sair e excluir a conta |
| `/aceite` | Aceite dos termos de uso: do cliente, depois de entrar; do lojista, antes de abrir o painel |
| `/termos`, `/privacidade` | Textos legais, ainda como proposta inicial. Ver [juridico/](juridico/README.md) |

## Loja

| Endereço | Tela |
|---|---|
| `/painel` | Lojas do dono, com uso e situação da licença. Com uma loja só, abre direto o início dela |
| `/painel/[loja]` | Início: avisos, atalhos, números de 7 dias e uso do plano |
| `/painel/[loja]/produtos` | Produtos: publicar, destacar, ordenar, duplicar, excluir e alterar vários |
| `/painel/[loja]/produtos/[id]` | Cadastro e edição, com fotos, tags, características e variações (`novo` para cadastrar) |
| `/painel/[loja]/colecoes` | Coleções da loja: criar, editar, esconder e excluir |
| `/painel/[loja]/produtos/revisao` | Escolha dos produtos que ficam quando começa um plano menor |
| `/painel/[loja]/imagens` | _(protótipo)_ Imagens e armazenamento |
| `/painel/[loja]/importar` | _(protótipo)_ Importação com conferência de erros, e exportação em CSV |
| `/painel/[loja]/dados` | Logotipo, fotos, identificação, contatos e localização da loja |
| `/painel/[loja]/banners` | Banners da loja: criar, editar, pôr imagem, esconder e excluir |
| `/painel/[loja]/campanhas` | Campanhas próprias da loja, e indicação de produtos para as campanhas do site |
| `/painel/[loja]/promocoes` | Promoções por período, na loja toda, por categoria ou em produtos escolhidos |
| `/painel/[loja]/cupons` | Conferência e registro de uso; criação de cupons e adesão aos da plataforma, para quem tem permissão |
| `/painel/[loja]/publicacao` | Se a loja aparece e o que o cliente vê dela |
| `/painel/[loja]/estatisticas` | Visitas, contatos, compartilhamentos e usos de cupons, em 7 dias, 30 dias ou 3 meses, com os produtos mais vistos |
| `/painel/[loja]/equipe` | Convites, perfis e permissões |
| `/painel/[loja]/plano` | Uso, situação e histórico das licenças |
| `/painel/[loja]/faturas` | A fatura aberta, com o pagamento online e como pagar por fora, e as anteriores |
| `/painel/[loja]/avisos` | O que pede atenção agora: fatura, licença, prazo dos produtos, troca de plano, limite, cupons da plataforma, campanhas do site e moderação |
| `/painel/[loja]/moderacao` | Pedidos e decisões da moderação, com resposta e contestação |
| `/painel/[loja]/suporte` | _(protótipo)_ Atendimentos |

## Plataforma

| Endereço | Tela |
|---|---|
| `/admin` | Início: o que espera decisão, atalhos e números de hoje |
| `/admin/resumo` | _(protótipo)_ Resumo |
| `/admin/lojas` | Lojas, com busca e situação |
| `/admin/lojas/nova` | Cadastro de loja, em empresa nova ou existente |
| `/admin/lojas/[id]` | Situação, licenças, empresa, convite e troca do dono, cópia dos dados e exclusão da empresa, e dados da loja |
| `/admin/lojistas` | Donos e equipes, com busca, vínculos e exclusão da conta |
| `/admin/clientes` | Clientes, com busca, bloqueio e exclusão |
| `/admin/usuarios` | _(protótipo)_ Donos, equipes e administradores |
| `/admin/produtos` | _(protótipo)_ Produtos de todas as lojas, denunciados e duplicados |
| `/admin/suporte` | _(protótipo)_ Atendimentos e comunicados |
| `/admin/planos` | Planos, limites, preços e periodicidade |
| `/admin/licencas` | Vencimentos de todas as lojas |
| `/admin/faturas` | Faturas de todas as lojas, com totais, emissão, registro de pagamento, mudança de vencimento e cancelamento, e os pagamentos online que esperam uma decisão |
| `/admin/funcionalidades` | _(protótipo)_ Situação de cada funcionalidade e planos que a incluem |
| `/admin/campanhas` | Campanhas do site por espaço e período, com as lojas participantes; consulta das campanhas das lojas |
| `/admin/descontos` | Cupons da plataforma, e consulta das promoções e dos cupons das lojas |
| `/admin/relatorios` | Números de hoje, lojas por plano, acessos no período e crescimento em 12 meses |
| `/admin/categorias` | Categorias, subcategorias e tags sugeridas |
| `/admin/auditoria` | Quem alterou o quê, com valor anterior e novo, e filtros por pessoa, item, loja, assunto e período |
| `/admin/configuracoes` | Regras (cidade, dias na vitrine e tolerância das licenças), cobrança (antecedência da fatura e como pagar) e dados e contatos da empresa que opera o site |

## Moderação

Abre para quem modera e para quem administra. Quem só modera não abre `/admin`.

| Endereço | Tela |
|---|---|
| `/moderacao` | Leva a `/moderacao/fila` |
| `/moderacao/fila` | Casos sem responsável, na ordem em que devem ser tratados |
| `/moderacao/meus` | Casos de quem está usando, inclusive os que esperam uma loja |
| `/moderacao/encaminhados` | Casos que só a administração decide. Só administradores |
| `/moderacao/andamento` | O que cada pessoa da equipe está tratando |
| `/moderacao/encerrados` | Decisões, com filtro por motivo e decisão |
| `/moderacao/casos/[id]` | Um caso: produto ou loja, denúncias, ações e histórico |
| `/moderacao/conferir` | Produtos publicados que ninguém conferiu desde a última mudança |
| `/moderacao/equipe` | Convite, remoção e volume de casos de cada moderador. Só administradores |

## Como o acesso é decidido no protótipo

1. Funcionalidade desligada na plataforma não abre para ninguém.
2. Depois vale a exceção da loja, se houver.
3. Sem exceção, vale o plano. As experimentais só abrem por exceção.
4. Os limites seguem a mesma ordem: exceção da loja, depois plano.
5. As permissões da pessoa valem por cima disso.

## Ainda não funciona de verdade

- Bloqueio de acesso e sessões em `/admin`
- Envio de e-mails, fora convite e recuperação de senha
- Exclusão automática dos telefones quando o cupom vence
- Imagens das campanhas
- Importação de `.xlsx` (só CSV)
- Categorias personalizadas por loja (existe só o limite)
- Lojas e produtos novos não abrem por link direto, porque somem ao recarregar
