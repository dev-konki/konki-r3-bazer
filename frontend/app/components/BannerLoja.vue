<script setup lang="ts">
defineProps<{ banner: BannerPublico }>()
</script>

<template>
  <div class="overflow-hidden rounded-box bg-accent text-accent-content">
    <img v-if="banner.imagem" :src="urlImagem(banner.imagem, 900)" :srcset="`${urlImagem(banner.imagem, 900)} 1x, ${urlImagem(banner.imagem, 1600)} 2x`" alt="" class="aspect-2/1 max-h-80 w-full object-cover">
    <div class="px-5 py-4">
      <p class="font-titulo text-xl font-semibold break-words">{{ banner.titulo }}</p>
      <p v-if="banner.texto" class="break-words">{{ banner.texto }}</p>
    </div>
  </div>
</template>
