<script setup lang="ts">
defineProps<{ produto: CartaoPublico, mostrarLoja?: boolean }>()
</script>

<template>
  <div class="relative">
    <NuxtLink :to="`/lojas/${produto.loja}/${produto.slug}`" class="group block">
      <div class="relative">
        <img
          v-if="produto.foto" :src="urlImagem(produto.foto, 400)" :srcset="`${urlImagem(produto.foto, 400)} 1x, ${urlImagem(produto.foto, 900)} 2x`"
          alt="" loading="lazy" class="aspect-4/5 w-full rounded-lg bg-linha object-cover"
        >
        <div v-else class="aspect-4/5 w-full rounded-lg bg-linha" />
        <span v-if="produto.lancamento" class="absolute top-3 left-3 rounded bg-tinta px-2 py-1 text-sm font-medium text-white">Lançamento</span>
        <EtiquetaPreco :centavos="produto.precoCentavos" class="absolute bottom-3 left-3" />
      </div>
      <p class="mt-3 font-medium break-words underline-offset-4 group-hover:underline">{{ produto.nome }}</p>
      <p v-if="produto.marca || mostrarLoja" class="text-sm break-words text-nevoa">{{ [produto.marca, mostrarLoja && produto.nomeLoja].filter(Boolean).join(' · ') }}</p>
      <PrecoPromocao :produto="produto" class="text-sm" />
      <p v-if="!produto.disponivel" class="text-sm font-medium text-alerta">Indisponível</p>
    </NuxtLink>
    <BotaoFavorito tipo="produtos" :chave="`${produto.loja}/${produto.slug}`" :nome="produto.nome" class="absolute top-2 right-2" />
  </div>
</template>
