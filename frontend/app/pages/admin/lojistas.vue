<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Lojistas' })
const { avisar } = useAviso()
const api = useApi()
const digitado = ref('')
const busca = ref('')
const pagina = ref(1)
let espera: ReturnType<typeof setTimeout> | undefined
watch(digitado, (v) => {
  clearTimeout(espera)
  espera = setTimeout(() => { busca.value = v.trim() }, 300)
})
onBeforeUnmount(() => clearTimeout(espera))
watch(busca, () => { pagina.value = 1 }, { flush: 'sync' })
const { data, error, refresh } = await useFetch<PaginaLojistas>('/api/admin/lojistas', { query: { busca, pagina } })
const paginas = computed(() => Math.max(1, Math.ceil((data.value?.total ?? 0) / (data.value?.porPagina ?? 1))))

const ocupado = ref(false)
const excluindo = ref<Lojista>()
const confirmar = computed({ get: () => !!excluindo.value, set: (v) => { if (!v) excluindo.value = undefined } })
async function excluir() {
  ocupado.value = true
  if (await api(`/admin/lojistas/${excluindo.value!.id}`, { method: 'DELETE' }) !== undefined) avisar('Conta excluída')
  excluindo.value = undefined
  // O último da página leva junto a página.
  if (data.value?.lojistas.length === 1 && pagina.value > 1) pagina.value--
  else await refresh()
  ocupado.value = false
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Lojistas</h1>
    <p class="mt-1 text-nevoa">Donos e equipes das lojas, inclusive quem já saiu de todas.</p>
    <input v-model="digitado" type="search" maxlength="100" class="campo mt-6" placeholder="Nome ou e-mail" aria-label="Buscar lojistas">
    <p v-if="error" role="alert" class="cartao mt-4 p-8">Não deu para carregar os lojistas. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <template v-else-if="data?.lojistas.length">
      <p class="mt-4 text-sm text-nevoa" aria-live="polite">{{ contar(data.total, 'lojista', 'lojistas') }}</p>
      <ul class="cartao mt-2 divide-y divide-linha">
        <li v-for="p in data.lojistas" :key="p.id" class="flex flex-wrap items-center justify-between gap-x-6 px-5 py-3">
          <div class="min-w-0">
            <p class="font-medium break-words">{{ p.nome }}</p>
            <p class="text-sm break-words text-nevoa">{{ p.email }}</p>
            <p class="text-sm text-nevoa">{{ p.vinculos.join(', ') || 'Sem loja' }}{{ p.convitePendente ? '. Ainda não entrou' : '' }}</p>
          </div>
          <div class="flex gap-4">
            <button v-if="!p.dono" class="min-h-11 text-sm text-alerta underline underline-offset-4" :disabled="ocupado" :aria-label="`Excluir a conta de ${p.nome}`" @click="excluindo = p">Excluir</button>
            <p v-else class="text-sm text-nevoa">Para excluir, troque o dono<br>ou exclua a empresa</p>
          </div>
        </li>
      </ul>
      <nav v-if="paginas > 1" aria-label="Páginas" class="mt-4 flex flex-wrap items-center gap-4">
        <button class="botao-leve disabled:opacity-40" :disabled="pagina <= 1" @click="pagina--">Anterior</button>
        <span>Página {{ pagina }} de {{ paginas }}</span>
        <button class="botao-leve disabled:opacity-40" :disabled="pagina >= paginas" @click="pagina++">Próxima</button>
      </nav>
    </template>
    <p v-else class="cartao mt-4 p-8 text-nevoa">{{ busca ? 'Nenhum lojista encontrado.' : 'Nenhum lojista ainda.' }}</p>
    <Janela v-model="confirmar" :titulo="`Excluir a conta de ${excluindo?.nome}?`">
      <p class="mt-3">O nome, o e-mail e o acesso são apagados de vez, aqui e no login{{ excluindo?.vinculos.length ? ', e a pessoa sai das equipes' : '' }}. Use quando ela pedir. O que ela alterou nas lojas continua no histórico, sem o nome dela.</p>
      <div class="mt-5 flex gap-3">
        <button class="botao bg-alerta hover:bg-alerta" :disabled="ocupado" @click="excluir">Excluir a conta</button>
        <button class="botao-leve" @click="confirmar = false">Cancelar</button>
      </div>
    </Janela>
  </div>
</template>
