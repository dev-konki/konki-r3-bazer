# Arquitetura

## Hoje

```
Navegador → Nuxt (:3000) → API Go (:8080) → PostgreSQL (:5432)
    │                             │
    └── login ──→ Zitadel (:8081, tela em :3001) ──→ Mailpit (:8025)
```

- **Frontend:** o navegador chama as rotas do Nuxt (`frontend/server/api/`), e elas chamam a API.
- **Estilo:** daisyUI sobre Tailwind CSS. O tema `konki`, com cores, cantos e tamanhos, fica em `frontend/app/assets/css/main.css`. Nas telas, use as classes do daisyUI (`btn`, `input`, `badge`) e os nomes de cor do tema (`primary`, `base-200`, `error`), nunca um valor fixo. O `cartao` é nosso. O visual é preto sobre branco, no formato das vitrines de grandes redes de moda.
- **Celular primeiro:** cada tela é feita para 360px e depois ampliada com `sm:`, `md:` e `lg:`. Botões e campos têm 44px de altura, e os campos, letra de 16px, para o iPhone não ampliar a página.
- **Backend:** API HTTP com `net/http`, em `backend/`. Acesso ao banco com `pgx` e migrações com `goose`.
- **Login:** Zitadel, com as permissões no nosso banco. Ver [decisoes/0002-login-com-zitadel.md](decisoes/0002-login-com-zitadel.md). Toda rota de loja na API passa por `naLoja`, que confere o acesso; as da administração, por `naPlataforma`; as da moderação, por `naModeracao`.
- **E-mails:** o Zitadel envia os de login e convite; a API, os avisos das lojas e as respostas a denúncias, por SMTP (`SMTP_ENDERECO`, `SMTP_USUARIO`, `SMTP_SENHA`, `EMAIL_REMETENTE` e `APP_URL`). Os da API vão em texto e em HTML, montados juntos em `backend/internal/correio/carta.go`. As cores, o logotipo e os textos do Zitadel estão em `backend/cmd/identidade/marca.go` e são aplicados por `task identidade:configurar`. Se as cores do site mudarem, mude também nesses dois arquivos. No desenvolvimento, tudo chega ao Mailpit e nada sai da máquina.
- **Banco:** PostgreSQL.
- **Registros de acesso:** o Nuxt anota o IP de cada conexão e manda à API em lotes, a cada 10 segundos, com uma chave própria (`REGISTROS_CHAVE`). Atrás de um proxy, ele deve trocar os cabeçalhos `X-Real-IP` e `X-Real-Port` em todo pedido, e o site precisa de `NUXT_ATRAS_DE_PROXY=true`. O servidor de desenvolvimento do Nuxt não informa o IP: para testar, use a versão de produção (`pnpm build`).
- **Imagens:** RustFS, pelo protocolo S3. Só a API fala com ele; o navegador pede `/imagens/...` ao Nuxt. Ver [decisoes/0004-imagens-no-rustfs.md](decisoes/0004-imagens-no-rustfs.md).
- **Tarefas da API:** ela mesma roda, de tempos em tempos, o ajuste das vitrines ao plano, a emissão das faturas, os pagamentos online, os e-mails e a limpeza do que passou do prazo de guarda. Podem rodar em mais de uma API ao mesmo tempo.
- **Pagamento online:** a API fala com o gateway, hoje o Asaas, e recebe os avisos dele por `/api/pagamentos/avisos/{gateway}`. Nenhuma página depende dele para abrir. Ver [pagamentos.md](pagamentos.md).
- **Backup:** `task backup` copia os dois bancos e as imagens. Ver [backup.md](backup.md).
- **Desenvolvimento:** tudo em containers, pelo `docker-compose.yml`. O navegador chega ao Zitadel por `localhost:8081`; o site e a API, pela rede interna, com o endereço público informado em cabeçalhos. Um proxy (Caddy) junta em `:3001` a tela de login e as imagens dela, que ficam no Zitadel.

## A definir

- Servidor de e-mail da produção
- Hospedagem e deploy
