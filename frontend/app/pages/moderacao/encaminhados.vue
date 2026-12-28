<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Encaminhados' })
</script>

<template>
  <div>
    <h1 class="text-3xl">Encaminhados</h1>
    <p class="mt-2 text-nevoa">O que a moderação deixou para a administração decidir, como tirar uma loja do ar.</p>
    <ListaCasos lista="encaminhados" vazio="Nada encaminhado." assumir />
  </div>
</template>
