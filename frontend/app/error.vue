<script setup lang="ts">
import type { NuxtError } from '#app'

const props = defineProps<{ error: NuxtError }>()
const naoAchou = computed(() => props.error.statusCode === 404)
const semAcesso = computed(() => props.error.statusCode === 403)
</script>

<template>
  <main class="conteudo py-20">
    <h1 class="text-4xl font-bold">{{ naoAchou ? 'Esta página não está na vitrine' : semAcesso ? 'Você não tem acesso' : 'Algo deu errado' }}</h1>
    <p class="mt-3 text-lg text-base-content/70">{{ naoAchou ? 'O endereço mudou, a campanha acabou ou a loja tirou a página do ar.' : semAcesso ? error.message : 'Tente de novo em alguns instantes.' }}</p>
    <div class="mt-6 flex flex-wrap gap-3">
      <button class="btn btn-primary" @click="clearError({ redirect: '/' })">Ir para o início</button>
      <form v-if="semAcesso" method="post" action="/auth/sair"><button class="btn">Entrar com outra conta</button></form>
    </div>
  </main>
</template>
