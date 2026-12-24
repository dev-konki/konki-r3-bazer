<script setup lang="ts">
defineProps<{ loja: Loja }>()
const { produtosVisiveis } = useDados()
</script>

<template>
  <NuxtLink :to="`/lojas/${loja.slug}`" class="cartao flex gap-4 p-5 transition-colors hover:border-tinta">
    <LojaMarca :loja="loja" />
    <div>
      <h3 class="text-lg">{{ loja.nome }}</h3>
      <p class="text-sm text-nevoa">
        {{ loja.cidade }}, {{ loja.uf }} · {{ contar(produtosVisiveis.filter(p => p.lojaId === loja.id).length, 'produto', 'produtos') }}
      </p>
      <p class="mt-2 text-sm">{{ loja.descricao }}</p>
    </div>
  </NuxtLink>
</template>
