<script setup lang="ts">
defineProps<{ campanha: FaixaPublica, para: string, /** A do alto da página inicial. */ grande?: boolean }>()
</script>

<template>
  <NuxtLink :to="para" class="group grid overflow-hidden rounded-box bg-neutral text-neutral-content sm:grid-cols-[2fr_3fr]">
    <!-- No celular, as fotos vêm antes do texto. -->
    <span class="grid auto-cols-fr grid-flow-col gap-px sm:order-last" :class="grande ? 'h-72 sm:h-80 lg:h-112' : 'h-44 sm:h-56'">
      <img v-for="f in campanha.fotos" :key="f" :src="urlImagem(f, 900)" alt="" :loading="grande ? 'eager' : 'lazy'" class="size-full object-cover">
    </span>
    <span class="flex min-w-0 flex-col items-start justify-center p-5 sm:p-8 lg:p-12">
      <span class="block font-titulo font-bold text-balance break-words" :class="grande ? 'text-3xl lg:text-5xl' : 'text-2xl lg:text-3xl'">{{ campanha.titulo }}</span>
      <span v-if="campanha.texto" class="mt-2 block break-words">{{ campanha.texto }}</span>
      <span class="btn mt-5">Ver as peças</span>
    </span>
  </NuxtLink>
</template>
