<script setup lang="ts">
const props = defineProps<{ produto: Produto, esconderLoja?: boolean }>()
const { loja, precoPublico, ehNovidade } = useDados()
const dona = computed(() => loja(props.produto.lojaId))
</script>

<template>
  <div v-if="dona" class="relative">
    <NuxtLink :to="`/lojas/${dona.slug}/${produto.slug}`" class="group block">
      <div class="relative">
        <ProdutoFoto :produto="produto" class="w-full rounded-lg" />
        <EtiquetaPreco :centavos="precoPublico(produto)" class="absolute bottom-3 left-3" />
      </div>
      <p class="mt-3 font-medium underline-offset-4 group-hover:underline">{{ produto.nome }}</p>
      <PrecoAntes :produto="produto" class="text-sm" />
      <p class="text-sm text-nevoa">{{ produto.marca }}<template v-if="!esconderLoja"> · {{ dona.nome }}, {{ dona.cidade }}</template></p>
      <p v-if="produto.disponibilidade === 'indisponivel'" class="text-sm font-medium text-alerta">Indisponível</p>
      <p v-else-if="produto.lancamento || ehNovidade(produto)" class="text-sm font-medium">{{ produto.lancamento ? 'Lançamento' : 'Novidade' }}</p>
    </NuxtLink>
    <BotaoFavorito tipo="produtos" :id="produto.id" :nome="produto.nome" class="absolute top-2 right-2" />
  </div>
</template>
