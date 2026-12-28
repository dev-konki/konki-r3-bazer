<script setup lang="ts">
const props = defineProps<{ rotulo: string, usado: number, limite: number }>()
const cheio = computed(() => props.usado >= props.limite)
</script>

<template>
  <div>
    <div class="flex justify-between gap-3 text-sm">
      <span>{{ rotulo }}</span>
      <span class="whitespace-nowrap tabular-nums" :class="cheio && 'font-semibold text-alerta'">{{ formatarNumero(usado) }} de {{ formatarNumero(limite) }}</span>
    </div>
    <div class="mt-1.5 h-2 overflow-hidden rounded-full bg-linha">
      <div class="h-full rounded-full" :class="cheio ? 'bg-alerta' : 'bg-anil'" :style="{ width: `${Math.min(100, usado / Math.max(1, limite) * 100)}%` }" />
    </div>
  </div>
</template>
