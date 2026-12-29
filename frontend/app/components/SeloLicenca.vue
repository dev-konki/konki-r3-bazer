<script setup lang="ts">
const props = defineProps<{ licenca: Pick<Licenca, 'diasRestantes' | 'diasTolerancia' | 'suspensa'> }>()
const situacao = computed(() => situacaoLicenca(props.licenca))
const texto = computed(() => {
  const l = props.licenca
  if (situacao.value === 'vigente') return l.diasRestantes ? `Vence em ${contar(l.diasRestantes, 'dia', 'dias')}` : 'Vence hoje'
  if (situacao.value === 'tolerancia') return `Vencida, sai da vitrine em ${contar(l.diasTolerancia + l.diasRestantes + 1, 'dia', 'dias')}`
  return situacao.value === 'suspensa' ? 'Licença suspensa' : 'Vencida, fora da vitrine'
})
const estilo = { vigente: '', tolerancia: 'badge-warning', vencida: 'badge-error', suspensa: 'badge-error' }
</script>

<template>
  <span class="badge h-auto py-1 text-sm font-medium" :class="estilo[situacao]">{{ texto }}</span>
</template>
