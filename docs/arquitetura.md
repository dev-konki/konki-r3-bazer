# Arquitetura

## Hoje

```
Navegador → Nuxt (:3000) → API Go (:8080) → PostgreSQL (:5432)
```

- **Frontend:** o navegador chama as rotas do Nuxt (`frontend/server/api/`), e elas chamam a API.
- **Estilo:** Tailwind CSS. Cores e fontes ficam em `frontend/app/assets/css/main.css`.
- **Backend:** API HTTP com `net/http`, em `backend/`. Acesso ao banco com `pgx` e migrações com `goose`.
- **Banco:** PostgreSQL, via Docker Compose no desenvolvimento.

## A definir

- Autenticação e permissões
- Armazenamento de imagens e arquivos
- Hospedagem e deploy
