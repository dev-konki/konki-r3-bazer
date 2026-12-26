<script setup lang="ts">
defineProps<{ produto: CartaoPublico, loja: string }>()
</script>

<template>
  <NuxtLink :to="`/lojas/${loja}/${produto.slug}`" class="group block">
    <div class="relative">
      <img
        v-if="produto.foto" :src="urlImagem(produto.foto, 400)" :srcset="`${urlImagem(produto.foto, 400)} 1x, ${urlImagem(produto.foto, 900)} 2x`"
        alt="" loading="lazy" class="aspect-4/5 w-full rounded-lg bg-linha object-cover"
      >
      <div v-else class="aspect-4/5 w-full rounded-lg bg-linha" />
      <EtiquetaPreco :centavos="produto.precoCentavos" class="absolute bottom-3 left-3" />
    </div>
    <p class="mt-3 font-medium break-words underline-offset-4 group-hover:underline">{{ produto.nome }}</p>
    <p v-if="produto.marca" class="text-sm text-nevoa">{{ produto.marca }}</p>
    <p v-if="!produto.disponivel" class="text-sm font-medium text-alerta">Indisponível</p>
  </NuxtLink>
</template>
