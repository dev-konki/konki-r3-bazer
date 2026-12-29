# Textos legais

Propostas iniciais, feitas a partir do que o sistema faz em 28/12/2026. **Não são parecer jurídico.** Já aparecem no site, com o aviso de proposta inicial, e só valem para o público depois da revisão de um advogado.

- [Termos de uso](../../frontend/app/textos/termos-de-uso.md), em `/termos`
- [Política de privacidade](../../frontend/app/textos/politica-de-privacidade.md), em `/privacidade`

Os textos descrevem a primeira versão, as promoções, os cupons, as campanhas, as coleções, os banners, as estatísticas da loja, a moderação e as faturas, pagas online pelo Asaas ou por fora do site.

## Como mudar um texto

1. Edite o arquivo em `frontend/app/textos/`. Ele é a única cópia. Os nomes entre colchetes que o sistema preenche estão em `frontend/app/utils/plataforma.ts`.
2. Se a mudança for importante, troque a data em `backend/internal/termos/termos.go` e em `frontend/app/utils/termos.ts`. Todos precisam aceitar de novo ao voltar. Um teste confere se as duas são iguais.
3. Avise por e-mail quem tem conta. O sistema ainda não faz isso.

Ao fim da revisão, tire o aviso de proposta inicial de `frontend/app/components/TextoLegal.vue`.

## 1. Pendências no sistema

Pontos em que o sistema ainda não cumpre o que o texto diz ou a lei pede.

1. **A limpeza das contas excluídas precisa rodar todo dia em produção.** O Zitadel mantém no histórico o nome, o e-mail, a senha cifrada e o IP de quem excluiu a conta. `task identidade:limpar` apaga isso, mas ainda não é executado sozinho. As cópias de segurança guardam os dados até serem substituídas.
2. **Os registros de acesso dependem da hospedagem.** O sistema já guarda data, hora, IP e porta por 6 meses, como manda o Marco Civil da Internet (art. 15). Em produção, o proxy precisa informar o IP real, ou todos os registros sairão com o endereço dele. Não há tela para consultá-los. Se uma autoridade pedir que sejam guardados por mais tempo, é preciso copiá-los antes do fim do prazo. Conferir também se a hospedagem guarda outros registros.
3. **Excluir uma empresa apaga também as licenças, as faturas e o histórico.** A proposta é guardar os dados fiscais por 5 anos fora do site. Eles precisam ser copiados antes: "Baixar cópia dos dados", em `/admin/lojas/[id]`, inclui as licenças e as faturas.
4. **Dois prazos dependem de alguém.** O histórico de alterações é apagado sozinho depois de 2 anos. Já a remoção de lojas sem licença há 12 meses, com aviso 30 dias antes, é feita à mão. Os registros de login do Zitadel de quem continua com conta não têm prazo.
5. **A conta de cliente nasce antes do aceite.** O cadastro é feito na tela do Zitadel, e o aceite vem logo depois, no site. Quem não aceita não salva favoritos, mas a conta existe até ser excluída.
6. **As imagens de um produto retirado continuam acessíveis** para quem tem o endereço delas. A página e as listas deixam de mostrá-las. Os dias úteis da moderação não descontam feriados.
7. **Excluir uma empresa não apaga o cadastro dela no Asaas.** As cobranças abertas são canceladas, mas o nome e o CNPJ da loja continuam lá, junto do que foi pago. Se for preciso apagar, é no site do Asaas.
8. **O cliente não vê a razão social nem o CNPJ da loja.** O CNPJ é opcional e só aparece no painel.

## 2. Dados e decisões da empresa

Falta informar. O que está entre colchetes nos textos:

- Em `/admin/configuracoes`, que preenche os textos sozinho: razão social, CNPJ, endereço, telefone e e-mails de atendimento, denúncias e privacidade (pode ser um só). A cidade, o endereço do site e a tolerância das licenças já vêm do sistema
- Nos próprios textos: o foro e o encarregado de dados, se houver
- Hospedagem, e-mail e cópias de segurança: empresa e país de cada um. Se algum ficar fora do Brasil, explicar a transferência
- Duração dos cookies da tela de login, conferida em produção

Propostas que a empresa precisa confirmar:

| Assunto | Proposta |
|---|---|
| Idade mínima | 18 anos, declarada no aceite |
| Aceite das lojas | No primeiro acesso ao painel. O dono aceita em nome da empresa |
| Pagamento | Fatura no painel, 15 dias antes do fim da licença; paga online pelo Asaas ou por fora, com nota fiscal. Pagamento em dobro é devolvido |
| Cancelamento e remoção | Sem multa e sem devolução. Se a Konki encerrar o serviço, devolve a parte não usada |
| Troca do dono e remoção | A pedido do dono, pelo e-mail da conta, ou de um representante legal, com documento |
| Divulgação | A Konki pode usar o conteúdo das lojas, salvo se a loja pedir que não |
| Histórico de alterações | 2 anos |
| Loja sem licença | 12 meses, e aviso 30 dias antes de apagar |
| Dados fiscais | 5 anos, fora do site |
| Telefones dos cupons | Apagados em até 1 dia depois do fim do cupom |
| Cópias de segurança | Substituídas em até 30 dias |
| Resposta a denúncias | 5 dias úteis; 1 dia útil para produto proibido, conteúdo ofensivo ou exposição de pessoas |
| Correção pedida a uma loja | 5 dias úteis |
| Denúncias e análises | 2 anos depois da decisão |
| Aviso antes de desativar uma loja | 5 dias, salvo urgência |
| Pedidos sobre dados pessoais | 15 dias |
| Aviso de mudança nos termos | 15 dias |

## 3. Perguntas para o advogado

1. Os termos das lojas ficam neste documento ou em um contrato separado?
2. As bases legais da política estão corretas, em especial o legítimo interesse para o histórico de alterações?
3. A empresa se enquadra como agente de pequeno porte (Resolução CD/ANPD nº 2/2022), com dispensa de encarregado e prazos maiores?
4. O que o ECA Digital (Lei nº 15.211/2025, em vigor desde 17/03/2026) exige de um site aberto que também mostra moda infantil? Basta limitar a conta a maiores de 18 anos sem perguntar a idade?
5. O que a decisão do STF sobre o art. 19 do Marco Civil (Temas 533 e 987, com teses ajustadas em junho de 2026) exige da Konki: o canal de denúncias, os prazos e as regras de moderação que propusemos bastam? A denúncia sem identificação pode ser aceita em todos os casos?
6. A Konki precisa mostrar a razão social e o CNPJ de cada loja, mesmo sem vender pelo site?
7. O que pode limitar a responsabilidade da Konki perante as lojas, e qual foro usar?
8. Os prazos propostos acima estão corretos?
9. Nos cupons com limite por pessoa, a loja anota o telefone de quem usa, e ele é apagado quando o cupom vence. O legítimo interesse basta, ou é preciso pedir autorização? A loja é a controladora desse dado, e a Konki, a operadora?
10. As estatísticas guardam só totais por dia, sem nada de quem visitou. Está certo tratá-las como dados que não são pessoais, sem pedir autorização?
11. A devolução de um pagamento online, a contestação no cartão e a suspensão da licença nesses casos estão bem descritas? Hoje os termos só tratam do pagamento em dobro.
12. O aceite por uma caixa de seleção basta para as lojas, ou é preciso um contrato assinado?
