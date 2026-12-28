<script setup lang="ts">
defineProps<{ campanha: FaixaPublica, para: string }>()
</script>

<template>
  <NuxtLink :to="para" class="group flex items-center justify-between gap-6 rounded-lg bg-tinta px-6 py-6 text-white sm:px-10">
    <span class="min-w-0">
      <span class="block font-titulo text-2xl font-semibold text-balance break-words sm:text-3xl">{{ campanha.titulo }}</span>
      <span v-if="campanha.texto" class="mt-2 block break-words">{{ campanha.texto }}</span>
      <span class="mt-4 inline-block font-medium text-etiqueta underline underline-offset-4">Ver as peças</span>
    </span>
    <span class="hidden shrink-0 gap-3 sm:flex">
      <img v-for="f in campanha.fotos" :key="f" :src="urlImagem(f, 400)" alt="" loading="lazy" class="aspect-4/5 w-24 rounded object-cover lg:w-28">
    </span>
  </NuxtLink>
</template>
