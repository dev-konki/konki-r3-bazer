const guardado = 'konki_salvar'
interface Pendente { tipo: TipoFavorito, chave: string, ate: number }
const caminho = (tipo: TipoFavorito, chave: string) => `/cliente/favoritos/${tipo}/${chave.split('/').map(encodeURIComponent).join('/')}`

/** Os favoritos do cliente que entrou. Carregados por favoritos.client.ts. */
export function useFavoritos() {
  const conta = useConta()
  const chaves = useState<ChavesFavoritas>('favoritos', () => ({ produtos: [], lojas: [] }))
  const { avisar } = useAviso()
  const rota = useRouter().currentRoute
  const api = useApi('cliente')
  const quantos = computed(() => chaves.value.produtos.length + chaves.value.lojas.length)
  const tem = (tipo: TipoFavorito, chave: string) => chaves.value[tipo].includes(chave)
  function marcar(tipo: TipoFavorito, chave: string, salvo: boolean) {
    const resto = chaves.value[tipo].filter(x => x !== chave)
    chaves.value = { ...chaves.value, [tipo]: salvo ? [chave, ...resto] : resto }
  }

  async function mudar(tipo: TipoFavorito, chave: string, salvo: boolean) {
    // O coração muda na hora e volta atrás se a API recusar.
    marcar(tipo, chave, salvo)
    const deu = await api(caminho(tipo, chave), { method: salvo ? 'PUT' : 'DELETE' }) !== undefined
    if (deu) avisar(salvo ? 'Salvo nos favoritos' : 'Removido dos favoritos')
    else marcar(tipo, chave, !salvo)
    return deu
  }
  /** Sem conta aberta, leva ao login. Na volta, o item é salvo sozinho. */
  function alternar(tipo: TipoFavorito, chave: string) {
    if (conta.value) return mudar(tipo, chave, !tem(tipo, chave))
    sessionStorage.setItem(guardado, JSON.stringify({ tipo, chave, ate: Date.now() + 15 * 60_000 } satisfies Pendente))
    return irParaLogin(rota.value.fullPath, 'cliente')
  }
  async function carregar() {
    // Na tela de aceite, a API ainda recusaria o item escolhido antes do login.
    if (!conta.value || rota.value.path === '/aceite') return
    // Sem os corações o site continua igual.
    const r = await $fetch<ChavesFavoritas>('/api/cliente/favoritos/chaves').catch(() => undefined)
    if (!r) return
    chaves.value = r
    const texto = sessionStorage.getItem(guardado)
    sessionStorage.removeItem(guardado)
    if (!texto) return
    const p = JSON.parse(texto) as Pendente
    if (p.ate > Date.now() && !tem(p.tipo, p.chave)) await mudar(p.tipo, p.chave, true)
  }
  return { quantos, tem, alternar, carregar }
}
