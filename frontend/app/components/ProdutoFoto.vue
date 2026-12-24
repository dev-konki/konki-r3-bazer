<script setup lang="ts">
defineProps<{ produto: Pick<Produto, 'peca' | 'cor' | 'nome'> }>()
</script>

<template>
  <div
    class="grid aspect-4/5 place-items-center overflow-hidden pb-[14%]"
    :style="{ backgroundColor: `color-mix(in oklab, ${produto.cor} 16%, white)` }"
    role="img"
    :aria-label="`Imagem de exemplo: ${produto.nome}`"
  >
    <PecaDesenho :peca="produto.peca" :cor="produto.cor" class="h-3/4 w-3/4" />
  </div>
</template>
