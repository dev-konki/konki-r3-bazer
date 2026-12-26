<script setup lang="ts">
const props = defineProps<{ loja: Loja, distancia?: boolean }>()
const { dados, produtosVisiveis, nota } = useDados()
const media = computed(() => dados.value.configuracoes.avaliacoes ? nota(props.loja.id) : null)
</script>

<template>
  <div class="relative">
    <NuxtLink :to="`/lojas/${loja.slug}`" class="cartao flex h-full gap-4 p-5 pr-16 transition-colors hover:border-tinta">
      <LojaMarca :loja="loja" />
      <div>
        <h3 class="text-lg">{{ loja.nome }}</h3>
        <p class="text-sm text-nevoa">
          {{ loja.regiao ? `${loja.regiao}, ` : '' }}{{ loja.cidade }}, {{ loja.uf }}
          <template v-if="distancia">· a {{ formatarNumero(loja.distanciaKm) }} km</template>
        </p>
        <p class="text-sm text-nevoa">
          {{ contar(produtosVisiveis.filter(p => p.lojaId === loja.id).length, 'produto', 'produtos') }}
          <template v-if="media">· nota {{ media.toFixed(1).replace('.', ',') }}</template>
        </p>
        <p class="mt-2 text-sm">{{ loja.descricao }}</p>
      </div>
    </NuxtLink>
    <BotaoFavorito tipo="lojas" :id="loja.id" :nome="loja.nome" class="absolute top-4 right-4" />
  </div>
</template>
