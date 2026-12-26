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
    <input v-model="digitado" type="search" maxlength="100" class="campo mt-6" placeholder="Nome ou e-mail" aria-label="Buscar clientes">
    <p v-if="error" role="alert" class="cartao mt-4 p-8">Não deu para carregar os clientes. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <template v-else-if="data?.clientes.length">
      <p class="mt-4 text-sm text-nevoa" aria-live="polite">{{ contar(data.total, 'cliente', 'clientes') }}</p>
      <ul class="cartao mt-2 divide-y divide-linha">
        <li v-for="c in data.clientes" :key="c.id" class="flex flex-wrap items-center justify-between gap-x-6 px-5 py-3">
          <div class="min-w-0">
            <p class="font-medium break-words">{{ c.nome }} <span v-if="c.bloqueado" class="text-alerta">bloqueado</span></p>
            <p class="text-sm break-words text-nevoa">{{ c.email }}</p>
            <p class="text-sm text-nevoa">Desde {{ formatarData(c.desde) }}, último acesso em {{ formatarData(c.ultimoAcesso) }}</p>
          </div>
          <div class="flex gap-4">
            <button class="min-h-11 text-sm underline underline-offset-4" :class="c.bloqueado ? 'text-anil' : 'text-alerta'" :disabled="ocupado" :aria-label="`${c.bloqueado ? 'Desbloquear' : 'Bloquear'} ${c.nome}`" @click="bloquear(c)">{{ c.bloqueado ? 'Desbloquear' : 'Bloquear' }}</button>
            <button class="min-h-11 text-sm text-alerta underline underline-offset-4" :disabled="ocupado" :aria-label="`Excluir a conta de ${c.nome}`" @click="excluindo = c">Excluir</button>
          </div>
        </li>
      </ul>
      <nav v-if="paginas > 1" aria-label="Páginas" class="mt-4 flex flex-wrap items-center gap-4">
        <button class="botao-leve disabled:opacity-40" :disabled="pagina <= 1" @click="pagina--">Anterior</button>
        <span>Página {{ pagina }} de {{ paginas }}</span>
        <button class="botao-leve disabled:opacity-40" :disabled="pagina >= paginas" @click="pagina++">Próxima</button>
      </nav>
    </template>
    <p v-else class="cartao mt-4 p-8 text-nevoa">{{ busca ? 'Nenhum cliente encontrado.' : 'Nenhum cliente ainda.' }}</p>
    <Janela v-model="confirmar" :titulo="`Excluir a conta de ${excluindo?.nome}?`">
      <p class="mt-3">Os dados e os favoritos são apagados de vez, aqui e no login. Use quando a própria pessoa pedir. Para impedir o acesso, bloqueie.</p>
      <div class="mt-5 flex gap-3">
        <button class="botao bg-alerta hover:bg-alerta" :disabled="ocupado" @click="excluir">Excluir a conta</button>
        <button class="botao-leve" @click="confirmar = false">Cancelar</button>
      </div>
    </Janela>
  </div>
</template>
