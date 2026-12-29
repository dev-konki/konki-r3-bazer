# Requisitos

## Funcionalidades

### Empresas e lojas

- **Quem usa:** plataforma e dono
- **O que faz:** a plataforma cadastra empresas e suas lojas. O dono vê todas as lojas da empresa.
- **Regras:**
  - Só o administrador da plataforma cadastra lojas. Não há autocadastro.
  - Uma empresa pode ter várias lojas.
  - Cada loja acessa apenas os próprios produtos.
  - Ao cadastrar uma empresa, o dono é reconhecido pelo e-mail. Se não tiver conta, ela é criada e ele recebe o convite. Se já tiver, a empresa aparece no painel dele, sem novo convite; se o convite anterior ainda estiver pendente, recebe outro.
  - Dono, empresa e loja são gravados juntos: ou tudo, ou nada. Se o envio do convite falhar, o cadastro continua e o convite pode ser reenviado.
  - A plataforma pode trocar o dono da empresa. A troca vale para todas as lojas dela, e o antigo dono perde o acesso na hora. Se o novo dono era da equipe, sai dela, porque já tem acesso total.
  - A plataforma pode desativar uma loja. Ela sai da vitrine, mas o dono continua no painel e nada é apagado.
  - Uma loja nova só aparece na vitrine depois de ter licença.
  - O dono que quer sair escolhe entre transferir a empresa e removê-la. Nos dois casos, pede à plataforma.
    - **Transferir:** é a troca de dono, com a opção de excluir a conta do antigo dono. Ela só é excluída se ele não tiver outra empresa nem loja.
    - **Remover:** apaga a empresa, todas as lojas, produtos, fotos, licenças, faturas e histórico, e as contas de quem fica sem loja nenhuma. Não dá para desfazer, e a tela pede o nome da empresa. O histórico guarda só que aconteceu.
  - Antes de remover, a plataforma pode baixar uma cópia dos dados: um ZIP com tudo o que há da empresa, planilhas de produtos, de licenças e de faturas, e as imagens. Não inclui os clientes que favoritaram. O histórico registra quem a baixou.
  - Quem é da equipe, ou já saiu dela, também pode pedir a exclusão da conta. A plataforma exclui em `/admin/lojistas`. O que a pessoa alterou continua no histórico, sem o nome dela.
  - Um dono não é excluído sem antes decidir o destino da empresa, nem quem administra a plataforma.

### Dados da loja

- **Quem usa:** dono e quem tem a permissão de editar os dados da loja
- **O que faz:** mantém a identificação, os contatos e a localização, e escolhe o que os clientes veem.
- **Regras:**
  - Mudar o nome não muda o endereço da página, para não quebrar links já divulgados.
  - A loja pode se esconder dos clientes sem apagar nada. Isso é separado da desativação, que é da plataforma: uma não desfaz a outra.
  - Também pode esconder os preços e cada contato.
  - O logotipo é opcional. Sem ele, aparece a inicial do nome na cor da loja.
  - A loja pode ter até 6 fotos, da fachada e do interior, em qualquer plano. A primeira é a capa da página.
  - O CNPJ é opcional e tem os dígitos conferidos, inclusive no formato com letras.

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
- **Regras:**
  - Só a plataforma as define. As lojas escolhem entre as existentes.
  - Dois nomes iguais, mesmo com acentos ou maiúsculas diferentes, não são aceitos. O nome de uma subcategoria só não pode repetir dentro da mesma categoria.
  - Uma categoria desligada some da vitrine, com os produtos dela.
  - Só se exclui categoria sem subcategorias, e subcategoria sem produtos.
  - Uma subcategoria pode mudar de categoria, e os produtos a acompanham.

### Produtos

- **Quem usa:** loja
- **O que faz:** cadastra e mantém os produtos da loja.
- **Regras:**
  - Todo produto pertence a uma loja e a uma única subcategoria.
  - O produto pode ter até 10 tags, digitadas livremente. Grafias que só diferem em acento, maiúscula, espaço ou hífen são a mesma tag, e vale a acentuada ou a escolhida pela plataforma.
  - Ao digitar, a loja vê como sugestão as tags da plataforma e as que ela já usa. As de outras lojas não aparecem.
  - Só nome e subcategoria são obrigatórios. Sem preço, a vitrine mostra "Consulte".
  - Todo produto nasce como rascunho.
  - Cada produto tem até 8 fotos, em qualquer plano. A primeira é a principal, e cada uma pode ser ligada a uma opção das variações, como a cor.
  - O endereço da página acompanha o nome até a primeira publicação. Depois não muda, para não quebrar links.
  - Só quem pode publicar exclui um produto publicado.
  - Para publicar, o produto precisa de pelo menos uma foto, e a loja, de licença e de vaga no plano.
  - A publicação tem prazo, em dias, definido pela plataforma. A loja pode tirar o produto antes. No fim do prazo, ele sai da vitrine sozinho. O objetivo é manter a vitrine atual e as lojas atentas ao que publicam.
    - O prazo é de 60 dias, igual para todas as lojas e ajustável pela plataforma. A mudança vale para as próximas publicações e renovações.
    - No fim, o produto libera a vaga no plano e vai para "Prazo encerrado". Nada é apagado, e o endereço continua o mesmo.
    - A renovação abre 7 dias antes do fim, vale para vários produtos de uma vez e exige a permissão de publicar. Editar não estende o prazo.
    - A loja é avisada 7 dias antes, no painel e por e-mail.
    - Fora da vitrine, a página do produto avisa e leva à loja.
    - A renovação conta como publicação recente na mudança para um plano menor.
  - A loja decide se cadastra produtos separados ou um só, indicando as variações (cor, modelo etc.). Cada cadastro conta como 1 produto.
  - Só produtos publicados contam no limite da licença.

### Página da loja

- **Quem usa:** cliente
- **O que faz:** mostra a loja e os produtos dela em uma página individual.
- **Regras:**
  - Os produtos aparecem dos publicados ou renovados mais recentemente aos mais antigos, 24 por página.
  - O que a loja esconde não sai da API: contatos e endereço vêm vazios, e os preços viram "Consulte".
  - Loja escondida, desativada ou sem licença não abre, e a página não diz o motivo.
  - A mensagem do WhatsApp leva o nome do produto, a variação escolhida e o link.

### Busca de produtos

- **Quem usa:** cliente
- **O que faz:** localiza produtos em todas as lojas ou em uma loja específica.
- **Regras:**
  - Procura no nome, marca, referência, tags, categoria e nome da loja, sem depender de acento. Todas as palavras precisam aparecer.
  - Filtros: categoria, subcategoria, loja, bairro, tag e faixa de preço. Só oferece opções que têm produto na vitrine.
  - Quem esconde o preço fica fora do filtro de preço; quem esconde o endereço, fora do filtro de bairro.
  - Os resultados vêm dos publicados ou renovados mais recentemente aos mais antigos, 24 por página.

### Conta do cliente

- **Quem usa:** cliente e plataforma
- **O que faz:** dá ao cliente uma conta própria. Ver, buscar e falar com a loja continuam sem login.
- **Regras:**
  - O cliente cria a conta sozinho e confirma o e-mail. É separada da conta de lojista, mesmo com o mesmo e-mail, e não dá acesso a loja nenhuma.
  - Guardamos só nome, e-mail e datas de cadastro e do último acesso. As lojas não veem esses dados.
  - O cliente pode excluir a conta. Os dados são apagados aqui e no provedor de login, e o histórico dele é limpo em até um dia; a auditoria registra só que aconteceu.
  - A plataforma vê a lista em `/admin/clientes` e pode bloquear. O bloqueio vale na hora.
  - Quem está bloqueado não exclui a própria conta: pede à plataforma, que exclui em `/admin/clientes`.

### Favoritos

- **Quem usa:** cliente
- **O que faz:** guarda produtos e lojas na conta do cliente.
- **Regras:**
  - Exige entrar como cliente. Quem toca no coração sem ter entrado vai para o login e volta à mesma página, com o item salvo.
  - Só dá para salvar o que está na vitrine, até 200 produtos e 200 lojas.
  - O que sai da vitrine continua salvo, à parte, só com o nome. Se voltar, reaparece. Se a loja excluir, some.
  - As lojas não veem quem favoritou.

### Termos de uso

- **Quem usa:** cliente, dono e equipe
- **O que faz:** pede o aceite dos termos e guarda qual versão cada pessoa aceitou, e quando.
- **Regras:**
  - O cliente aceita logo depois de entrar e declara ter 18 anos ou mais. Sem aceitar, não salva favoritos, mas vê os que tem, tira itens e pode excluir a conta.
  - Dono e equipe aceitam antes de abrir o painel. O dono aceita também em nome da empresa. A API recusa as rotas de loja de quem não aceitou.
  - Quem administra a plataforma não precisa aceitar.
  - Uma versão nova pede novo aceite. Os anteriores continuam guardados e somem com a conta.
  - Ver a vitrine, buscar e falar com as lojas não depende de aceite.

### Configurações

- **Quem usa:** administradores da plataforma
- **O que faz:** muda, sem mexer no código, as regras que valem para todos e os dados de quem opera o site.
- **Regras:**
  - Cidade atendida, dias na vitrine (15 a 365) e dias de tolerância da licença (0 a 30).
  - Cobrança: quantos dias antes do fim da licença sai a fatura, e como as lojas pagam.
  - Os prazos valem para as próximas publicações e licenças. As que já existem não mudam.
  - Razão social, CNPJ, endereço, telefone e e-mails de atendimento, denúncias e privacidade. Todos são opcionais e públicos: aparecem no rodapé e nos textos legais. Neles, o que faltar continua entre colchetes.
  - Sem e-mail próprio, denúncias e privacidade usam o de atendimento.
  - O e-mail de atendimento, ou o telefone sem ele, aparece no painel das lojas em "Falar com a plataforma". As respostas aos e-mails do sistema vão para esse endereço.
  - Toda mudança fica no histórico de alterações.
  - O nome, a cor e o logotipo não mudam por aqui: também estão na tela de login, nos e-mails e nos textos.

### Histórico de alterações

- **Quem usa:** administradores da plataforma, em `/admin/auditoria`. Quem modera e as lojas não veem.
- **O que faz:** mostra quem alterou o quê nos painéis, com o valor anterior e o novo.
- **Regras:**
  - Filtros por pessoa, item, loja, assunto e período. Dá para ver só o que aconteceu com um item, mesmo já excluído.
  - Só consulta: ninguém muda nem apaga um registro pela tela.
  - Quem excluiu a conta aparece como "Conta excluída".
  - É guardado por 2 anos. Depois disso, é apagado sozinho.

### Registros de acesso

- **Quem usa:** ninguém pelo sistema; a plataforma os consulta no banco, se uma ordem judicial pedir
- **O que faz:** guarda quando e de onde o site foi usado, como exige o Marco Civil da Internet.
- **Regras:**
  - Só data, hora, IP e porta. Nem a página, nem quem era.
  - Cada conexão é anotada uma vez por minuto. Fotos e arquivos do site não contam.
  - São apagados depois de 6 meses.
  - Com a API fora do ar, o site continua aberto e envia os registros depois.

### Contato

- **Quem usa:** cliente
- **O que faz:** abre uma conversa no WhatsApp da loja sobre o produto.

### Campanhas do site

- **Quem usa:** plataforma e loja
- **O que faz:** a plataforma lança uma campanha para o site todo, e as lojas que quiserem indicam produtos para ela.
- **Regras:**
  - A plataforma define título, texto, espaço, período e o máximo de produtos por loja. Não escolhe os produtos.
  - A participação é opcional, e cada loja indica apenas os próprios produtos.
  - A indicação vale na hora, sem aprovação da plataforma.
  - Aparece no topo ou no meio da página inicial, ou na busca, e tem página e link próprios. O menu do site leva à lista de todas as que estão no ar. Sem nenhum produto na vitrine, não é anunciada.
  - A loja é avisada de uma campanha nova, no painel e por e-mail, e pode dizer que não participa. Pode mudar de ideia enquanto a campanha durar.
  - Diminuir o máximo por loja não tira produtos já indicados. Vale na próxima mudança de cada loja.
  - Indica quem tem a permissão de publicar produtos, seja o dono ou não.

### Campanhas da loja

- **Quem usa:** loja
- **O que faz:** a loja cria campanhas próprias, com período e produtos dela, divulgadas na página da loja e por link.
- **Regras:**
  - Não aparecem no restante do site.
  - Existem ao lado dos banners, que são avisos sem período nem produtos.
  - A disponibilidade e a quantidade dependem do plano. Participar das campanhas do site é livre. Agendadas e pausadas contam; encerradas, não. Zero quer dizer que o plano não as inclui: as que existem ficam guardadas, mas não aparecem.
  - Cria e muda quem tem a permissão de publicar produtos.
  - Tem de 1 a 200 produtos. Os que estão fora da vitrine podem ser escolhidos, mas só aparecem quando publicados.
  - O endereço da página acompanha o título até o começo da campanha. Depois não muda, para não quebrar links.

### Coleções

- **Quem usa:** loja
- **O que faz:** reúne produtos da loja em grupos com nome, descrição e página própria, como "Verão leve".
- **Regras:**
  - Não têm período. Ficam até a loja as esconder ou excluir. Para algo com data, existem as campanhas.
  - Têm de 1 a 200 produtos, e um produto pode estar em várias. Na página, seguem a mesma ordem da loja: os publicados mais recentemente primeiro.
  - Aparecem na página da loja, das mais novas às mais antigas. O início do site mostra até 4, só a mais nova de cada loja.
  - Sem nenhum produto na vitrine, não são anunciadas. Escondidas, nem o link abre.
  - O endereço da página não muda, mesmo que o nome mude, para não quebrar links.
  - Cada plano tem um limite, e as escondidas contam. Zero quer dizer que o plano não as inclui: as que existem ficam guardadas, mas não aparecem.
  - Cria e muda quem tem a permissão de cadastrar e editar produtos.

### Banners e lançamentos

- **Quem usa:** loja
- **O que faz:** mostra avisos no topo da página da loja, com título, texto e imagem opcional, como "Chegou a jaqueta corta-vento". À parte, marca produtos com "Lançamento".
- **Regras:**
  - Os banners não têm período, link nem produtos. Ficam até a loja os esconder ou excluir. Para algo com data ou produtos, existem as campanhas.
  - Aparecem só na página da própria loja, do mais novo ao mais antigo.
  - O texto do banner fica fora da imagem, para dar para ler no celular e com leitor de tela.
  - Cada plano tem um limite, até 20, e os escondidos contam. Zero quer dizer que o plano não os inclui: os que existem ficam guardados, mas não aparecem.
  - Cuida dos banners quem tem a permissão de editar os dados da loja.
  - A marca de lançamento fica no cadastro do produto e não depende do plano. Aparece onde o produto aparecer, até a loja desmarcar.

### Promoções

- **Quem usa:** loja
- **O que faz:** dá desconto, em porcentagem ou reais, na loja toda, em categorias ou em produtos escolhidos, durante um período.
- **Regras:**
  - A vitrine mostra o preço antigo e o novo, e até quando vale. A busca filtra e ordena pelo preço com desconto, e pode mostrar só o que está em promoção.
  - O período inclui o primeiro e o último dia, e dura até um ano. A promoção começa e termina sozinha, e pode ser pausada.
  - Se duas promoções valerem para o mesmo produto, fica o menor preço. Elas não se somam.
  - Por categoria, a loja escolhe categorias inteiras ou só algumas subcategorias. Produtos que entrarem depois também valem.
  - No cadastro, a loja indica se o produto aceita promoções. Quando não aceita, fica fora de todas, inclusive as da loja toda.
  - Produto sem preço não entra em promoção. Também fica de fora aquele em que o desconto não deixaria preço nenhum.
  - Quem esconde os preços não mostra o desconto, e os filtros da busca não o revelam.
  - Cada plano tem um limite de promoções ao mesmo tempo. Agendadas e pausadas contam; encerradas, não. Zero quer dizer que o plano não inclui promoções.
  - Diminuir o limite não tira as que existem, só impede novas. Se o plano deixa de incluir promoções, elas ficam guardadas, mas param de mudar os preços.
  - Criar e mudar promoções exige uma permissão própria, a mesma dos cupons.

### Cupons de desconto

- **Quem usa:** loja e cliente
- **O que faz:** a loja cria códigos de desconto. O cliente informa o código no produto, e ele segue na mensagem do WhatsApp.
- **Regras:**
  - Como não há compra na plataforma, a loja confere o cupom e registra o uso no painel.
  - O cupom pode ter compra mínima, limite de usos, e valer na loja toda, em categorias ou em produtos específicos.
  - Pode aparecer na página da loja ou funcionar só para quem tem o código. Na página do produto, o campo do código só aparece se houver algum cupom valendo para ele.
  - Desconto em reais exige uma compra mínima maior que ele.
  - O mesmo código não se repete na loja, nem entre ela e a plataforma.
  - Se a loja esconde os preços, o cupom mostra só o desconto.
  - A loja decide se o cupom soma com promoções.
  - No cadastro, a loja indica se o produto aceita cupons. Quando não aceita, recusa todos. É uma escolha separada da de promoções.
  - O cupom pode ter limite por pessoa. A loja pede o telefone ao registrar o uso, e os telefones são apagados assim que o cupom vence.
  - A disponibilidade e a quantidade dependem do plano. Os vencidos não contam. Zero quer dizer que o plano não inclui cupons, nem os da plataforma. Se o plano deixa de incluí-los, eles ficam guardados, mas param de valer.
  - Excluir um cupom apaga também os usos dele. Para guardar a contagem, a loja o pausa.
  - A plataforma também cria cupons. Cada loja que tem cupons no plano decide se aceita, e os limites somam todas as lojas. O desconto é pago pela loja. Eles não valem para produtos específicos nem ocupam o limite do plano.
  - A loja é avisada de um cupom novo da plataforma, no painel e por e-mail. Se as condições mudam, ela precisa aceitar de novo.
  - Criar promoções e cupons exige uma permissão própria. Conferir cupom e registrar uso está aberto a toda a equipe.

### Estatísticas da loja

- **Quem usa:** loja
- **O que faz:** mostra quantas vezes a página da loja e as dos produtos foram abertas, quantas vezes os contatos foram tocados, os compartilhamentos e os usos de cupons, com os 5 produtos à frente em cada um.
- **Regras:**
  - Guarda só somas por dia. Não registra cada visita, nem IP, conta, aparelho ou cookie.
  - A mesma pessoa pode contar mais de uma vez. Voltar a uma página sem recarregar o site não conta de novo.
  - Quem entrou como lojista ou administra a plataforma não conta, nem os robôs que se identificam.
  - Só conta o que está na vitrine. As páginas de campanhas e coleções ainda não são contadas.
  - O toque no WhatsApp não quer dizer que a conversa aconteceu.
  - Mostra os últimos 7 dias, 30 dias ou 3 meses (13 semanas), com o dia de hoje. Compara com o período anterior só quando a contagem o cobre inteiro.
  - Excluir um produto apaga os números dele.
  - Vê quem tem a permissão de ver relatórios. Não depende do plano.

### Relatórios da plataforma

- **Quem usa:** plataforma
- **O que faz:** junta os números de todas as lojas: como está hoje, acessos em um período e crescimento em 12 meses.
- **Regras:**
  - **Hoje:** lojas, produtos na vitrine, clientes, lojas por plano, licenças que terminam em 30 dias sem renovação e receita contratada por mês.
  - A receita soma o preço contratado das licenças em vigor, com o de 3 ou 12 meses dividido por mês. Não conta a tolerância nem diz o que foi recebido, que está em Faturas.
  - **Acessos:** as mesmas contagens e os mesmos períodos das estatísticas da loja, com as lojas, os produtos e os cupons da plataforma à frente.
  - **Crescimento:** total de lojas, produtos e clientes no fim de cada mês. O que foi excluído não aparece, nem nos meses em que existia.
  - Não mostra dados de clientes, só quantos são.

### Moderação

- **Quem usa:** quem modera e quem administra a plataforma; qualquer pessoa denuncia; a loja responde
- **O que faz:** recebe denúncias, confere os produtos publicados e organiza a análise de cada caso, com prazo e responsável.
- **Quem modera:**
  - É um papel da plataforma, separado do administrador. Só abre a área de moderação: não vê clientes, planos nem licenças.
  - O administrador convida e remove moderadores, e também pode moderar. Quem sai perde o acesso na hora, e os casos dele voltam para a fila.
  - Ninguém trata casos nem confere produtos de uma loja em que trabalha, nem o administrador.
- **Denúncia:**
  - De um produto ou de uma loja que estejam no site, sem precisar de conta. O e-mail é opcional, serve só para contar o resultado e é apagado depois.
  - A moderação não vê o e-mail, e a loja não sabe que houve denúncia nem de quem.
  - Denúncias do mesmo produto, ou da mesma loja, entram no mesmo caso enquanto ele está aberto.
- **Casos:**
  - Ordem da fila: urgentes, depois os de prazo mais curto. O prazo é de 5 dias úteis, ou 1 nos urgentes: produto proibido, conteúdo ofensivo e exposição de pessoas. Feriados contam como dia útil.
  - Uma pessoa por vez: quem assume tira o caso da fila. Ela pode devolver, passar para outra ou encaminhar à administração, que redistribui quando quiser.
  - Tudo fica no histórico do caso, com anotações internas.
- **Decisões:**
  - Pedir correção: a loja tem 5 dias úteis para responder, e nada sai do ar enquanto isso. Se ela não responder, quem está com o caso decide.
  - Tirar o produto da vitrine: some para os clientes, e a loja não o publica de novo até ser liberado.
  - Tirar a loja do ar: só a administração.
  - Encerrar sem problema ou como corrigido. Isso libera um produto que estava retirado, e a loja decide se o publica.
  - Um caso encerrado pode ser reaberto.
- **Loja:** recebe o pedido ou a decisão com o motivo, no painel e por e-mail. Pode contestar uma vez; o caso volta para a fila, para outra pessoa poder analisar. Não vê quem analisou.
- **Conferência:** todo produto publicado entra em uma lista para ser olhado, sem deixar de aparecer. Volta a ela se mudar de nome, texto, marca, características ou se ganhar uma foto.
- **Guarda:** casos encerrados são apagados depois de 2 anos, menos os de produtos ainda retirados.

### Planos

- **Quem usa:** plataforma
- **O que faz:** cadastra os planos, com nome, preço, período de cobrança (mês, trimestre ou ano) e limites de produtos publicados, de usuários, de promoções, de cupons, de campanhas próprias, de coleções e de banners.
- **Regras:**
  - O limite de usuários não conta o dono.
  - Um plano não é excluído, só desativado: deixa de ser oferecido, mas continua valendo para quem já o tem.
  - Mudar um limite vale na hora para as lojas que já têm o plano. Diminuir não apaga nada, só impede novos produtos, usuários, promoções, cupons, campanhas, coleções e banners.
  - Mudar o preço ou o período não afeta quem já contratou: a loja mantém o valor contratado até a renovação.

### Licenças

- **Quem usa:** plataforma
- **O que faz:** contrata, renova e ajusta o plano de cada loja. O plano define quantos produtos publicados e usuários ela pode ter; também quantas promoções, cupons, campanhas próprias, coleções e banners.
- **Regras:**
  - A primeira licença começa hoje ou em uma data de até um ano à frente. A duração é o período de cobrança do plano.
  - A renovação usa o preço atual do plano e começa no dia seguinte ao fim da licença, mesmo se feita na tolerância. Depois da tolerância, começa hoje.
  - Na renovação dá para trocar de plano. Um plano desativado só pode ser renovado por quem já o tem.
  - Só uma licença futura por vez.
  - A plataforma pode mudar o fim e a tolerância da última licença. Para trocar de plano no meio do período, encerra a atual e contrata outra.
  - Uma licença contratada por engano pode ser desfeita no mesmo dia ou antes de começar.
  - Quem trabalha na loja vê o uso e a situação da licença. O preço e o histórico, só o dono e quem edita os dados da loja.
  - Ao vencer, a loja tem 7 dias de tolerância. A plataforma muda o padrão das próximas licenças em `/admin/configuracoes`, e o de cada licença, de 0 a 30.
  - Depois da tolerância, a página e os produtos ficam escondidos. Nada é apagado, e tudo volta com a renovação.

### Faturas

- **Quem usa:** plataforma, em `/admin/faturas`; dono e quem edita os dados da loja veem as dela em `/painel/[loja]/faturas`
- **O que faz:** cobra as licenças. A loja paga online, na página da empresa de pagamentos, ou por fora, e aí a plataforma registra o pagamento (baixa manual). A licença nasce do pagamento.
- **Regras:**
  - A fatura da renovação sai sozinha 15 dias antes do fim da licença (de 1 a 20, em `/admin/configuracoes`), no mesmo plano, e vence no último dia dela. Não sai para plano gratuito, loja desativada, licença já renovada ou depois da tolerância.
  - O valor e o período são os do plano no dia da emissão, e não mudam depois.
  - A plataforma também emite à mão: primeira licença, volta de uma loja ou renovação em outro plano. Um plano gratuito não tem fatura.
  - Só uma fatura aberta por loja. Com ela aberta, a licença não pode ser contratada por fora.
  - Registrar o pagamento pede a data e a forma, e cria a licença na hora: no dia seguinte ao fim da atual, mesmo na tolerância, ou hoje, se a loja estiver sem licença. A observação só a plataforma vê.
  - O pagamento online exige o CNPJ da loja. Confirmado, registra-se sozinho, também com a fatura atrasada, e cria a licença do mesmo jeito. Detalhes em [pagamentos.md](pagamentos.md).
  - Quando a fatura muda ou deixa de estar aberta, o link de pagamento antigo é cancelado.
  - Pagamento em dobro, menor que a fatura, devolvido ou contestado fica no alto de `/admin/faturas` até a plataforma decidir. O sistema não devolve dinheiro nem tira licença sozinho.
  - No atraso nada muda na licença: valem os dias de tolerância, e depois a loja sai da vitrine. Paga a fatura, ela volta.
  - Um pagamento registrado por engano pode ser desfeito enquanto a licença puder. O que foi pago online, só depois de devolvido: a licença é apagada, e a fatura volta a ficar aberta.
  - Uma fatura cancelada não volta sozinha, a menos que o fim da licença mude.
  - O vencimento pode mudar, até 90 dias à frente. Se vencia no fim da licença, acompanha quando esse fim muda.
  - As instruções para pagar por fora ficam em `/admin/configuracoes` e só aparecem para as lojas, no painel. Os e-mails levam até lá, sem dados de pagamento.
  - A nota fiscal é emitida fora do sistema.

### Avisos da loja

- **Quem usa:** dono e equipe da loja
- **O que faz:** mostra no painel o que pede atenção agora e avisa por e-mail dos prazos.
- **Avisos:**
  - Fatura aberta, para o dono: quando sai, 7 dias antes do vencimento, no dia e no atraso. Entra no lugar do aviso da licença.
  - Licença perto do fim, sem fatura, para o dono: 30 dias antes (menos no plano mensal), 7 dias antes e no dia. No painel, continua depois de vencida.
  - Produtos nos últimos 7 dias do prazo, para o dono e quem publica.
  - Escolha do que fica no plano menor, para o dono e quem publica: quando a troca é marcada e 7 dias antes. Some depois da escolha.
  - 90% dos produtos do plano na vitrine, para o dono, só no painel.
  - Pedidos e decisões da moderação, para quem publica ou, quando são da loja, para quem edita os dados dela.
- **Regras:**
  - Um aviso some do painel quando é resolvido.
  - No máximo um e-mail por dia para cada pessoa em cada loja, entre 8h e 20h de Brasília. O mesmo aviso não se repete.
  - Não recebe e-mail quem nunca entrou, quem está bloqueado e quem é de loja desativada, menos os da moderação.
  - Se o envio falha, a rodada da hora seguinte tenta de novo.

## Perguntas em aberto

1. Quantos dias de tolerância? _Implementado: 7, com o padrão ajustável em `/admin/configuracoes` e em cada licença._
2. O dono conta no limite de usuários? _Proposta: não._
3. Quais permissões o dono pode dar? _Implementado: editar produtos, publicar produtos, editar os dados da loja, criar promoções e cupons, gerenciar a equipe e ver relatórios._
4. O que acontece se a loja mudar para uma licença menor que a quantidade de produtos publicados? _Decidido: os produtos publicados são revisados, e a loja escolhe quais continuam publicados. Os demais ficam despublicados, sem perder nada. Se ela não escolher até o plano menor começar, ficam no ar os publicados mais recentemente, até o limite. A loja é avisada e pode trocar a seleção até lá; depois, tira um e publica outro. Só entram na conta os produtos cujo prazo chega ao começo do plano menor. Diminuir o limite de um plano em uso não tira produtos de ninguém._
5. As tags são livres? **Sim, digitadas pela loja.** O sistema junta as grafias da mesma tag.
6. A busca considera cidade ou distância? _Decidido: nenhuma das duas. A plataforma atende uma única cidade, definida em `/admin/configuracoes`, e a expansão para outras está fora do escopo._
7. A página da loja fica em um caminho (`/lojas/nome`), subdomínio ou domínio próprio? _Proposta: caminho._
8. Quais são os tipos de licença, com limites e preços?

### Levantadas pelo protótipo

9. Existe aprovação de lojas se só a plataforma as cadastra? Ou haverá autocadastro?
10. A plataforma analisa os produtos antes de publicar? _Decidido: não. O produto aparece na hora, e a moderação o confere depois._
11. As lojas poderão ter categorias personalizadas? Hoje a regra diz que só a plataforma as define.
12. Como a página inicial vai destacar as melhores lojas e os melhores produtos? _Será trabalhada de outra forma. Os destaques escolhidos à mão, que havia no protótipo, saíram. Até lá, a plataforma destaca com as campanhas do site._
13. Quantas campanhas, promoções, cupons, coleções e banners cada plano permite? _Todos já têm um limite por plano, ajustável em `/admin/planos`. Faltam os números de verdade._
