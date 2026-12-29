<script setup lang="ts">
useHead({ titleTemplate: titulo => titulo ? `${titulo} · Konki` : 'Konki · Lojas de roupa perto de você' })
const { aviso } = useAviso()
</script>

<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
  <!-- No celular, acima da barra de baixo. -->
  <div role="status" class="toast toast-center pointer-events-none bottom-20 z-50 w-full max-w-md items-center md:bottom-4">
    <p v-if="aviso" class="rounded-box bg-neutral px-4 py-3 whitespace-normal text-neutral-content shadow-lg">{{ aviso }}</p>
  </div>
</template>
