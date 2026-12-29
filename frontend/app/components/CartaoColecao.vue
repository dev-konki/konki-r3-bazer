<script setup lang="ts">
defineProps<{ colecao: ColecaoPublica, mostrarLoja?: boolean }>()
</script>

<template>
  <NuxtLink :to="`/lojas/${colecao.loja}/colecoes/${colecao.slug}`" class="cartao flex items-center justify-between gap-4 p-5 hover:border-base-content">
    <span class="min-w-0">
      <span class="block font-titulo text-xl font-semibold break-words">{{ colecao.nome }}</span>
      <span v-if="colecao.descricao" class="mt-1 block break-words">{{ colecao.descricao }}</span>
      <span class="mt-2 block text-sm break-words text-base-content/70">{{ [mostrarLoja && colecao.nomeLoja, contar(colecao.produtos, 'produto', 'produtos')].filter(Boolean).join(' · ') }}</span>
    </span>
    <span class="flex shrink-0 gap-2">
      <img v-for="(f, i) in colecao.fotos" :key="f" :src="urlImagem(f, 400)" alt="" loading="lazy" class="aspect-4/5 w-16 rounded bg-base-300 object-cover" :class="i > 0 && 'hidden sm:block'">
    </span>
  </NuxtLink>
</template>
