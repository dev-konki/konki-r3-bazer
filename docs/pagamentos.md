# Pagamento online

As lojas pagam as faturas das licenças na página do gateway, a empresa que processa os pagamentos. O primeiro é o [Asaas](https://docs.asaas.com). Os motivos do desenho estão na [decisão 0003](decisoes/0003-cobranca-independente-do-gateway.md).

Sem configurar nada, o pagamento online fica desligado, e as faturas são pagas por fora, com registro manual.

## Como funciona

1. No painel, em Faturas, a loja clica em "Pagar online". A cobrança é criada no gateway nesse momento, e o pagamento abre em outra aba. Cliques seguintes abrem a mesma cobrança.
2. A loja escolhe como pagar entre as formas ligadas na nossa conta do gateway. Dados de cartão nunca passam por nós.
3. O gateway avisa o site. A API guarda o aviso, pergunta ao gateway como está a cobrança e, se foi paga, dá a baixa na fatura e cria a licença.
4. Se o aviso não chegar, a tela confere quando a loja volta a ela, e a API confere as cobranças abertas a cada 12 horas.

O que mandamos ao gateway: razão social (ou o nome), CNPJ, código da loja, número da fatura, plano, valor e vencimento. A loja precisa ter o CNPJ em Dados da loja. O gateway não avisa a loja por conta própria: os avisos são nossos.

Se a fatura for paga por fora, cancelada, tiver o vencimento mudado ou sumir com a empresa, a cobrança aberta é cancelada no gateway em cerca de um minuto.

### O que espera uma decisão

O sistema não devolve dinheiro nem tira licença sozinho. Estes casos aparecem no alto de `/admin/faturas`:

| Caso | O que houve |
|---|---|
| Pagamento sem licença | Pagou online, mas a fatura já não estava aberta (paga em dobro, por exemplo) ou a licença não pôde ser criada |
| Pagamento menor que a fatura | A licença não foi criada, e a loja não consegue pagar de novo até a decisão |
| Pagamento devolvido | O dinheiro voltou para a loja, e a licença continua |
| Pagamento contestado no cartão | Quem pagou reclamou no banco, e a licença continua |

Devoluções são feitas no site do gateway. Uma licença paga online só pode ser desfeita depois da devolução. Devolução de parte do valor não aparece aqui.

## Configurar o Asaas

Comece pelo ambiente de testes (Sandbox), que é uma conta separada: <https://sandbox.asaas.com>.

1. **Conta:** cadastre uma chave Pix. Sem ela, o QR Code só vale até o fim do dia. Escolha as formas de pagamento aceitas. Multa e juros também são configurados lá.
2. **Chave da API:** crie uma só para o site, com as permissões de ler e escrever clientes e cobranças (`CUSTOMER` e `PAYMENT`, `READ` e `WRITE`). Não dê permissão para devolver nem transferir.
3. **`.env`**, e depois `docker compose up -d api`:

   ```bash
   PAGAMENTO_GATEWAY=asaas
   # As aspas simples são obrigatórias: sem elas, o que vem depois do $ se perde
   ASAAS_API_KEY='$aact_hmlg_...'
   # Inventado por nós: openssl rand -hex 32
   ASAAS_WEBHOOK_TOKEN=...
   ```

   A chave diz o ambiente: `$aact_hmlg_` é o de testes, e `$aact_prod_`, o verdadeiro. A situação aparece em `/admin/configuracoes`.
4. **Webhook**, quando o site tiver um endereço público com HTTPS. Em Integrações > Webhooks:
   - URL: `https://ENDERECO-DO-SITE/api/pagamentos/avisos/asaas`
   - Token de autenticação: o mesmo de `ASAAS_WEBHOOK_TOKEN`
   - Versão da API: 3. Tipo de envio: sequencial
   - E-mail: um que alguém leia. O Asaas avisa por ele se as entregas falharem
   - Eventos: `PAYMENT_CONFIRMED`, `PAYMENT_RECEIVED`, `PAYMENT_RECEIVED_IN_CASH_UNDONE`, `PAYMENT_DELETED`, `PAYMENT_REFUNDED`, `PAYMENT_CHARGEBACK_REQUESTED`, `PAYMENT_CHARGEBACK_DISPUTE` e `PAYMENT_AWAITING_CHARGEBACK_REVERSAL`

Depois de 15 falhas seguidas, o Asaas para de avisar até alguém reativar a fila, e apaga os avisos parados há mais de 14 dias.

### Testar sem endereço público

Funciona no computador, sem webhook: pague uma fatura pela tela, confirme o pagamento no painel do Sandbox e volte à página de faturas. Ela confere na hora, com um intervalo de 10 segundos entre as consultas.

### Antes de valer dinheiro

- [ ] Repetir no Sandbox: Pix, boleto, cartão, devolução e contestação
- [ ] Conta de produção aprovada, com chave Pix, e chave e webhook próprios
- [ ] Se o site tiver um firewall na frente, liberar os [IPs do Asaas](https://docs.asaas.com/docs/ips-oficiais-do-asaas)
- [ ] Textos legais revisados ([juridico](juridico/README.md))
- [ ] Um pagamento real de valor baixo, conferido até a licença

## Trocar de gateway

1. Crie `backend/internal/pagamentos/NOME/`, que atenda à interface `Gateway` em `backend/internal/pagamentos/gateway.go`. O pacote `asaas` serve de exemplo.
2. Leia a configuração dele em `backend/internal/config` e inclua-o em `pagamentosOnline`, em `backend/cmd/api/main.go`. Passe as variáveis à API no `docker-compose.yml`.
3. Ponha o nome dele, como aparece na tela, em `frontend/app/utils/faturas.ts`.
4. Mude `PAGAMENTO_GATEWAY`. As cobranças novas vão para ele.
5. Mantenha a chave do antigo até a última cobrança dele terminar. Ele continua recebendo avisos em `/api/pagamentos/avisos/asaas`.

O banco, as regras, as telas e o endereço dos avisos não mudam.
