<script setup lang="ts">
defineProps<{ campanha: Campanha }>()
const { produtosDaCampanha } = useDados()
</script>

<template>
  <NuxtLink :to="`/campanhas/${campanha.id}`" class="group flex items-center justify-between gap-6 overflow-hidden rounded-lg bg-tinta px-6 py-6 text-white sm:px-10">
    <span>
      <span class="block font-titulo text-2xl font-semibold text-balance sm:text-3xl">{{ campanha.titulo }}</span>
      <span class="mt-2 block">{{ campanha.texto }}</span>
      <span class="mt-4 inline-block font-medium text-etiqueta underline underline-offset-4">Ver as peças</span>
    </span>
    <span class="hidden shrink-0 gap-3 sm:flex" aria-hidden="true">
      <ProdutoFoto v-for="p in produtosDaCampanha(campanha).slice(0, 3)" :key="p.id" :produto="p" class="w-24 rounded lg:w-28" />
    </span>
  </NuxtLink>
</template>
