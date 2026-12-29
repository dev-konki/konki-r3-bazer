# TODO

Funcionalidades pendentes, na ordem em que serão feitas. As regras de cada uma estão em [docs/requisitos.md](docs/requisitos.md), e a divisão em versões, em [docs/visao-geral.md](docs/visao-geral.md).

Um item só é marcado quando funciona com dados reais e tem testes no backend. Até lá, as telas usam os dados fictícios do protótipo. Toda alteração feita em um painel grava a auditoria.

## Pronto

- [x] Base: banco, migrações, API e ambiente em containers
- [x] Login de lojistas e clientes pelo Zitadel
- [x] Equipe da loja: convites, perfis, permissões e bloqueio
- [x] Registro de auditoria
- [x] Contas independentes do provedor de login

## Primeira versão

### 1. Fechar o login

- [x] Testar de novo o convite de lojista, com a confirmação de e-mail ligada
- [x] Colocar o nome, as cores e o logotipo da Konki nas telas do Zitadel
- [x] Levar a branch `feature/login` para a `main`

### 2. Administração da plataforma

- [x] Categorias e subcategorias
- [x] Planos, com os limites de produtos e de usuários
- [x] Empresas e lojas, com o convite do dono
- [x] Licenças: início, renovação com o preço atual do plano, e tolerância de 7 dias, ajustável

### 3. Administração da loja

- [x] Lojas do dono, com uso e situação da licença
- [x] Dados da loja: identificação, contatos, localização e exibição
- [x] Armazenamento de imagens no RustFS ([decisão 0004](docs/decisoes/0004-imagens-no-rustfs.md))
- [x] Produtos: cadastro, edição, tags e variações
- [x] Tags sugeridas pela plataforma
- [x] Fotos dos produtos
- [x] Logotipo da loja
- [x] Fotos da loja
- [x] Publicação, com o limite do plano e prazo na vitrine: 60 dias, ajustável, com renovação nos últimos 7 ou depois do fim
- [x] Revisão dos publicados ao mudar para um plano menor: a loja escolhe quais ficam; sem escolha, ficam os publicados mais recentemente

### 4. Vitrine

- [x] Página da loja
- [x] Página do produto, com contato pelo WhatsApp
- [x] Busca em todas as lojas ou em uma só, com filtros, sem cidade nem distância: a plataforma atende uma única cidade
- [x] Página inicial, só com o que é da primeira versão

### 5. Avisos da loja

- [x] Vencimento da licença, no painel e por e-mail
- [x] Limites perto do fim, no painel
- [x] Produtos perto do fim do prazo na vitrine, no painel e por e-mail, 7 dias antes
- [x] Escolha dos produtos ao mudar para um plano menor, no painel e por e-mail

### 6. Clientes

- [x] Conta do cliente, em tabela própria: o bloqueio vale na hora
- [x] Minha conta, com exclusão
- [x] Clientes na administração, com busca e bloqueio
- [x] Favoritos: produtos e lojas, com login
- [x] Exclusão de um cliente pela plataforma, a pedido dele

A versão `v0.1.0` marca as etapas 1 a 6 prontas. Falta a publicação.

### 7. Publicação

- [x] Esconder as telas que ainda são protótipo. Em desenvolvimento, `PROTOTIPO=true` no `.env` volta a mostrá-las
- [x] Rascunho dos termos de uso e da política de privacidade, em [docs/juridico](docs/juridico/README.md)
- [x] Aceite dos termos de uso, por clientes e lojistas, com a versão guardada
- [x] Prazos de guarda propostos, com o histórico de alterações apagado depois de 2 anos
- [x] Apagar do histórico do Zitadel os dados de quem excluiu a conta (`task identidade:limpar`)
- [x] Registros de acesso, guardados por 6 meses
- [x] Saída de lojistas: transferir a empresa, removê-la com todos os dados, ou excluir a conta de alguém da equipe
- [x] Cópia dos dados da empresa antes da remoção
- [ ] Preencher os dados da empresa nos textos e confirmar as propostas _(depende da empresa)_
- [x] Textos em `/termos` e `/privacidade`, com os links do rodapé e o aviso de proposta inicial
- [ ] Revisão dos textos por um advogado, logo antes de publicar. Depois, tirar o aviso de proposta inicial
- [ ] Cadastrar os planos de verdade em `/admin/planos` _(definir tipos, limites, inclusive de promoções, cupons, campanhas, coleções e banners, e preços)_
- [ ] Informar a cidade atendida, os dados e contatos da empresa e, se houver, como as lojas pagam por fora em `/admin/configuracoes`
- [ ] _(espera a VPS)_ Hospedagem, HTTPS, segredos e servidor de e-mail da produção
- [ ] _(espera a VPS e a conta aprovada)_ Asaas em produção: chave, chave Pix e webhook, pela lista de [docs/pagamentos.md](docs/pagamentos.md)
- [ ] Rodar `task identidade:limpar` todo dia em produção
- [ ] Proxy da produção: informar o IP e a porta reais e ligar `NUXT_ATRAS_DE_PROXY`. Conferir em `registros_de_acesso`
- [ ] Proxy da produção: limitar os pedidos por IP. As contagens de visitas e as denúncias são abertas a qualquer um
- [x] RustFS: chave de serviço para a API, com acesso só às imagens
- [ ] RustFS: conferência dos avisos de segurança, logo antes de publicar
- [x] Backup dos dois bancos, o nosso e o do Zitadel, e das imagens, com teste e restauração ([docs/backup.md](docs/backup.md))
- [ ] Rodar `task backup` todo dia em produção, com aviso de falha e cópia cifrada fora do servidor

## Segunda versão

- [x] Promoções da loja, com limite por plano em `/admin/planos`
- [x] Cupons da loja e da plataforma, com limite por plano e telefones apagados quando o cupom vence
- [x] Campanhas da loja, com limite por plano, e do site, com participação livre
- [x] Coleções da loja, com limite por plano
- [x] Banners da loja, com imagem e limite por plano, e marca de lançamento nos produtos
- [x] Estatísticas da loja, só com somas por dia
- [x] Relatórios da plataforma: hoje, acessos e crescimento
- [x] Moderação: papel de moderador, denúncias, fila de casos com prazo e responsável, conferência de produtos, resposta e contestação da loja
- [x] Configurações da plataforma: tolerância das licenças, e dados e contatos da empresa no site, nos textos legais e nos e-mails
- [x] Tela de auditoria, com filtros e valores anterior e novo
- [x] Faturas das licenças: emissão automática antes do fim, baixa manual que renova a licença e avisos à loja
- [x] Pagamento online das faturas pelo Asaas, com gateway substituível ([docs/pagamentos.md](docs/pagamentos.md))
- [x] Visual com daisyUI, pensado primeiro para o celular, no site, nos painéis, no login e nos e-mails
- [ ] Testar o pagamento online no Sandbox do Asaas: Pix, boleto, cartão, devolução e contestação _(espera a conta e a chave)_
- [ ] Decidir troca de plano no meio do período e quem emite a nota fiscal, e como. O Asaas também emite

## Mais adiante

- [ ] Preferências, buscas salvas e histórico do cliente
- [ ] Avaliações de lojas
- [ ] Importação e exportação de produtos
- [ ] Suporte dentro do sistema

## Sem versão definida

Ainda não estão na divisão em versões:

- [ ] Administradores convidados pela tela, em `/admin/usuarios` (hoje, por `task identidade:admin`). Os moderadores já são, em `/moderacao/equipe`
- [ ] Moderação: resumo por e-mail para a equipe e feriados no cálculo do prazo
- [ ] Funcionalidades por plano, com exceções por loja
- [ ] Escolha do que aparece na página da loja
- [ ] Produtos: ordem no catálogo, destaque, duplicar, mudar vários de uma vez e código (SKU) por variação
