<script setup lang="ts">
/** Um recado dentro da página. O texto fica em um bloco só: o alert do daisyUI põe cada filho em uma coluna. */
const { tipo = 'aviso' } = defineProps<{ tipo?: 'aviso' | 'erro' }>()
</script>

<template>
  <div class="alert text-base" :class="tipo === 'erro' ? 'alert-error alert-soft' : 'border-warning bg-warning/20 text-base-content'">
    <div class="min-w-0 break-words"><slot /></div>
  </div>
</template>
