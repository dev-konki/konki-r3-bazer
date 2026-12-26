/** Nome, cor e logotipo da plataforma. Só o protótipo deixa mudar. */
export function useMarca() {
  if (__PROTOTIPO__) {
    const { dados } = useDados()
    return computed(() => dados.value.configuracoes)
  }
  return computed(() => ({ nome: 'Konki', corPrincipal: '#2b3fd1', logo: undefined as string | undefined }))
}
