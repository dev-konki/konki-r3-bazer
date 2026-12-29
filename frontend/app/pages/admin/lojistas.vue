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
    <h1 class="text-2xl sm:text-3xl">Lojistas</h1>
    <p class="mt-1 text-base-content/70">Donos e equipes das lojas, inclusive quem já saiu de todas.</p>
    <input v-model="digitado" type="search" maxlength="100" class="input w-full mt-6" placeholder="Nome ou e-mail" aria-label="Buscar lojistas">
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-4">Não deu para carregar os lojistas. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <template v-else-if="data?.lojistas.length">
      <p class="mt-4 text-sm text-base-content/70" aria-live="polite">{{ contar(data.total, 'lojista', 'lojistas') }}</p>
      <ul class="cartao mt-2 divide-y divide-base-300">
        <li v-for="p in data.lojistas" :key="p.id" class="flex items-center justify-between gap-3 py-3 pr-2 pl-4 sm:pl-5">
          <div class="min-w-0">
            <p class="font-medium break-words">{{ p.nome }}</p>
            <p class="text-sm break-words text-base-content/70">{{ p.email }}</p>
            <p class="text-sm text-base-content/70">{{ p.vinculos.join(', ') || 'Sem loja' }}{{ p.convitePendente ? '. Ainda não entrou' : '' }}</p>
          </div>
          <MenuAcoes v-if="!p.dono" :rotulo="`Ações de ${p.nome}`"><li><button class="text-error" :disabled="ocupado" @click="excluindo = p">Excluir a conta</button></li></MenuAcoes>
          <p v-else class="max-w-40 shrink-0 pr-2 text-right text-sm text-base-content/70 max-sm:max-w-28">Para excluir, troque o dono ou exclua a empresa</p>
        </li>
      </ul>
      <nav v-if="paginas > 1" aria-label="Páginas" class="mt-4 flex flex-wrap items-center gap-4">
        <button class="btn" :disabled="pagina <= 1" @click="pagina--">Anterior</button>
        <span>Página {{ pagina }} de {{ paginas }}</span>
        <button class="btn" :disabled="pagina >= paginas" @click="pagina++">Próxima</button>
      </nav>
    </template>
    <p v-else class="cartao mt-4 p-5 sm:p-8 text-base-content/70">{{ busca ? 'Nenhum lojista encontrado.' : 'Nenhum lojista ainda.' }}</p>
    <Janela v-model="confirmar" :titulo="`Excluir a conta de ${excluindo?.nome}?`">
      <p class="mt-3">O nome, o e-mail e o acesso são apagados de vez, aqui e no login{{ excluindo?.vinculos.length ? ', e a pessoa sai das equipes' : '' }}. Use quando ela pedir. O que ela alterou nas lojas continua no histórico, sem o nome dela.</p>
      <div class="mt-5 flex gap-3">
        <button class="btn btn-error" :disabled="ocupado" @click="excluir">Excluir a conta</button>
        <button class="btn" @click="confirmar = false">Cancelar</button>
      </div>
    </Janela>
  </div>
</template>
