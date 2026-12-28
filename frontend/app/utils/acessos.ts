/** Páginas já contadas desde que o site foi aberto. Só na memória: nada fica guardado no aparelho. */
const contadas = new Set<string>()

/** Soma um às estatísticas da loja, sem esperar e sem dizer quem foi. Só no navegador. */
export function contarAcesso(loja: string, tipo: TipoAcesso, produto = '') {
  if (tipo === 'visita') {
    const pagina = `${loja}/${produto}`
    if (contadas.has(pagina)) return
    contadas.add(pagina)
  }
  $fetch(`/api/vitrine/lojas/${encodeURIComponent(loja)}/acessos`, { method: 'POST', body: { tipo, produto }, keepalive: true }).catch(() => {})
}

/** Para a ListaBarras. O que é de uma loja leva à página dela na administração. */
export const contados = (itens: (ItemContado & { lojaId?: string })[]) =>
  itens.map(i => ({ nome: i.nome, valor: i.quantos, para: i.lojaId && `/admin/lojas/${i.lojaId}` }))
