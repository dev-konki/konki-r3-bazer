<script setup lang="ts">
const { params } = useRoute('campanhas-campanha')
</script>

<template>
  <PaginaCampanha :campanha="String(params.campanha)" />
</template>
