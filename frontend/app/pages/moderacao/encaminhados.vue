<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Encaminhados' })
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Encaminhados</h1>
    <p class="mt-2 text-base-content/70">O que a moderação deixou para a administração decidir, como tirar uma loja do ar.</p>
    <ListaCasos lista="encaminhados" vazio="Nada encaminhado." assumir />
  </div>
</template>
