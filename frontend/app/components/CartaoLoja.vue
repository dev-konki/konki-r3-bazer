<script setup lang="ts">
defineProps<{ loja: LojaNaLista }>()
</script>

<template>
  <NuxtLink :to="`/lojas/${loja.slug}`" class="cartao flex h-full gap-4 p-5 transition-colors hover:border-tinta">
    <LojaMarca :loja="{ nome: loja.nome, cor: loja.cor, logo: loja.logo ? urlImagem(loja.logo, 400) : undefined }" />
    <div class="min-w-0">
      <h2 class="text-lg break-words">{{ loja.nome }}</h2>
      <p class="text-sm text-nevoa">{{ [loja.segmento, loja.bairro, contar(loja.produtos, 'produto', 'produtos')].filter(Boolean).join(' · ') }}</p>
      <p v-if="loja.descricao" class="mt-2 line-clamp-3 text-sm break-words">{{ loja.descricao }}</p>
    </div>
  </NuxtLink>
</template>
