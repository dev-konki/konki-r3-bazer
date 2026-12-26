<script setup lang="ts">
const { dados } = useDados()
const marca = computed(() => dados.value.configuracoes)
useHead({
  titleTemplate: titulo => titulo ? `${titulo} · ${marca.value.nome}` : `${marca.value.nome} · Lojas de roupa perto de você`,
  htmlAttrs: { style: () => `--color-anil: ${marca.value.corPrincipal}; --color-anil-escuro: color-mix(in oklab, ${marca.value.corPrincipal} 78%, black)` },
})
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
