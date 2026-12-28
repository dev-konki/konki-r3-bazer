<script setup lang="ts">
const { params } = useRoute('lojas-slug-campanhas-campanha')
</script>

<template>
  <PaginaCampanha :loja="String(params.slug)" :campanha="String(params.campanha)" />
</template>
