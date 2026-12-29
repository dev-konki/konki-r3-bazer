<script setup lang="ts">
withDefaults(defineProps<{ loja: LojaNaLista, titulo?: 'h2' | 'h3' }>(), { titulo: 'h2' })
</script>

<template>
  <div class="relative">
    <NuxtLink :to="`/lojas/${loja.slug}`" class="cartao flex h-full gap-4 p-4 pr-18 sm:p-5 sm:pr-18 transition-colors hover:border-base-content">
      <LojaMarca :loja="{ nome: loja.nome, cor: loja.cor, logo: loja.logo ? urlImagem(loja.logo, 400) : undefined }" />
      <div class="min-w-0">
        <component :is="titulo" class="text-lg break-words">{{ loja.nome }}</component>
        <p class="text-sm text-base-content/70">{{ [loja.segmento, loja.bairro, contar(loja.produtos, 'produto', 'produtos')].filter(Boolean).join(' · ') }}</p>
        <p v-if="loja.descricao" class="mt-2 line-clamp-3 text-sm break-words">{{ loja.descricao }}</p>
      </div>
    </NuxtLink>
    <BotaoFavorito tipo="lojas" :chave="loja.slug" :nome="loja.nome" class="absolute top-4 right-4" />
  </div>
</template>
