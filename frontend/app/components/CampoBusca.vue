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
  <form role="search" action="/buscar" class="join w-full" @submit.prevent="buscar">
    <input v-for="(valor, nome) in mantidos" :key="nome" type="hidden" :name="String(nome)" :value="valor">
    <input v-model="termo" name="q" type="search" class="input join-item w-full" :placeholder="dica ?? 'Vestido, jeans, algodão'" :aria-label="dica ?? 'Buscar produtos'">
    <button class="btn btn-primary join-item" aria-label="Buscar"><Icone nome="busca" /><span class="max-sm:hidden">Buscar</span></button>
  </form>
</template>
