<script setup lang="ts">
defineProps<{ fatura: Fatura }>()
const estilo = { aberta: 'badge-warning', atrasada: 'badge-error', paga: 'badge-success', cancelada: 'text-base-content/70' }
</script>

<template>
  <span class="badge h-auto py-1 text-sm font-medium" :class="estilo[fatura.situacao]">{{ situacaoDaFatura(fatura) }}</span>
</template>
