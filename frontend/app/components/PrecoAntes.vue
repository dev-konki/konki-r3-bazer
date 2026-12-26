<script setup lang="ts">
const props = defineProps<{ produto: Produto, comPrazo?: boolean }>()
const { precoPublico, precoAntes, promocaoDe } = useDados()
const antes = computed(() => precoAntes(props.produto))
const queda = computed(() => antes.value ? Math.round((1 - precoPublico(props.produto)! / antes.value) * 100) : 0)
</script>

<template>
  <p v-if="antes">
    <span class="sr-only">Preço antes da promoção: </span><s class="text-nevoa">{{ formatarPreco(antes) }}</s>{{ ' ' }}
    <span v-if="queda" class="font-semibold">{{ queda }}% a menos</span><template v-if="comPrazo">, até {{ formatarData(promocaoDe(produto)!.fim) }}</template>
  </p>
</template>
