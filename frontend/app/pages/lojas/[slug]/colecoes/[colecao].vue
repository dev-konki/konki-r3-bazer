<script setup lang="ts">
const { params } = useRoute('lojas-slug-colecoes-colecao')
</script>

<template>
  <PaginaDoGrupo tipo="colecoes" :loja="String(params.slug)" :slug="String(params.colecao)" />
</template>
