<script setup lang="ts">
const props = defineProps<{ titulo: string, medida: string, pontos: { nome: string, valor: number }[] }>()
const maior = computed(() => Math.max(1, ...props.pontos.map(p => p.valor)))
</script>

<template>
  <figure class="cartao p-5">
    <figcaption class="font-titulo text-lg font-semibold">{{ titulo }}</figcaption>
    <div class="mt-8 flex h-40 items-end gap-0.5 border-b border-linha" aria-hidden="true">
      <div v-for="(p, i) in pontos" :key="p.nome" class="group relative flex h-full flex-1 items-end justify-center hover:bg-parede">
        <div class="relative w-full max-w-6 rounded-t bg-anil group-hover:bg-anil-escuro" :style="{ height: `${p.valor / maior * 100}%` }">
          <span
            class="absolute bottom-full left-1/2 mb-1 -translate-x-1/2 rounded text-xs whitespace-nowrap tabular-nums group-hover:block"
            :class="i === pontos.length - 1 ? 'block' : 'hidden'"
          >{{ formatarNumero(p.valor) }}</span>
        </div>
      </div>
    </div>
    <div class="mt-1 flex gap-0.5 text-center text-xs text-nevoa" aria-hidden="true">
      <span v-for="p in pontos" :key="p.nome" class="flex-1">{{ p.nome }}</span>
    </div>
    <details class="mt-3 text-sm">
      <summary class="inline-flex min-h-9 items-center text-anil underline underline-offset-4">Ver em tabela</summary>
      <table class="mt-1 text-left tabular-nums">
        <thead><tr><th class="pr-8 font-medium">Período</th><th class="font-medium">{{ medida }}</th></tr></thead>
        <tbody><tr v-for="p in pontos" :key="p.nome"><td class="pr-8">{{ p.nome }}</td><td>{{ formatarNumero(p.valor) }}</td></tr></tbody>
      </table>
    </details>
  </figure>
</template>
