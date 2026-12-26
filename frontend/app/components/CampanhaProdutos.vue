<script setup lang="ts">
defineProps<{ produtos: Produto[] }>()
</script>

<template>
  <div class="mt-4">
    <p class="font-medium">Seus produtos nesta campanha</p>
    <ul class="mt-2 flex flex-wrap gap-2">
      <li v-for="p in produtos" :key="p.id" class="rounded-md bg-parede px-3 py-1">{{ p.nome }}<span v-if="!p.publicado" class="text-sm text-nevoa"> (fora da vitrine)</span></li>
    </ul>
  </div>
</template>
