<script setup lang="ts">
const props = defineProps<{ inicial?: string, loja?: string, dica?: string }>()
const termo = ref(props.inicial ?? '')
watch(() => props.inicial, (v) => { termo.value = v ?? '' })

const rota = useRoute()
function buscar() {
  const atual = rota.path === '/buscar' ? rota.query : {}
  return navigateTo({ path: '/buscar', query: {
    ...atual,
    q: termo.value.trim() || undefined,
    loja: props.loja ?? atual.loja,
  } })
}
</script>

<template>
  <form role="search" class="flex w-full gap-2" @submit.prevent="buscar">
    <input v-model="termo" type="search" class="campo" :placeholder="dica ?? 'Vestido, jeans, algodão'" :aria-label="dica ?? 'Buscar produtos'">
    <button class="botao">Buscar</button>
  </form>
</template>
