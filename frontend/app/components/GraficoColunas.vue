<script setup lang="ts">
const props = defineProps<{ titulo: string, medida: string, pontos: { nome: string, valor: number }[] }>()
const maior = computed(() => Math.max(1, ...props.pontos.map(p => p.valor)))
const ultimo = computed(() => props.pontos.length - 1)
/** A coluna apontada mostra o valor no alto, longe das vizinhas. */
const apontada = ref<number>()
/** Com muitas colunas, só algumas levam o nome embaixo, contando a partir da última. */
const passo = computed(() => props.pontos.length <= 8 ? 1 : Math.ceil(props.pontos.length / 6))
</script>

<template>
  <figure class="cartao p-5">
    <figcaption class="font-titulo text-lg font-semibold">{{ titulo }}</figcaption>
    <div class="mt-8 flex h-40 items-end gap-0.5 border-b border-linha" aria-hidden="true" @pointerleave="apontada = undefined">
      <div v-for="(p, i) in pontos" :key="i" class="relative flex h-full flex-1 items-end justify-center" :class="i === apontada && 'bg-parede'" @pointerenter="apontada = i">
        <div class="relative w-full max-w-6 rounded-t" :class="i === apontada ? 'bg-anil-escuro' : 'bg-anil'" :style="{ height: `${p.valor / maior * 100}%` }">
          <!-- Com colunas estreitas, o valor da última cairia sobre a vizinha. -->
          <span v-if="i === ultimo && apontada === undefined && pontos.length <= 13" class="absolute bottom-full left-1/2 mb-1 -translate-x-1/2 text-xs tabular-nums">{{ formatarNumero(p.valor) }}</span>
        </div>
        <span
          v-if="i === apontada" class="pointer-events-none absolute bottom-full mb-1 text-xs whitespace-nowrap tabular-nums"
          :class="i > pontos.length * 0.8 ? 'right-0' : i < pontos.length * 0.2 ? 'left-0' : 'left-1/2 -translate-x-1/2'"
        >{{ p.nome }}: {{ formatarNumero(p.valor) }}</span>
      </div>
    </div>
    <div class="mt-1 flex h-4 gap-0.5 text-xs text-nevoa" aria-hidden="true">
      <span v-for="(p, i) in pontos" :key="i" class="flex min-w-0 flex-1 justify-center whitespace-nowrap"><template v-if="(ultimo - i) % passo === 0">{{ p.nome }}</template></span>
    </div>
    <details class="mt-3 text-sm">
      <summary class="inline-flex min-h-9 items-center text-anil underline underline-offset-4">Ver em tabela</summary>
      <table class="mt-1 text-left tabular-nums">
        <thead><tr><th class="pr-8 font-medium">Período</th><th class="font-medium">{{ medida }}</th></tr></thead>
        <tbody><tr v-for="(p, i) in pontos" :key="i"><td class="pr-8">{{ p.nome }}</td><td>{{ formatarNumero(p.valor) }}</td></tr></tbody>
      </table>
    </details>
  </figure>
</template>
