<script setup lang="ts">
const { data, error } = await useFetch('/api/health')
</script>

<template>
  <main>
    <h1>Konki Lojas Locais</h1>
    <p v-if="error">API indisponível</p>
    <p v-else>API: {{ data?.status }} · Banco: {{ data?.database }}</p>
  </main>
</template>
