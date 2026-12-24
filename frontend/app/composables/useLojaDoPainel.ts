/** Loja da rota /painel/[loja]/..., ou erro 404. */
export function useLojaDoPainel() {
  const rota = useRoute()
  const { loja } = useDados()
  const achada = loja(String(rota.params.loja))
  if (!achada) throw createError({ statusCode: 404, message: 'Loja não encontrada', fatal: true })
  return achada
}
