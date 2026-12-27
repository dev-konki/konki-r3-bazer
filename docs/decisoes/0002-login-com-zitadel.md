# 0002: Login com Zitadel

- **Data:** 2026-12-26
- **Situação:** aceita

## Contexto

O sistema precisa de login, convites por e-mail e recuperação de senha. Lojistas só entram com convite; clientes criam a própria conta.

## Decisão

- **O Zitadel cuida de quem é a pessoa:** senha, convite, recuperação e tela de login. Nenhuma senha passa pelo nosso código.
- **Duas organizações no Zitadel:** a padrão, dos lojistas e administradores, só por convite; e a de clientes, com cadastro aberto e e-mail confirmado. O mesmo e-mail pode ter uma conta em cada. A página `/entrar` só pergunta como a pessoa quer entrar.
- **O cliente tem tabelas próprias,** `clientes` e `identidades_clientes`, criadas no primeiro login. A API lê o nome, o e-mail e a organização no Zitadel com o token da pessoa, e recusa quem não é da organização de clientes.
- **O nosso banco diz o que ela pode fazer:** administrar a plataforma, ser dona de uma empresa ou ter permissões em uma loja. A API lê isso a cada pedido, então um bloqueio vale na hora.
- **O `id` em `usuarios` é só nosso.** A tabela `identidades` liga cada pessoa à conta dela no provedor, pelo par emissor e sujeito do OpenID Connect. A API só reconhece alguém por esse par.
- O Nuxt faz o login (OpenID Connect com PKCE) e guarda os tokens em um cookie cifrado, que o JavaScript do navegador não lê.
- Quem já tem conta e é convidado para outra loja entra direto na equipe, sem novo convite.
- Quem gerencia a equipe sem ser dono só dá permissões que também tem, e não muda o próprio acesso.
- Em desenvolvimento, o Mailpit recebe todos os e-mails.

## Consequências

- São mais serviços para manter no ar: o Zitadel e a tela de login. Sem eles, ninguém entra.
- O Zitadel tem o próprio banco, no mesmo servidor PostgreSQL. Os dois bancos precisam entrar no backup.
- Para bloquear um cliente, use `/admin/clientes`: vale na hora. Bloquear só no Zitadel impede novos logins, mas não encerra o acesso já aberto.
- A conta `konki-api` pode excluir usuários também na organização de clientes, para atender a quem exclui a própria conta.
- O Zitadel não apaga os dados de quem é excluído: eles ficam no histórico de eventos dele. `task identidade:limpar` os remove, direto no banco do Zitadel, mantendo os eventos. Roda todo dia em produção, com uma senha que a API não tem. Ao atualizar o Zitadel, confira `backend/internal/zitadel/limpar.go`, porque o formato do histórico pode mudar.
- A tela de login é a do Zitadel, com as cores, o logotipo e o nome da Konki. Eles são aplicados por `task identidade:configurar`, a partir de `backend/cmd/identidade/marca.go`.
- Em produção, `/assets` precisa responder no mesmo endereço da tela de login, ou o logotipo não aparece nela.
- Os valores do `docker-compose.yml` são só de desenvolvimento. A produção precisa de segredos próprios, HTTPS e um servidor de e-mail.

## Se trocarmos de provedor

Nome, e-mail, permissões, bloqueio e histórico já estão no nosso banco e não mudam. O caminho:

1. Criar as contas no provedor novo, a partir de `usuarios` e de `clientes`. O e-mail é único e serve para casar as duas listas.
2. Gravar em `identidades` e `identidades_clientes` o emissor e o sujeito novos de cada pessoa. As linhas antigas podem ficar até o fim da troca.
3. Trocar o que é próprio do Zitadel: o pacote `backend/internal/zitadel`, o comando `identidade` e, no site, os escopos `urn:zitadel` em `frontend/server/routes/auth/entrar.get.ts` e os cabeçalhos de `frontend/server/utils/oidc.ts`.

A vinculação não é feita sozinha pelo e-mail no primeiro login: se o provedor não confirmasse os endereços, alguém poderia entrar na conta de outra pessoa.

As senhas não passam por nós. Se o provedor novo não importar as do Zitadel, cada pessoa cria outra pelo link de recuperação.

Mudar só o endereço do Zitadel também muda o emissor. Nesse caso, basta atualizar a coluna `emissor`.
