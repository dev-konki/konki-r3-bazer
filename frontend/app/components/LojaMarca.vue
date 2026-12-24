<script setup lang="ts">
defineProps<{ loja: Pick<Loja, 'nome' | 'cor'> }>()
</script>

<template>
  <span
    class="grid size-12 shrink-0 place-items-center rounded-full font-titulo text-xl font-bold text-tinta"
    :style="{ backgroundColor: `color-mix(in oklab, ${loja.cor} 35%, white)` }"
    aria-hidden="true"
  >{{ loja.nome.charAt(0) }}</span>
</template>
