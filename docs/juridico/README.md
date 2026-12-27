# Textos legais

Rascunhos feitos a partir do que o sistema faz em 27/12/2026. **Não são parecer jurídico** e só podem ser publicados depois da revisão de um advogado.

- [Termos de uso](termos-de-uso.md)
- [Política de privacidade](politica-de-privacidade.md)

Os textos descrevem só a primeira versão. Cupons (que guardam telefones), estatísticas, moderação e pagamento online exigem atualizá-los antes de entrar no ar.

## 1. Pendências no sistema

Pontos em que o sistema ainda não cumpre o que o texto diz ou a lei pede.

1. **A limpeza das contas excluídas precisa rodar todo dia em produção.** O Zitadel mantém no histórico o nome, o e-mail, a senha cifrada e o IP de quem excluiu a conta. `task identidade:limpar` apaga isso, mas ainda não é executado sozinho. As cópias de segurança guardam os dados até serem substituídas.
2. **Os registros de acesso dependem da hospedagem.** O sistema já guarda data, hora, IP e porta por 6 meses, como manda o Marco Civil da Internet (art. 15). Em produção, o proxy precisa informar o IP real, ou todos os registros sairão com o endereço dele. Não há tela para consultá-los. Se uma autoridade pedir que sejam guardados por mais tempo, é preciso copiá-los antes do fim do prazo.
3. **Excluir uma empresa apaga também as licenças e o histórico.** É preciso definir quais dados de cobrança guardar, por quanto tempo e onde, porque eles precisam ser copiados antes. O sistema ainda não exporta os dados da empresa para quem pedir uma cópia.
4. **Nada tem prazo para ser apagado.** O histórico de alterações, inclusive com contatos de lojas, e os registros de login do Zitadel ficam para sempre.
5. **Ninguém aceita os termos.** O cadastro do cliente e o convite do lojista não mostram os textos nem registram a versão aceita. Verificar se a tela do Zitadel permite os links no cadastro.
6. **A plataforma não tira um produto do ar.** Diante de uma denúncia, só pode desativar a loja inteira ou pedir a ela que o retire. As imagens continuam acessíveis para quem tem o endereço delas.
7. **O cliente não vê a razão social nem o CNPJ da loja.** O CNPJ é opcional e só aparece no painel.

## 2. Dados e decisões da empresa

- Razão social, CNPJ, endereço, telefone e site
- E-mails de atendimento, denúncias e privacidade (pode ser um só)
- Encarregado de dados ou canal de comunicação
- Idade mínima para ter conta
- Como a loja aceita os termos: sugerimos um contrato assinado antes do cadastro
- Pagamento, cancelamento e devolução da licença
- Prazos de guarda, de resposta a denúncias e de aviso de mudanças
- Quem pode pedir a troca do dono ou a exclusão da empresa, e como comprova
- Uso do conteúdo das lojas na divulgação da Konki
- Hospedagem, e-mail e cópias de segurança: empresa e país de cada um

## 3. Perguntas para o advogado

1. Os termos das lojas ficam neste documento ou em um contrato separado?
2. As bases legais da política estão corretas, em especial o legítimo interesse para o histórico de alterações?
3. A empresa se enquadra como agente de pequeno porte (Resolução CD/ANPD nº 2/2022), com dispensa de encarregado e prazos maiores?
4. O que o ECA Digital (Lei nº 15.211/2025, em vigor desde 17/03/2026) exige de um site aberto que também mostra moda infantil? Basta limitar a conta a maiores de 18 anos sem perguntar a idade?
5. O que a decisão do STF sobre o art. 19 do Marco Civil (Temas 533 e 987, com teses ajustadas em junho de 2026) exige da Konki: canal de denúncias, prazos e regras de moderação?
6. A Konki precisa mostrar a razão social e o CNPJ de cada loja, mesmo sem vender pelo site?
7. O que pode limitar a responsabilidade da Konki perante as lojas, e qual foro usar?
8. Quais prazos de guarda usar para contas, histórico e dados de cobrança?
