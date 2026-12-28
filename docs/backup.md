# Backup

`task backup` copia os dois bancos (o nosso e o do Zitadel) e as imagens, com o sistema no ar. Cada cópia é uma pasta em `backups/`, ou onde `BACKUP_PASTA` indicar.

| Tarefa | O que faz |
|---|---|
| `task backup` | Faz uma cópia e apaga as que têm mais de 29 dias. A política de privacidade promete no máximo 30 |
| `task backup:testar` | Restaura a última cópia em bancos temporários e os apaga. Não mexe em nada em uso |
| `task backup:restaurar -- NOME` | Para o site, troca os bancos pelos da cópia e liga tudo de novo |

- Uma cópia que falha é descartada, e as antigas ficam. Uma cópia danificada ou incompleta não é restaurada.
- Restaurar não apaga os bancos atuais: eles ganham o final `_antes_` com a data, e os nomes aparecem no fim. Depois de conferir o sistema, apague-os com `DROP DATABASE`, porque têm dados pessoais.
- Imagens enviadas depois da cópia continuam guardadas, sem uso.
- Quem excluiu a conta depois da cópia volta com ela. Depois de restaurar, é preciso excluir essas contas de novo e rodar `task identidade:limpar`.

## O que guardar à parte

A cópia não leva os segredos. Sem eles, ela não serve em outro servidor. Guarde em um cofre de senhas, longe das cópias:

- `.env`, com a chave mestra do Zitadel (`ZITADEL_MASTERKEY`), que não muda depois da instalação;
- `.env.zitadel`;
- o token da tela de login:

  ```bash
  docker compose cp zitadel:/zitadel/bootstrap/login-client.pat .zitadel/
  ```

## Em um servidor novo

1. Ponha no lugar o código, o `.env`, o `.env.zitadel`, o token em `.zitadel/login-client.pat` e a cópia em `backups/`.
2. Crie os bancos vazios, o usuário do Zitadel e o lugar das imagens:

   ```bash
   docker compose up -d --wait db rustfs zitadel
   task imagens:configurar
   docker compose cp .zitadel/login-client.pat zitadel:/zitadel/bootstrap/login-client.pat
   ```

3. Restaure: `task backup:restaurar -- NOME`.

Os comandos de restauração foram ensaiados em 28/12/2026, em um ambiente à parte. Refaça o ensaio depois de atualizar o PostgreSQL ou o Zitadel.

## Falta para a produção

- Rodar `task backup` todo dia e avisar quando falhar
- Levar as cópias, cifradas, para fora do servidor, e apagá-las lá também em 30 dias
