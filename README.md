# KONKI LOJAS LOCAIS

SaaS com backend em Go, frontend em Nuxt e PostgreSQL.

## Estrutura

```
backend/             API em Go
  cmd/api/           ponto de entrada
  cmd/backup/        cópia e restauração dos bancos e das imagens
  cmd/identidade/    configuração do Zitadel, convites e contas de teste
  internal/          autenticacao, catalogo, contas e as demais partes da API
  migrations/        migrações SQL
frontend/            Nuxt
  app/               páginas e componentes
  server/            login, sessão e repasse dos pedidos à API Go
docker-compose.yml   ambiente de desenvolvimento: site, API, PostgreSQL, RustFS, Zitadel e Mailpit
Taskfile.yml         tarefas do projeto
TODO.md              funcionalidades pendentes, na ordem
```

## Começando

Requer Docker e asdf com os plugins `golang`, `nodejs` e `task`.

```bash
asdf install
npm install -g pnpm@12.30.1 && asdf reshim nodejs
task setup
task dev
```

- Frontend: http://localhost:3000
- API: http://localhost:8080/health
- E-mails de teste (Mailpit): http://localhost:8025
- Administração do Zitadel: http://localhost:8081/ui/console

Tudo roda em containers. Ao editar o frontend, a página muda na hora. Ao editar a API, rode `docker compose restart api`. Ctrl+C para o site e a API, e `task db:down` para o resto.

Go e Node na máquina servem ao editor, às migrações e ao `task check`.

## Contas de teste

Com o `task dev` rodando, `task identidade:teste` cria as contas, as lojas e alguns produtos de exemplo. E-mails e senhas estão em [docs/contas-de-teste.md](docs/contas-de-teste.md).

Rode `task` para ver todas as tarefas.
