<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Fila' })
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Fila</h1>
    <p class="mt-2 text-base-content/70">Casos sem responsável, na ordem em que devem ser tratados. Ao assumir um, ele sai da fila dos outros.</p>
    <ListaCasos lista="fila" vazio="Nada na fila. Tudo tem alguém cuidando." assumir />
  </div>
</template>
