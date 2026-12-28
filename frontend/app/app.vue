<script setup lang="ts">
useHead({ titleTemplate: titulo => titulo ? `${titulo} · Konki` : 'Konki · Lojas de roupa perto de você' })
const { aviso } = useAviso()
</script>

<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
  <div role="status" class="pointer-events-none fixed inset-x-4 bottom-6 z-50 flex justify-center">
    <p v-if="aviso" class="rounded-md bg-tinta px-4 py-3 text-white shadow-lg">{{ aviso }}</p>
  </div>
</template>
