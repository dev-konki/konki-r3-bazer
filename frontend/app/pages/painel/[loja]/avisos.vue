<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Avisos' })
const { acesso } = useAcesso()
const loja = acesso.value!
const { data: avisos, error, refresh } = await useAvisosDaLoja()
const acoes: Record<AvisoDaLoja['tipo'], string> = { licenca: 'Ver plano', fatura: 'Ver como pagar', limite: 'Ver plano', produtos: 'Ver produtos', revisao: 'Escolher os que ficam', cupom: 'Ver cupons', campanha: 'Ver campanhas', moderacao: 'Ver e responder' }
</script>

<template>
  <div>
    <h1 class="text-3xl">Avisos</h1>
    <p v-if="error" role="alert" class="cartao mt-6 p-8">Não deu para carregar os avisos. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <ul v-else-if="avisos.length" class="mt-6 space-y-3">
      <li v-for="(a, i) in avisos" :key="i" class="rounded-lg bg-etiqueta p-5">
        <h2 class="text-lg">{{ a.titulo }}</h2>
        <p class="mt-1 break-words">{{ a.texto }}</p>
        <NuxtLink :to="`/painel/${loja.slug}/${a.caminho}`" class="mt-1 flex min-h-11 w-fit items-center underline underline-offset-4">{{ acoes[a.tipo] }}</NuxtLink>
      </li>
    </ul>
    <p v-else class="cartao mt-6 p-8 text-nevoa">Nada pede a sua atenção agora.</p>
    <p class="mt-6 text-sm text-nevoa">Um aviso sai daqui quando é resolvido. Os de prazo, de cupons, de campanhas e da moderação também vão por e-mail, no máximo um por dia.</p>
  </div>
</template>
