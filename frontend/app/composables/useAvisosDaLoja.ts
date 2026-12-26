/** O que pede atenção agora na loja aberta. O menu e a página usam a mesma resposta. */
export function useAvisosDaLoja() {
  const { acesso } = useAcesso()
  const buscar = useRequestFetch()
  const id = computed(() => acesso.value?.id)
  return useAsyncData('avisos-da-loja', () => id.value ? buscar<AvisoDaLoja[]>(`/api/lojas/${id.value}/avisos`) : Promise.resolve([] as AvisoDaLoja[]), {
    watch: [id], default: () => [] as AvisoDaLoja[],
  })
}
