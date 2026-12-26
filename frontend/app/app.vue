<script setup lang="ts">
const { dados } = useDados()
const marca = computed(() => dados.value.configuracoes)
useHead({
  titleTemplate: titulo => titulo ? `${titulo} · ${marca.value.nome}` : `${marca.value.nome} · Lojas de roupa perto de você`,
  htmlAttrs: { style: () => `--color-anil: ${marca.value.corPrincipal}; --color-anil-escuro: color-mix(in oklab, ${marca.value.corPrincipal} 78%, black)` },
})
const { aviso } = useAviso()
const rota = useRoute()
const visoes = [
  { nome: 'Consumidor', para: '/', ativa: () => !/^\/(painel|admin|entrar)/.test(rota.path) },
  { nome: 'Dono da loja', para: '/painel', ativa: () => rota.path.startsWith('/painel') },
  { nome: 'Administrador', para: '/admin', ativa: () => rota.path.startsWith('/admin') },
]
</script>

<template>
  <!-- Faixa só do protótipo: sai quando o login existir. -->
  <nav aria-label="Visões do protótipo" class="bg-tinta text-sm text-white">
    <div class="conteudo flex items-center gap-1 overflow-x-auto">
      <span class="mr-2 hidden shrink-0 sm:inline">Protótipo, ver como:</span>
      <NuxtLink
        v-for="v in visoes" :key="v.para" :to="v.para"
        class="flex min-h-11 shrink-0 items-center border-b-2 px-3 whitespace-nowrap"
        :class="v.ativa() ? 'border-etiqueta font-semibold' : 'border-transparent'"
      >{{ v.nome }}</NuxtLink>
    </div>
  </nav>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
  <div role="status" class="pointer-events-none fixed inset-x-4 bottom-6 z-50 flex justify-center">
    <p v-if="aviso" class="rounded-md bg-tinta px-4 py-3 text-white shadow-lg">{{ aviso }}</p>
  </div>
</template>
