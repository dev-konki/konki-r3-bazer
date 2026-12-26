# 0002: Login com Zitadel

- **Data:** 2026-12-26
- **Situação:** aceita

## Contexto

O sistema precisa de login, convites por e-mail e recuperação de senha. Só entra quem foi convidado.

## Decisão

- **O Zitadel cuida de quem é a pessoa:** senha, convite, recuperação e tela de login. Nenhuma senha passa pelo nosso código.
- **O nosso banco diz o que ela pode fazer:** administrar a plataforma, ser dona de uma empresa ou ter permissões em uma loja. A API lê isso a cada pedido, então um bloqueio vale na hora.
- O `id` em `usuarios` é também o id da pessoa no Zitadel.
- O Nuxt faz o login (OpenID Connect com PKCE) e guarda os tokens em um cookie cifrado, que o JavaScript do navegador não lê.
- Quem já tem conta e é convidado para outra loja entra direto na equipe, sem novo convite.
- Quem gerencia a equipe sem ser dono só dá permissões que também tem, e não muda o próprio acesso.
- Em desenvolvimento, o Mailpit recebe todos os e-mails.

## Consequências

- São mais serviços para manter no ar: o Zitadel e a tela de login. Sem eles, ninguém entra.
- O Zitadel tem o próprio banco, no mesmo servidor PostgreSQL. Os dois bancos precisam entrar no backup.
- A tela de login tem a aparência do Zitadel. Cores e logotipo podem ser ajustados nele.
- Os valores do `docker-compose.yml` são só de desenvolvimento. A produção precisa de segredos próprios, HTTPS e um servidor de e-mail.
