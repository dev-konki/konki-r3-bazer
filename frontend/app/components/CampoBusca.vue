<script setup lang="ts">
const props = defineProps<{ inicial?: string, loja?: string, dica?: string }>()
const termo = ref(props.inicial ?? '')
watch(() => props.inicial, (v) => { termo.value = v ?? '' })

const rota = useRoute()
/** Em /buscar, um texto novo mantém os filtros e volta à primeira página. */
const mantidos = computed(() => {
  const { q, pagina, ...filtros } = rota.path === '/buscar' ? rota.query : {}
  return Object.fromEntries(Object.entries({ ...filtros, ...(props.loja && { loja: props.loja }) })
    .filter((x): x is [string, string] => typeof x[1] === 'string' && x[1] !== ''))
})
const buscar = () => navigateTo({ path: '/buscar', query: { ...mantidos.value, q: termo.value.trim() || undefined } })
</script>

<template>
  <!-- O action e os nomes fazem a busca funcionar antes de o JavaScript carregar. -->
  <form role="search" action="/buscar" class="flex w-full items-center rounded-full bg-base-200 pr-4 focus-within:outline-2 focus-within:outline-secondary" @submit.prevent="buscar">
    <input v-for="(valor, nome) in mantidos" :key="nome" type="hidden" :name="String(nome)" :value="valor">
    <button class="btn btn-ghost btn-circle shrink-0" aria-label="Buscar"><Icone nome="busca" /></button>
    <input v-model="termo" name="q" type="search" class="min-h-11 w-full min-w-0 bg-transparent text-base outline-none placeholder:text-base-content/70" :placeholder="dica ?? 'Vestido, jeans, algodão'" :aria-label="dica ?? 'Buscar produtos'">
  </form>
</template>
