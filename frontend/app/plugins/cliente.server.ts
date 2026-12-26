/** Quem entrou como cliente. A página já chega ao navegador com a conta. */
export default defineNuxtPlugin(() => {
  useCliente().eu.value.conta = useRequestEvent()?.context.cliente ?? null
})
