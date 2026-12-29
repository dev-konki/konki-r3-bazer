<script setup lang="ts">
defineProps<{ produto: CartaoPublico, mostrarLoja?: boolean }>()
</script>

<template>
  <div class="relative">
    <NuxtLink :to="`/lojas/${produto.loja}/${produto.slug}`" class="group block">
      <div class="relative overflow-hidden rounded-box bg-base-200">
        <img
          v-if="produto.foto" :src="urlImagem(produto.foto, 400)" :srcset="`${urlImagem(produto.foto, 400)} 1x, ${urlImagem(produto.foto, 900)} 2x`"
          alt="" loading="lazy" class="aspect-3/4 w-full object-cover transition-transform duration-300 motion-safe:group-hover:scale-103"
        >
        <div v-else class="aspect-3/4 w-full" />
        <span v-if="!produto.disponivel" class="absolute inset-x-0 bottom-0 bg-base-100/90 py-1.5 text-center text-sm font-medium">Indisponível</span>
        <span v-else-if="produto.lancamento" class="badge badge-neutral absolute bottom-2 left-2">Lançamento</span>
      </div>
      <p v-if="produto.marca || mostrarLoja" class="mt-3 truncate text-xs text-base-content/70">{{ [mostrarLoja && produto.nomeLoja, produto.marca].filter(Boolean).join(' · ') }}</p>
      <p class="line-clamp-2 text-sm break-words underline-offset-4 group-hover:underline sm:text-base" :class="!(produto.marca || mostrarLoja) && 'mt-3'">{{ produto.nome }}</p>
      <Preco :produto="produto" class="mt-1" />
    </NuxtLink>
    <BotaoFavorito tipo="produtos" :chave="`${produto.loja}/${produto.slug}`" :nome="produto.nome" class="absolute top-1.5 right-1.5" />
  </div>
</template>
