<script setup lang="ts">
defineProps<{ loja: Pick<Loja, 'nome' | 'cor' | 'logo'> }>()
</script>

<template>
  <img v-if="loja.logo" :src="loja.logo" alt="" class="size-12 shrink-0 rounded-full object-cover">
  <span
    v-else
    class="grid size-12 shrink-0 place-items-center rounded-full font-titulo text-xl font-bold text-base-content"
    :style="{ backgroundColor: `color-mix(in oklab, ${loja.cor} 35%, white)` }"
    aria-hidden="true"
  >{{ loja.nome.charAt(0) }}</span>
</template>
