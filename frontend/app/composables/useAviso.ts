let relogio: ReturnType<typeof setTimeout> | undefined

export function useAviso() {
  const aviso = useState<string>('aviso', () => '')
  function avisar(texto: string) {
    aviso.value = texto
    clearTimeout(relogio)
    relogio = setTimeout(() => { aviso.value = '' }, 4000)
  }
  return { aviso, avisar }
}
