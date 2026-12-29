<script setup lang="ts">
defineProps<{ avisos: AvisoDaLoja[], loja: string }>()
const acoes: Record<AvisoDaLoja['tipo'], string> = { licenca: 'Ver plano', fatura: 'Ver como pagar', limite: 'Ver plano', produtos: 'Ver produtos', revisao: 'Escolher os que ficam', cupom: 'Ver cupons', campanha: 'Ver campanhas', moderacao: 'Ver e responder' }
</script>

<template>
  <ul class="space-y-3">
    <li v-for="(a, i) in avisos" :key="i" class="cartao border-l-4 border-l-warning p-4 sm:flex sm:items-center sm:gap-6 sm:p-5">
      <div class="min-w-0 flex-1">
        <h3 class="text-base">{{ a.titulo }}</h3>
        <p class="mt-1 text-sm break-words">{{ a.texto }}</p>
      </div>
      <NuxtLink :to="`/painel/${loja}/${a.caminho}`" class="btn max-sm:mt-3 max-sm:w-full">{{ acoes[a.tipo] }}</NuxtLink>
    </li>
  </ul>
</template>
