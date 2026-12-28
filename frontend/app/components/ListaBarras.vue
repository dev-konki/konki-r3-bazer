<script setup lang="ts">
const props = defineProps<{ titulo: string, itens: { nome: string, valor: number, para?: string }[], sufixo?: string }>()
const maior = computed(() => Math.max(1, ...props.itens.map(i => i.valor)))
</script>

<template>
  <section class="cartao p-5">
    <h2 class="text-lg">{{ titulo }}</h2>
    <ol v-if="itens.length" class="mt-3 space-y-3">
      <li v-for="(i, n) in itens" :key="n" class="text-sm">
        <div class="flex justify-between gap-4">
          <NuxtLink v-if="i.para" :to="i.para" class="underline underline-offset-4">{{ i.nome }}</NuxtLink>
          <span v-else class="min-w-0 break-words">{{ i.nome }}</span>
          <span class="shrink-0 tabular-nums">{{ formatarNumero(i.valor) }}{{ sufixo }}</span>
        </div>
        <div class="mt-1 h-2"><div class="h-full rounded-r bg-anil" :style="{ width: `${i.valor / maior * 100}%` }" /></div>
      </li>
    </ol>
    <p v-else class="mt-3 text-nevoa">Ainda não há dados.</p>
  </section>
</template>
