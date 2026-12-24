<script setup lang="ts">
const props = defineProps<{ produto: Produto, esconderLoja?: boolean }>()
const { loja } = useDados()
const dona = computed(() => loja(props.produto.lojaId))
</script>

<template>
  <NuxtLink v-if="dona" :to="`/lojas/${dona.slug}/${produto.slug}`" class="group block">
    <div class="relative">
      <ProdutoFoto :produto="produto" class="rounded-lg" />
      <EtiquetaPreco :centavos="produto.precoCentavos" class="absolute bottom-3 left-3" />
    </div>
    <p class="mt-3 font-medium underline-offset-4 group-hover:underline">{{ produto.nome }}</p>
    <p v-if="!esconderLoja" class="text-sm text-nevoa">{{ dona.nome }}, {{ dona.cidade }}</p>
  </NuxtLink>
</template>
