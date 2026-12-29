<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Meus casos' })
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Meus casos</h1>
    <p class="mt-2 text-base-content/70">O que está com você, inclusive o que espera a resposta de uma loja.</p>
    <ListaCasos lista="meus" vazio="Nenhum caso com você. Assuma um na fila." />
  </div>
</template>
