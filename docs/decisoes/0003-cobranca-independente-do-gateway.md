# 0003: Cobrança independente do gateway

- **Data:** 2026-12-26
- **Situação:** aceita e pronta desde 28/12/2026, com o Asaas como primeiro gateway. Como configurar e trocar: [pagamentos.md](../pagamentos.md).

## Contexto

As lojas pagarão pelas licenças. O gateway de pagamento pode mudar. Trocar de gateway, ou uma falha dele, não pode afetar o site.

## Decisão

- **A licença decide o acesso, não o gateway.** O site e os painéis só olham para `licencas`. Nenhuma página consulta o gateway.
- **O preço contratado fica na licença.** Se o plano subir, vale o valor antigo até a renovação.
- **As faturas são nossas:** valor, vencimento e situação ficam no nosso banco. Nós geramos cada fatura, sem usar as assinaturas do gateway, que prenderiam as lojas a ele.
- **Cada gateway fica em um pacote próprio**, atrás de uma interface pequena: criar uma cobrança, cancelar e interpretar um aviso de pagamento. O restante do código só conhece a interface e os nossos termos, como "paga" e "vencida".
- **Cada cobrança guarda o gateway e o id dela lá**, como `identidades` faz com o login. A troca vale para as cobranças novas; as antigas terminam no gateway em que nasceram.
- **Os avisos de pagamento são conferidos e aplicados uma só vez**, mesmo se chegarem repetidos ou fora de ordem.
- **A plataforma pode dar baixa manual** em uma fatura. É também o que permite começar sem gateway nenhum.
- **Dados de cartão nunca passam por nós.** A pessoa paga na página do gateway.

Decidido ao construir:

- **A cobrança só nasce quando a loja clica em pagar.** Assim, o gateway não recebe dados de quem paga por fora, e não há cobranças a cancelar em cada fatura.
- **O aviso só diz para olhar.** O que vale é a resposta da consulta ao gateway, que não depende da ordem dos avisos.
- **A loja escolhe a forma de pagamento na página do gateway**, entre as ligadas na nossa conta.
- **Dinheiro que não casa com uma fatura aberta, ou que volta, vira pendência** para a plataforma. O sistema não devolve nem tira licença sozinho.
- **A cobrança que não vale mais é marcada no banco e cancelada depois**, para uma falha do gateway não impedir ninguém de mudar uma fatura.

As tabelas `cobrancas` e `avisos_pagamento` estão em [modelo-de-dados.md](../modelo-de-dados.md).

## Consequências

- Com o gateway fora do ar, o site continua. Só a emissão de novas cobranças espera, e a tolerância da licença absorve o atraso.
- Gerar as faturas e lembrar do vencimento passa a ser trabalho nosso.
- Cartões salvos em um gateway em geral não passam para outro. Numa troca, quem paga no cartão automático pode precisar cadastrá-lo de novo.

## Falta decidir

1. Troca de plano no meio do período.
2. A nota fiscal: quem emite e por qual serviço.
3. Cobrança automática no cartão ou no Pix Automático. Hoje, a loja paga cada fatura.
