<script setup lang="ts">
const props = defineProps<{ rotulo: string, usado: number, limite: number }>()
const cheio = computed(() => props.usado >= props.limite)
</script>

<template>
  <div>
    <div class="flex justify-between gap-3 text-sm">
      <span>{{ rotulo }}</span>
      <span class="whitespace-nowrap tabular-nums" :class="cheio && 'font-semibold text-error'">{{ formatarNumero(usado) }} de {{ formatarNumero(limite) }}</span>
    </div>
    <progress class="progress mt-1.5 block" :class="cheio ? 'progress-error' : 'progress-primary'" :value="Math.min(usado, Math.max(1, limite))" :max="Math.max(1, limite)" :aria-label="rotulo" />
  </div>
</template>
