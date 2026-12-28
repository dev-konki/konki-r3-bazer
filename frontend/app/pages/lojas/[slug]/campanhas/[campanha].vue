<script setup lang="ts">
const { params } = useRoute('lojas-slug-campanhas-campanha')
</script>

<template>
  <PaginaDoGrupo tipo="campanhas" :loja="String(params.slug)" :slug="String(params.campanha)" />
</template>
