/** Cidade, empresa que opera o site e contatos, que mudam em /admin/configuracoes. Vazio enquanto não chega ou se a API estiver fora do ar. */
export function usePlataforma() {
  return useFetch<Plataforma>('/api/vitrine/plataforma', { key: 'plataforma', dedupe: 'defer' }).data
}
