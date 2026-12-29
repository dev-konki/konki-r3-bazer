<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Clientes' })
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
const { data, error, refresh } = await useFetch<PaginaClientes>('/api/admin/clientes', { query: { busca, pagina } })
const paginas = computed(() => Math.max(1, Math.ceil((data.value?.total ?? 0) / (data.value?.porPagina ?? 1))))

const ocupado = ref(false)
async function bloquear(c: ClienteNaLista) {
  ocupado.value = true
  const bloqueado = !c.bloqueado
  if (await api(`/admin/clientes/${c.id}`, { method: 'PATCH', body: { bloqueado } }) !== undefined) avisar(bloqueado ? 'Cliente bloqueado' : 'Cliente desbloqueado')
  await refresh()
  ocupado.value = false
}
const excluindo = ref<ClienteNaLista>()
const confirmar = computed({ get: () => !!excluindo.value, set: (v) => { if (!v) excluindo.value = undefined } })
async function excluir() {
  ocupado.value = true
  if (await api(`/admin/clientes/${excluindo.value!.id}`, { method: 'DELETE' }) !== undefined) avisar('Conta excluída')
  excluindo.value = undefined
  // O último da página leva junto a página.
  if (data.value?.clientes.length === 1 && pagina.value > 1) pagina.value--
  else await refresh()
  ocupado.value = false
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Clientes</h1>
    <input v-model="digitado" type="search" maxlength="100" class="input w-full mt-6" placeholder="Nome ou e-mail" aria-label="Buscar clientes">
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-4">Não deu para carregar os clientes. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <template v-else-if="data?.clientes.length">
      <p class="mt-4 text-sm text-base-content/70" aria-live="polite">{{ contar(data.total, 'cliente', 'clientes') }}</p>
      <ul class="cartao mt-2 divide-y divide-base-300">
        <li v-for="c in data.clientes" :key="c.id" class="flex flex-wrap items-center justify-between gap-x-6 px-5 py-3">
          <div class="min-w-0">
            <p class="font-medium break-words">{{ c.nome }} <span v-if="c.bloqueado" class="text-error">bloqueado</span></p>
            <p class="text-sm break-words text-base-content/70">{{ c.email }}</p>
            <p class="text-sm text-base-content/70">Desde {{ formatarData(c.desde) }}, último acesso em {{ formatarData(c.ultimoAcesso) }}</p>
          </div>
          <div class="flex gap-4">
            <button class="min-h-11 text-sm link" :class="c.bloqueado ? 'text-primary' : 'text-error'" :disabled="ocupado" :aria-label="`${c.bloqueado ? 'Desbloquear' : 'Bloquear'} ${c.nome}`" @click="bloquear(c)">{{ c.bloqueado ? 'Desbloquear' : 'Bloquear' }}</button>
            <button class="min-h-11 text-sm link link-error" :disabled="ocupado" :aria-label="`Excluir a conta de ${c.nome}`" @click="excluindo = c">Excluir</button>
          </div>
        </li>
      </ul>
      <nav v-if="paginas > 1" aria-label="Páginas" class="mt-4 flex flex-wrap items-center gap-4">
        <button class="btn" :disabled="pagina <= 1" @click="pagina--">Anterior</button>
        <span>Página {{ pagina }} de {{ paginas }}</span>
        <button class="btn" :disabled="pagina >= paginas" @click="pagina++">Próxima</button>
      </nav>
    </template>
    <p v-else class="cartao mt-4 p-8 text-base-content/70">{{ busca ? 'Nenhum cliente encontrado.' : 'Nenhum cliente ainda.' }}</p>
    <Janela v-model="confirmar" :titulo="`Excluir a conta de ${excluindo?.nome}?`">
      <p class="mt-3">Os dados e os favoritos são apagados de vez, aqui e no login. Use quando a própria pessoa pedir. Para impedir o acesso, bloqueie.</p>
      <div class="mt-5 flex gap-3">
        <button class="btn btn-error" :disabled="ocupado" @click="excluir">Excluir a conta</button>
        <button class="btn" @click="confirmar = false">Cancelar</button>
      </div>
    </Janela>
  </div>
</template>
