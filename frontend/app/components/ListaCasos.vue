<script setup lang="ts">
const props = defineProps<{ lista: ListaDeCasos, vazio: string, assumir?: boolean }>()
const { avisar } = useAviso()
const api = useApi()
const motivo = ref('')
const decisao = ref('')
const digitado = ref('')
const busca = ref('')
const pagina = ref(1)
let espera: ReturnType<typeof setTimeout> | undefined
watch(digitado, (v) => {
  clearTimeout(espera)
  espera = setTimeout(() => { busca.value = v.trim() }, 300)
})
onBeforeUnmount(() => clearTimeout(espera))
watch([motivo, decisao, busca], () => { pagina.value = 1 }, { flush: 'sync' })
const { data, error, refresh } = await useFetch<PaginaCasos>('/api/moderacao/casos', { key: `casos-${props.lista}`, query: { lista: props.lista, motivo, decisao, busca, pagina } })
const paginas = computed(() => Math.max(1, Math.ceil((data.value?.total ?? 0) / (data.value?.porPagina ?? 1))))
const filtrando = computed(() => !!(motivo.value || decisao.value || busca.value))

const ocupado = ref(false)
async function pegar(c: CasoNaLista) {
  ocupado.value = true
  const deu = await api(`/moderacao/casos/${c.id}/acoes`, { method: 'POST', body: { acao: 'assumir' } }) !== undefined
  if (deu) {
    avisar(`O caso nº ${c.numero} está com você`)
    await navigateTo(`/moderacao/casos/${c.id}`)
  }
  // Alguém pode ter chegado antes.
  else await Promise.all([refresh(), atualizarContagens()])
  ocupado.value = false
}
</script>

<template>
  <div class="mt-6 grid gap-3 sm:grid-cols-2" :class="lista === 'encerrados' && 'lg:grid-cols-[1fr_1fr_1fr]'">
    <input v-model="digitado" type="search" maxlength="100" class="input w-full" placeholder="Número, produto ou loja" aria-label="Buscar casos">
    <select v-model="motivo" class="select w-full" aria-label="Motivo">
      <option value="">Todos os motivos</option>
      <option v-for="(rotulo, m) in motivosModeracao" :key="m" :value="m">{{ rotulo }}</option>
    </select>
    <select v-if="lista === 'encerrados'" v-model="decisao" class="select w-full" aria-label="Decisão">
      <option value="">Todas as decisões</option>
      <option v-for="(rotulo, d) in decisoesModeracao" :key="d" :value="d">{{ rotulo }}</option>
    </select>
  </div>
  <Alerta tipo="erro" v-if="error" role="alert" class="mt-4">Não deu para carregar os casos. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
  <template v-else-if="data?.casos.length">
    <p class="mt-4 text-sm text-base-content/70" aria-live="polite">{{ contar(data.total, 'caso', 'casos') }}</p>
    <ul class="mt-2 space-y-3">
      <CartaoCaso v-for="c in data.casos" :key="c.id" :caso="c">
        <button v-if="assumir" class="btn btn-primary" :disabled="ocupado" :aria-label="`Assumir o caso nº ${c.numero}`" @click="pegar(c)">Assumir</button>
      </CartaoCaso>
    </ul>
    <nav v-if="paginas > 1" aria-label="Páginas" class="mt-4 flex flex-wrap items-center gap-4">
      <button class="btn" :disabled="pagina <= 1" @click="pagina--">Anterior</button>
      <span>Página {{ pagina }} de {{ paginas }}</span>
      <button class="btn" :disabled="pagina >= paginas" @click="pagina++">Próxima</button>
    </nav>
  </template>
  <p v-else class="cartao mt-4 p-8 text-base-content/70">{{ filtrando ? 'Nenhum caso encontrado.' : vazio }}</p>
</template>
