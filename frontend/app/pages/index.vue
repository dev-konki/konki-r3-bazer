<script setup lang="ts">
const { data, error, refresh } = await useFetch<PaginaInicial>('/api/vitrine/inicio')
/** Sem campanha no topo, peças das subcategorias ilustram a abertura. */
const fotos = computed(() => data.value?.secoes.map(s => s.foto).filter(Boolean).slice(0, 3) ?? [])
const descricao = 'Encontre roupas das lojas da sua cidade e combine a compra direto com elas.'
useSeoMeta({ description: descricao, ogDescription: descricao, ogType: 'website' })
</script>

<template>
  <div>
    <div v-if="data?.noTopo.length" class="conteudo pt-4 md:pt-6">
      <div class="trilho" :tabindex="data.noTopo.length > 1 ? 0 : undefined" role="group" aria-label="Campanhas em destaque">
        <FaixaCampanha v-for="c in data.noTopo" :key="c.slug" :campanha="c" :para="`/campanhas/${c.slug}`" grande class="shrink-0 snap-center" :class="data.noTopo.length > 1 ? 'w-[92%] md:w-full' : 'w-full'" />
      </div>
      <h1 class="mt-8 text-center text-xl sm:text-2xl">As lojas de roupa da sua cidade em uma só vitrine</h1>
    </div>
    <section v-else class="bg-base-200">
      <div class="conteudo grid items-center gap-6 py-8 md:grid-cols-2 md:py-12">
        <div>
          <h1 class="font-titulo text-3xl leading-tight font-bold sm:text-5xl">As lojas de roupa da sua cidade em uma só vitrine</h1>
          <p class="mt-3 max-w-xl text-lg">Encontre a peça aqui e combine a compra direto com a loja.</p>
          <NuxtLink to="/buscar" class="btn btn-primary mt-5">Ver produtos</NuxtLink>
        </div>
        <div v-if="fotos.length" class="grid h-56 auto-cols-fr grid-flow-col gap-2 md:h-96">
          <img v-for="f in fotos" :key="f" :src="urlImagem(f, 900)" alt="" class="size-full rounded-box object-cover">
        </div>
      </div>
    </section>

    <Alerta v-if="error" tipo="erro" role="alert" class="conteudo mt-12">Não deu para carregar a vitrine. <button class="link link-primary min-h-11" @click="refresh()">Tentar de novo</button></Alerta>
    <p v-else-if="!data?.secoes.length" class="conteudo mt-12 text-lg text-base-content/70">As lojas ainda não publicaram produtos. <NuxtLink to="/lojas" class="link link-primary">Ver as lojas</NuxtLink></p>
    <template v-else>
      <section class="conteudo mt-8">
        <h2 class="sr-only">Compre por categoria</h2>
        <ul class="trilho lg:justify-center-safe lg:gap-6">
          <li v-for="s in data.secoes" :key="`${s.categoria}/${s.sub}`" class="w-20 shrink-0 snap-start sm:w-28">
            <NuxtLink :to="{ path: '/buscar', query: { categoria: s.categoria, sub: s.sub } }" class="group block text-center">
              <img v-if="s.foto" :src="urlImagem(s.foto, 400)" alt="" class="aspect-square w-full rounded-full border border-base-300 object-cover group-hover:border-base-content">
              <span v-else class="grid aspect-square w-full place-items-center rounded-full border border-base-300 bg-base-200 group-hover:border-base-content"><Icone nome="roupa" class="size-8" /></span>
              <span class="mt-2 block text-sm font-medium break-words group-hover:underline">{{ s.nome }}</span>
              <span class="block text-xs text-base-content/70">{{ s.nomeCategoria }}</span>
            </NuxtLink>
          </li>
        </ul>
      </section>

      <div v-if="data.noMeio.length" class="conteudo mt-14 space-y-4">
        <FaixaCampanha v-for="c in data.noMeio" :key="c.slug" :campanha="c" :para="`/campanhas/${c.slug}`" />
      </div>

      <section class="conteudo mt-14">
        <NuxtLink to="/lojas" class="grid overflow-hidden rounded-box bg-base-200 sm:grid-cols-2">
          <IlustracaoLojas class="aspect-2/1 w-full sm:order-last sm:h-full" />
          <div class="flex flex-col items-start justify-center p-5 sm:p-10">
            <h2 class="text-2xl sm:text-3xl">Conheça as lojas da cidade</h2>
            <p class="mt-2 text-base-content/70">Veja quem vende perto de você e fale direto com a loja.</p>
            <span class="btn btn-primary mt-5 max-sm:w-full">Ver todas as lojas</span>
          </div>
        </NuxtLink>
      </section>
    </template>
  </div>
</template>
