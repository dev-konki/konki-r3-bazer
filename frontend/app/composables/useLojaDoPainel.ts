/** Loja fictícia da rota /painel/[loja]/..., para as telas que ainda são protótipo. */
export function useLojaDoPainel() {
  const rota = useRoute()
  const { loja } = useDados()
  const achada = loja(String(rota.params.loja))
  if (!achada) throw createError({ statusCode: 404, message: 'Esta parte do painel ainda não está pronta', fatal: true })
  return achada
}
