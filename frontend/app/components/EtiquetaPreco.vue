<script setup lang="ts">
defineProps<{ centavos: number | null }>()
</script>

<template>
  <span class="etiqueta inline-flex items-center bg-etiqueta py-1 pr-2.5 pl-6 text-sm font-semibold tabular-nums text-tinta">
    {{ centavos === null ? 'Consulte' : formatarPreco(centavos) }}
  </span>
</template>

<style scoped>
/* Etiqueta de roupa: ponta chanfrada e furo do cordão. */
.etiqueta {
  clip-path: polygon(10px 0, 100% 0, 100% 100%, 10px 100%, 0 70%, 0 30%);
  mask: radial-gradient(circle 3px at 13px 50%, transparent 96%, black);
}
</style>
