/**
 * Renova o token antes de montar uma página dos painéis. As chamadas feitas durante a
 * montagem são internas, e o cookie renovado nelas não chegaria ao navegador.
 * Nas outras páginas, faz o mesmo para o cliente e entrega a conta dele à montagem.
 */
export default defineEventHandler(async (event) => {
  if (/^\/(painel|admin|moderacao)(\/|\?|$)/.test(event.path)) await tokenDeAcesso(event)
  // Sem o cookie, ler a sessão criaria uma vazia para cada visitante.
  else if (!/^\/(api|auth|imagens|_)/.test(event.path) && getCookie(event, 'konki_sessao')) {
    const { cliente } = (await sessaoDe(event)).data
    // A tela de aceite também serve aos lojistas e chama a API durante a montagem.
    if (!cliente && !/^\/aceite(\?|$)/.test(event.path)) return
    // Com o Zitadel fora do ar, o site continua aberto.
    const vale = await tokenDeAcesso(event).then(Boolean, () => true)
    if (vale && cliente) event.context.cliente = cliente
  }
})
