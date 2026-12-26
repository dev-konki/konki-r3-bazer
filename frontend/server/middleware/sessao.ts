/**
 * Renova o token antes de montar uma página dos painéis. As chamadas feitas durante a
 * montagem são internas, e o cookie renovado nelas não chegaria ao navegador.
 * Nas outras páginas, entrega a conta do cliente para a montagem.
 */
export default defineEventHandler(async (event) => {
  if (/^\/(painel|admin)(\/|\?|$)/.test(event.path)) await tokenDeAcesso(event)
  // Sem o cookie, ler a sessão criaria uma vazia para cada visitante.
  else if (!/^\/(api|auth|_)/.test(event.path) && getCookie(event, 'konki_sessao'))
    event.context.cliente = (await sessaoDe(event)).data.cliente
})
