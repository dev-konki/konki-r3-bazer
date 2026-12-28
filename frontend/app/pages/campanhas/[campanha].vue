<script setup lang="ts">
const { params } = useRoute('campanhas-campanha')
</script>

<template>
  <PaginaDoGrupo tipo="campanhas" :slug="String(params.campanha)" />
</template>
