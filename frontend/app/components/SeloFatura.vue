<script setup lang="ts">
defineProps<{ fatura: Fatura }>()
const estilo = { aberta: 'bg-etiqueta text-tinta', atrasada: 'bg-alerta text-white', paga: 'bg-parede text-tinta', cancelada: 'bg-parede text-nevoa' }
</script>

<template>
  <span class="inline-block rounded px-2 py-1 text-sm font-medium" :class="estilo[fatura.situacao]">{{ situacaoDaFatura(fatura) }}</span>
</template>
