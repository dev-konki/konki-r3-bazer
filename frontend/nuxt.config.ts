import tailwindcss from '@tailwindcss/vite'
import { marked } from 'marked'

declare const process: { env: Record<string, string | undefined> }

/** As telas que ainda são protótipo só existem com PROTOTIPO=true. Sem isso, nem elas nem os dados fictícios vão para o navegador. */
const prototipo = process.env.PROTOTIPO === 'true'
const telasDePrototipo = [
  'campanhas/[id]',
  ...['banners', 'campanhas', 'colecoes', 'cupons', 'estatisticas', 'imagens', 'importar', 'promocoes', 'suporte'].map(t => `painel/[loja]/${t}`),
  ...['auditoria', 'campanhas', 'descontos', 'funcionalidades', 'moderacao', 'produtos', 'relatorios', 'resumo', 'suporte', 'usuarios'].map(t => `admin/${t}`),
].map(t => `/pages/${t}.vue`)

/** Deixa o empacotador descartar os dados fictícios quando nenhuma tela os usa. */
const mocksDescartaveis = {
  name: 'mocks-descartaveis',
  transform: (_: string, id: string) => id.includes('/app/mocks/') ? { moduleSideEffects: false } : undefined,
}

/** Os textos legais já chegam prontos em HTML: o navegador não recebe o conversor. */
const textos = {
  name: 'textos-em-markdown',
  enforce: 'pre' as const,
  transform: (texto: string, id: string) => id.endsWith('.md') ? { code: `export default ${JSON.stringify(marked.parse(texto, { async: false }))}`, map: null } : undefined,
}

export default defineNuxtConfig({
  compatibilityDate: '2026-12-24',
  devtools: { enabled: true },
  devServer: { host: 'localhost' },
  css: ['~/assets/css/main.css'],
  vite: { plugins: [tailwindcss(), mocksDescartaveis, textos], define: { __PROTOTIPO__: JSON.stringify(prototipo) } },
  hooks: {
    'pages:extend'(paginas) {
      if (prototipo) return
      const ficam = paginas.filter(p => !telasDePrototipo.some(t => p.file?.endsWith(t)))
      paginas.splice(0, paginas.length, ...ficam)
    },
  },
  app: {
    head: {
      htmlAttrs: { lang: 'pt-BR' },
    },
  },
  runtimeConfig: {
    // Só no servidor. Sobrescrita por NUXT_API_BASE.
    apiBase: 'http://localhost:8080',
    // As demais vêm do .env.zitadel e do docker-compose.yml.
    siteUrl: 'http://localhost:3000',
    sessaoSenha: '',
    registrosChave: '',
    // NUXT_ATRAS_DE_PROXY=true só se um proxy nosso define X-Real-IP e X-Real-Port em todo pedido.
    atrasDeProxy: false,
    oidc: { issuer: '', clientId: '', projectId: '', orgLojistas: '', orgClientes: '', urlInterna: '' },
  },
})
