<script setup lang="ts">
defineProps<{ produtos: ProdutoDoDesconto[] }>()
</script>

<template>
  <ul aria-label="Produtos na campanha" class="flex max-h-48 flex-wrap gap-2 overflow-y-auto">
    <li v-for="p in produtos" :key="p.id" class="max-w-full rounded-box bg-base-200 px-3 py-1 break-words">{{ p.nome }}<span v-if="!p.publicado" class="text-sm text-base-content/70"> (fora da vitrine)</span></li>
  </ul>
</template>
