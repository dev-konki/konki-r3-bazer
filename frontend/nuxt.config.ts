import tailwindcss from '@tailwindcss/vite'

export default defineNuxtConfig({
  compatibilityDate: '2026-12-24',
  devtools: { enabled: true },
  devServer: { host: 'localhost' },
  css: ['~/assets/css/main.css'],
  vite: { plugins: [tailwindcss()] },
  app: {
    head: {
      htmlAttrs: { lang: 'pt-BR' },
    },
  },
  runtimeConfig: {
    // Só no servidor. Sobrescrita por NUXT_API_BASE.
    apiBase: 'http://localhost:8080',
  },
})
