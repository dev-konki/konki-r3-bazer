<script setup lang="ts">
/** O preço de agora e, em promoção, o de antes. */
const props = defineProps<{ produto: CartaoPublico, comPrazo?: boolean }>()
const queda = computed(() => {
  const { precoCentavos: agora, precoAntesCentavos: antes } = props.produto
  return agora !== null && antes ? Math.round((1 - agora / antes) * 100) : 0
})
</script>

<template>
  <div>
    <p class="flex flex-wrap items-center gap-x-2 tabular-nums">
      <span v-if="produto.precoAntesCentavos" class="text-[0.8em] text-base-content/70"><span class="sr-only">Preço antes da promoção: </span><s>{{ formatarPreco(produto.precoAntesCentavos) }}</s></span>
      <strong class="font-semibold">{{ produto.precoCentavos === null ? 'Consulte o preço' : formatarPreco(produto.precoCentavos) }}</strong>
      <span v-if="queda" class="badge badge-error badge-sm font-semibold">-{{ queda }}%</span>
    </p>
    <p v-if="comPrazo && produto.precoAntesCentavos && produto.promocaoAte" class="mt-1 text-sm text-base-content/70">Promoção até {{ formatarData(produto.promocaoAte) }}</p>
  </div>
</template>
