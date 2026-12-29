<script setup lang="ts">
/** Filtro de uma escolha, todo à vista. No celular, rola de lado. */
defineProps<{ rotulo: string, opcoes: Record<string, string> }>()
const escolha = defineModel<string>({ required: true })
</script>

<template>
  <div role="group" :aria-label="rotulo" class="-mx-4 flex gap-2 overflow-x-auto px-4 py-1 [scrollbar-width:none] sm:mx-0 sm:flex-wrap sm:px-0">
    <button v-for="(nome, v) in opcoes" :key="v" type="button" class="btn shrink-0 whitespace-nowrap rounded-full text-sm font-medium" :class="escolha === v && 'btn-neutral'" :aria-pressed="escolha === v" @click="escolha = String(v)">{{ nome }}</button>
  </div>
</template>
