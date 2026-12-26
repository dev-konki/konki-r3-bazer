<script setup lang="ts">
useHead({ title: 'Minha conta' })
const { dados, categoriasAtivas, lojasVisiveis, produtosVisiveis } = useDados()
if (!dados.value.configuracoes.contaCliente) throw createError({ statusCode: 404, message: 'Página não encontrada', fatal: true })
const { eu } = useCliente()
if (!eu.value.conta) await navigateTo(enderecoLogin('cliente', '/conta'), { external: true })
const cidades = computed(() => [...new Set(lojasVisiveis.value.map(l => l.cidade))])
const vistos = computed(() => eu.value.vistos.flatMap(id => produtosVisiveis.value.find(p => p.id === id) ?? []))
</script>

<template>
  <div class="conteudo pt-8">
    <template v-if="eu.conta">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div><h1 class="text-3xl">Olá, {{ eu.conta.nome.split(' ')[0] }}</h1><p class="text-nevoa">{{ eu.conta.email }}</p></div>
        <form method="post" action="/auth/sair"><button class="botao-leve">Sair</button></form>
      </div>
      <div class="mt-6 grid gap-6 md:grid-cols-2">
        <section class="cartao p-5">
          <h2 class="text-xl">Preferências</h2>
          <label class="mt-3 block font-medium">Minha cidade
            <select v-model="eu.cidade" class="campo mt-1"><option value="">Todas</option><option v-for="c in cidades" :key="c">{{ c }}</option></select>
          </label>
          <fieldset class="mt-4">
            <legend class="font-medium">Categorias de interesse</legend>
            <div class="grid grid-cols-2">
              <label v-for="c in categoriasAtivas" :key="c.id" class="flex min-h-11 items-center gap-3"><input v-model="eu.categorias" type="checkbox" :value="c.id" class="size-4 accent-anil"> {{ c.nome }}</label>
            </div>
          </fieldset>
        </section>
        <section class="cartao p-5">
          <h2 class="text-xl">Buscas salvas</h2>
          <ul v-if="eu.buscas.length" class="mt-2 divide-y divide-linha">
            <li v-for="(b, i) in eu.buscas" :key="i" class="flex min-h-12 items-center justify-between gap-4">
              <NuxtLink :to="{ path: '/buscar', query: b.query }" class="text-anil underline underline-offset-4">{{ b.nome }}</NuxtLink>
              <button class="min-h-11 text-sm underline underline-offset-4" :aria-label="`Apagar a busca ${b.nome}`" @click="eu.buscas.splice(i, 1)">Apagar</button>
            </li>
          </ul>
          <p v-else class="mt-2 text-nevoa">Use "Salvar busca" na página de produtos.</p>
          <NuxtLink to="/favoritos" class="botao-leve mt-5">Ver favoritos</NuxtLink>
        </section>
      </div>
      <section class="mt-10">
        <GradeProdutos v-if="vistos.length" titulo="Vistos por você" :produtos="vistos" />
        <button v-if="vistos.length" class="botao-leve mt-6" @click="eu.vistos = []">Limpar histórico</button>
      </section>
    </template>
  </div>
</template>
