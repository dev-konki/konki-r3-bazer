/**
 * Renova o token antes de montar uma página dos painéis. As chamadas feitas durante a
 * montagem são internas, e o cookie renovado nelas não chegaria ao navegador.
 */
export default defineEventHandler(async (event) => {
  if (/^\/(painel|admin)(\/|\?|$)/.test(event.path)) await tokenDeAcesso(event)
})
