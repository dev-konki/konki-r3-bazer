export default defineNuxtConfig({
  compatibilityDate: '2026-12-24',
  devtools: { enabled: true },
  devServer: { host: 'localhost' },
  runtimeConfig: {
    // Só no servidor. Sobrescrita por NUXT_API_BASE.
    apiBase: 'http://localhost:8080',
  },
})
