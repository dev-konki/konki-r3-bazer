<script setup lang="ts">
/** O preço de antes, para acompanhar a etiqueta. Não mostra nada fora de promoção. */
const props = defineProps<{ produto: CartaoPublico, comPrazo?: boolean }>()
const queda = computed(() => {
  const { precoCentavos: agora, precoAntesCentavos: antes } = props.produto
  return agora !== null && antes ? Math.round((1 - agora / antes) * 100) : 0
})
</script>

<template>
  <p v-if="produto.precoAntesCentavos">
    <span class="sr-only">Preço antes da promoção: </span><s class="text-nevoa tabular-nums">{{ formatarPreco(produto.precoAntesCentavos) }}</s>{{ ' ' }}
    <span v-if="queda" class="font-semibold">{{ queda }}% a menos</span><template v-if="comPrazo && produto.promocaoAte">, até {{ formatarData(produto.promocaoAte) }}</template>
  </p>
</template>
