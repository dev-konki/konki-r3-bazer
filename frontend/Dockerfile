# Ambiente de desenvolvimento. O código vem da pasta do projeto, montada em /app.
FROM node:26.15.1-bookworm-slim
RUN npm install -g pnpm@12.30.1
# Volumes novos herdam este dono. Sem isso, seriam do root.
RUN mkdir -p /app/node_modules /app/.nuxt /pnpm && chown -R node:node /app /pnpm
ENV pnpm_config_store_dir=/pnpm NUXT_TELEMETRY_DISABLED=1
USER node
WORKDIR /app
CMD ["sh", "-c", "pnpm install --frozen-lockfile --config.confirmModulesPurge=false && exec node_modules/.bin/nuxt dev --host 0.0.0.0"]
