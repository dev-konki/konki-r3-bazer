<script setup lang="ts">
useHead({ title: 'Favoritos' })
const { eu } = useConsumidor()
const { lojasVisiveis, produtosVisiveis } = useDados()
const produtos = computed(() => eu.value.produtos.flatMap(id => produtosVisiveis.value.find(p => p.id === id) ?? []))
const lojas = computed(() => eu.value.lojas.flatMap(id => lojasVisiveis.value.find(l => l.id === id) ?? []))
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl">Favoritos</h1>
    <div v-if="!produtos.length && !lojas.length" class="cartao mt-6 p-8">
      <h2 class="text-xl">Nada salvo ainda</h2>
      <p class="mt-1 text-nevoa">Toque no coração de um produto ou de uma loja para guardar aqui.</p>
      <NuxtLink to="/buscar" class="botao mt-5">Ver produtos</NuxtLink>
    </div>
    <GradeProdutos v-if="produtos.length" titulo="Produtos" :produtos="produtos" class="mt-6" />
    <section v-if="lojas.length" class="mt-12">
      <h2 class="text-2xl">Lojas</h2>
      <div class="mt-4 grid gap-4 md:grid-cols-2"><LojaCartao v-for="l in lojas" :key="l.id" :loja="l" /></div>
    </section>
  </div>
</template>
