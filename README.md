# KONKI LOJAS LOCAIS

SaaS com backend em Go, frontend em Nuxt e PostgreSQL.

## Estrutura

```
backend/             API em Go
  cmd/api/           ponto de entrada
  internal/          config, database, server
  migrations/        migrações SQL
frontend/            Nuxt
  app/               páginas e componentes
  server/api/        rotas do servidor Nuxt, que chamam a API Go
docker-compose.yml   PostgreSQL de desenvolvimento
Taskfile.yml         tarefas do projeto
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

Rode `task` para ver todas as tarefas.
