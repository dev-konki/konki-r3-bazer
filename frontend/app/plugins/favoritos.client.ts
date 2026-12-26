export default defineNuxtPlugin((nuxt) => {
  const { carregar } = useFavoritos()
  nuxt.hook('app:mounted', () => { void carregar() })
})
