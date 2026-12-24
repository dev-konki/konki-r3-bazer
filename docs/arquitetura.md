# Arquitetura

## Hoje

```
Navegador → Nuxt (:3000) → API Go (:8080) → PostgreSQL (:5432)
```

- **Frontend:** o navegador chama as rotas do Nuxt (`frontend/server/api/`), e elas chamam a API.
- **Backend:** API HTTP com `net/http`, em `backend/`. Acesso ao banco com `pgx`.
- **Banco:** PostgreSQL, via Docker Compose no desenvolvimento.

## A definir

- Autenticação e permissões
- Ferramenta de migrações
- Armazenamento de imagens e arquivos
- Hospedagem e deploy
