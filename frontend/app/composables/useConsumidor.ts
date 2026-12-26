interface Consumidor {
  conta: { nome: string, email: string } | null
  cidade: string
  categorias: string[]
  produtos: string[]
  lojas: string[]
  vistos: string[]
  buscas: { nome: string, query: Record<string, string> }[]
}

export function useConsumidor() {
  const eu = useState<Consumidor>('consumidor', () => ({
    conta: null, cidade: '', categorias: [], produtos: [], lojas: [], vistos: [], buscas: [],
  }))
  const { avisar } = useAviso()
  function favoritar(tipo: 'produtos' | 'lojas', id: string) {
    const tem = eu.value[tipo].includes(id)
    eu.value[tipo] = tem ? eu.value[tipo].filter(x => x !== id) : [id, ...eu.value[tipo]]
    avisar(tem ? 'Removido dos favoritos' : 'Salvo nos favoritos')
  }
  function marcarVisto(id: string) {
    eu.value.vistos = [id, ...eu.value.vistos.filter(x => x !== id)].slice(0, 12)
  }
  return { eu, favoritar, marcarVisto }
}
