/** A página já chega ao navegador sabendo quem entrou como cliente. */
export default defineNuxtPlugin(() => {
  useConta().value = useRequestEvent()?.context.cliente ?? null
})
