<script setup lang="ts">
import type { NuxtError } from '#app'

const props = defineProps<{ error: NuxtError }>()
const naoAchou = computed(() => props.error.statusCode === 404)
</script>

<template>
  <main class="conteudo py-20">
    <h1 class="text-4xl font-bold">{{ naoAchou ? 'Esta página não está na vitrine' : 'Algo deu errado' }}</h1>
    <p class="mt-3 text-lg text-nevoa">{{ naoAchou ? 'O endereço mudou ou a loja saiu do ar.' : 'Tente de novo em alguns instantes.' }}</p>
    <button class="botao mt-6" @click="clearError({ redirect: '/' })">Ir para o início</button>
  </main>
</template>
