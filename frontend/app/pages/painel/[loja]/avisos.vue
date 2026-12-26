<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Avisos' })
const loja = useLojaDoPainel()
const { avisosDaLoja, notificacoesDe, naoLidas } = useAcesso()
function lerTudo() {
  notificacoesDe(loja.id).forEach((n) => { n.lida = true })
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Avisos</h1>
      <button v-if="naoLidas(loja.id)" class="botao-leve" @click="lerTudo">Marcar tudo como lido</button>
    </div>
    <ul class="mt-6 space-y-3">
      <li v-for="a in avisosDaLoja(loja)" :key="a.titulo" class="rounded-lg bg-etiqueta p-5">
        <h2 class="text-lg">{{ a.titulo }}</h2><p>{{ a.texto }}</p>
        <NuxtLink :to="`/painel/${loja.id}/plano`" class="flex min-h-11 w-fit items-center underline underline-offset-4">Ver plano</NuxtLink>
      </li>
      <li v-for="n in notificacoesDe(loja.id)" :key="n.id" class="cartao p-5">
        <h2 class="text-lg" :class="n.lida && 'font-normal'">{{ n.titulo }}</h2>
        <p>{{ n.texto }}</p>
        <p class="mt-1 text-sm text-nevoa">{{ n.quando }}<template v-if="!n.lida"> · não lido</template></p>
      </li>
    </ul>
    <p v-if="!avisosDaLoja(loja).length && !notificacoesDe(loja.id).length" class="cartao p-8 text-nevoa">Nenhum aviso.</p>
  </div>
</template>
