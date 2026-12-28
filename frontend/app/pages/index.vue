<script setup lang="ts">
const { data, error, refresh } = await useFetch<PaginaInicial>('/api/vitrine/inicio')
const categorias = computed(() => [...new Map((data.value?.secoes ?? []).map(s => [s.categoria, s.nomeCategoria]))]
  .map(([slug, nome]) => ({ slug, nome, subs: data.value!.secoes.filter(s => s.categoria === slug) })))
const descricao = 'Encontre roupas das lojas da sua cidade e combine a compra direto com elas.'
useSeoMeta({ description: descricao, ogDescription: descricao, ogType: 'website' })
</script>

<template>
  <div>
    <section class="border-b border-linha bg-white">
      <div class="conteudo py-10 sm:py-16">
        <h1 class="max-w-2xl text-4xl leading-tight font-bold sm:text-6xl sm:leading-[1.05]">As lojas de roupa da sua cidade em uma só vitrine</h1>
        <p class="mt-4 max-w-xl text-lg text-nevoa">Encontre a peça aqui e combine a compra direto com a loja.</p>
        <CampoBusca class="mt-6 max-w-xl" />
      </div>
    </section>

    <p v-if="error" role="alert" class="conteudo mt-12">Não deu para carregar a vitrine. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <p v-else-if="!data?.recentes.length" class="conteudo mt-12 text-lg text-nevoa">As lojas ainda não publicaram produtos. <NuxtLink to="/lojas" class="text-anil underline underline-offset-4">Ver as lojas</NuxtLink></p>
    <template v-else>
      <div v-if="data.noTopo.length" class="conteudo mt-8 space-y-4">
        <FaixaCampanha v-for="c in data.noTopo" :key="c.slug" :campanha="c" :para="`/campanhas/${c.slug}`" />
      </div>

      <section class="conteudo mt-12">
        <h2 class="text-2xl">Categorias</h2>
        <div class="mt-4 grid gap-x-8 gap-y-6 sm:grid-cols-2 lg:grid-cols-4">
          <div v-for="c in categorias" :key="c.slug" class="border-t-2 border-tinta pt-3">
            <h3><NuxtLink :to="{ path: '/buscar', query: { categoria: c.slug } }" class="flex min-h-11 items-center text-xl hover:underline">{{ c.nome }}</NuxtLink></h3>
            <ul class="flex flex-wrap gap-x-4">
              <li v-for="s in c.subs" :key="s.sub">
                <NuxtLink :to="{ path: '/buscar', query: { categoria: c.slug, sub: s.sub } }" class="flex min-h-11 items-center text-nevoa hover:text-tinta hover:underline">{{ s.nome }}</NuxtLink>
              </li>
            </ul>
          </div>
        </div>
      </section>

      <section class="conteudo mt-14">
        <div class="flex items-baseline justify-between gap-4">
          <h2 class="text-2xl">Novidades na vitrine</h2>
          <NuxtLink to="/buscar" class="flex min-h-11 items-center text-anil underline underline-offset-4">Ver todos</NuxtLink>
        </div>
        <div class="mt-4 grid grid-cols-2 gap-x-4 gap-y-8 lg:grid-cols-4">
          <CartaoVitrine v-for="p in data.recentes" :key="`${p.loja}/${p.slug}`" :produto="p" mostrar-loja />
        </div>
      </section>

      <div v-if="data.noMeio.length" class="conteudo mt-14 space-y-4">
        <FaixaCampanha v-for="c in data.noMeio" :key="c.slug" :campanha="c" :para="`/campanhas/${c.slug}`" />
      </div>

      <section v-if="data.colecoes.length" class="conteudo mt-14">
        <h2 class="text-2xl">Coleções das lojas</h2>
        <div class="mt-4 grid gap-4 md:grid-cols-2">
          <CartaoColecao v-for="c in data.colecoes" :key="`${c.loja}/${c.slug}`" :colecao="c" mostrar-loja />
        </div>
      </section>

      <section class="conteudo mt-14">
        <div class="flex items-baseline justify-between gap-4">
          <h2 class="text-2xl">Lojas</h2>
          <NuxtLink to="/lojas" class="flex min-h-11 items-center text-anil underline underline-offset-4">Ver todas</NuxtLink>
        </div>
        <div class="mt-4 grid gap-4 md:grid-cols-2">
          <CartaoLoja v-for="l in data.lojas" :key="l.slug" :loja="l" titulo="h3" />
        </div>
      </section>
    </template>
  </div>
</template>
