# 0003: Cobrança independente do gateway

- **Data:** 2026-12-26
- **Situação:** aceita. As faturas com baixa manual estão prontas desde 28/12/2026. `cobrancas`, `avisos_pagamento` e a interface continuam proposta, até haver um gateway.

## Contexto

As lojas pagarão pelas licenças. O gateway de pagamento ainda não foi escolhido e pode mudar. Trocar de gateway, ou uma falha dele, não pode afetar o site.

## Decisão

- **A licença decide o acesso, não o gateway.** O site e os painéis só olham para `licencas`. Nenhuma página consulta o gateway.
- **O preço contratado fica na licença.** Se o plano subir, vale o valor antigo até a renovação.
- **As faturas são nossas:** valor, vencimento e situação ficam no nosso banco. Nós geramos cada fatura, sem usar as assinaturas do gateway, que prenderiam as lojas a ele.
- **Cada gateway fica em um pacote próprio**, atrás de uma interface pequena: criar uma cobrança, cancelar e interpretar um aviso de pagamento. O restante do código só conhece a interface e os nossos termos, como "paga" e "vencida".
- **Cada cobrança guarda o gateway e o id dela lá**, como `identidades` faz com o login. A troca vale para as cobranças novas; as antigas terminam no gateway em que nasceram.
- **Os avisos de pagamento são conferidos e aplicados uma só vez**, mesmo se chegarem repetidos ou fora de ordem.
- **A plataforma pode dar baixa manual** em uma fatura. É também o que permite começar sem gateway nenhum.
- **Dados de cartão nunca passam por nós.** A pessoa paga na página do gateway.

Proposta de tabelas:

| Tabela | O que guarda |
|---|---|
| `faturas` | Licença, valor, vencimento, situação e data do pagamento |
| `cobrancas` | Tentativa de receber uma fatura: gateway, id externo, forma e situação |
| `avisos_pagamento` | Avisos recebidos, únicos por gateway e id do aviso |

## Consequências

- Com o gateway fora do ar, o site continua. Só a emissão de novas cobranças espera, e a tolerância da licença absorve o atraso.
- Gerar as faturas e lembrar do vencimento passa a ser trabalho nosso.
- Cartões salvos em um gateway em geral não passam para outro. Numa troca, quem paga no cartão automático pode precisar cadastrá-lo de novo.

## Quando a cobrança online entrar

Hoje, a fatura sai sozinha, a loja paga por fora, e a plataforma registra o pagamento, que cria a licença. As regras estão em [requisitos](../requisitos.md). Para o pagamento online, será preciso:

### Decidir

1. O gateway, comparando taxas, prazo de recebimento, Pix, boleto e cartão, e se avisa os pagamentos por webhook.
2. As formas de pagamento aceitas.
3. ~~Quantos dias antes do vencimento a fatura é gerada.~~ 15 por padrão, ajustável.
4. ~~O que ocorre no atraso.~~ Valem os dias de tolerância, e depois a loja sai da vitrine.
5. Como tratar troca de plano no meio do período, cancelamento e devolução.
6. A nota fiscal: quem emite e por qual serviço.

### Contratar e configurar

1. Conta da empresa no gateway, com ambiente de testes.
2. Chaves de acesso nos segredos da produção, nunca no código.
3. Endereço público com HTTPS para receber os avisos de pagamento.

### Construir

1. Migração com `cobrancas` e `avisos_pagamento`. A tabela `faturas` já existe.
2. ~~Faturas com baixa manual, ainda sem gateway.~~ Pronto.
3. A interface de cobrança e o pacote do primeiro gateway.
4. A rota que recebe os avisos: confere a assinatura, ignora os repetidos e, com a fatura paga, renova a licença.
5. Uma rotina diária que confere com o gateway os avisos que não chegaram. As faturas e os lembretes já saem sozinhos.
6. O botão de pagar na tela de faturas da loja. As telas já existem.
7. Testes com um gateway fictício, para garantir que o resto não depende do verdadeiro.

### Virar a chave

1. As licenças vigentes não mudam. Cada loja recebe a primeira fatura na renovação, pelo preço do plano naquele dia.
2. Começar com poucas lojas e manter a baixa manual como alternativa.
3. Avisar as lojas antes e atualizar os termos de uso.

### Trocar de gateway depois

1. Escrever o pacote do gateway novo e configurar as chaves.
2. Apontar as cobranças novas para ele.
3. Manter o antigo recebendo avisos até a última cobrança dele terminar.
4. Pedir novo cadastro a quem usa cartão automático.
