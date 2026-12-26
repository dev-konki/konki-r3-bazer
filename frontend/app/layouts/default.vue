<script setup lang="ts">
const marca = useMarca()
const prototipo = __PROTOTIPO__
const conta = useConta()
const { eu } = useCliente()
const salvos = computed(() => eu.value.produtos.length + eu.value.lojas.length)
const estilo = 'flex min-h-11 items-center px-2 whitespace-nowrap hover:underline'
</script>

<template>
  <div class="flex min-h-dvh flex-col">
    <header class="border-b border-linha bg-white">
      <div class="conteudo flex min-h-16 flex-wrap items-center justify-between gap-x-4 py-1">
        <NuxtLink to="/" class="flex min-h-11 items-center font-titulo text-2xl font-bold tracking-tight">
          <img v-if="marca.logo" :src="marca.logo" :alt="marca.nome" class="h-9">
          <template v-else>{{ marca.nome }}</template>
        </NuxtLink>
        <nav aria-label="Principal" class="-mx-2 flex flex-wrap items-center sm:gap-3">
          <NuxtLink to="/buscar" :class="estilo">Produtos</NuxtLink>
          <NuxtLink to="/lojas" :class="estilo">Lojas</NuxtLink>
          <NuxtLink v-if="prototipo" to="/favoritos" :class="estilo">Favoritos{{ salvos ? ` (${salvos})` : '' }}</NuxtLink>
          <NuxtLink v-if="conta" to="/conta" :class="estilo">Minha conta</NuxtLink>
          <NuxtLink v-else to="/entrar" :class="estilo">Entrar</NuxtLink>
        </nav>
      </div>
    </header>
    <main class="flex-1"><slot /></main>
    <footer class="mt-16 border-t border-linha bg-white">
      <div class="conteudo flex flex-wrap items-center justify-between gap-x-8 gap-y-2 py-8 text-sm text-nevoa">
        <p>A {{ marca.nome }} mostra os produtos. A compra é combinada direto com a loja.</p>
        <nav aria-label="Rodapé" class="-mx-2 flex flex-wrap">
          <NuxtLink to="/painel" :class="estilo">Sou lojista</NuxtLink>
          <NuxtLink v-if="prototipo" to="/termos" :class="estilo">Termos de uso</NuxtLink>
          <NuxtLink v-if="prototipo" to="/privacidade" :class="estilo">Privacidade</NuxtLink>
        </nav>
      </div>
    </footer>
  </div>
</template>
