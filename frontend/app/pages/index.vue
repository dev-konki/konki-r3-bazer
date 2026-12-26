<script setup lang="ts">
const { categoriasAtivas, loja, lojasVisiveis, produtosVisiveis, precoPublico, ehNovidade, campanhasDe, categoriaDe } = useDados()
const destaques = computed(() => produtosVisiveis.value.filter(p => p.destaquePlataforma).slice(0, 4))
const novidades = computed(() => produtosVisiveis.value.filter(ehNovidade).sort((a, b) => a.criadoHaDias - b.criadoHaDias).slice(0, 4))
const populares = computed(() => [...produtosVisiveis.value].sort((a, b) => b.metricas.visitas - a.metricas.visitas).slice(0, 4))
const { eu } = useConsumidor()
const paraVoce = computed(() => produtosVisiveis.value
  .filter(p => eu.value.categorias.includes(categoriaDe(p.subcategoriaId)?.id ?? '')).slice(0, 4))
const lojasDestaque = computed(() => lojasVisiveis.value.filter(l => l.destaque))
const colecoes = computed(() => lojasVisiveis.value.flatMap(l => l.colecoes
  .filter(c => c.publica && c.produtos.length).map(c => ({ ...c, loja: l }))))
const arara = computed(() => ['p1', 'p8', 'p9', 'p15', 'p11', 'p7']
  .flatMap(id => produtosVisiveis.value.find(p => p.id === id) ?? []))
</script>

<template>
  <div>
    <section class="overflow-hidden bg-white">
      <div class="conteudo pt-10 sm:pt-16">
        <h1 class="max-w-2xl text-4xl leading-tight font-bold sm:text-6xl sm:leading-[1.05]">As lojas de roupa da sua cidade em uma só vitrine</h1>
        <p class="mt-4 max-w-xl text-lg text-nevoa">Encontre a peça aqui e combine a compra direto com a loja.</p>
        <CampoBusca class="mt-6 max-w-xl" />
      </div>
      <div class="conteudo mt-10 overflow-x-auto pb-10">
        <div class="w-max min-w-full">
          <div class="h-1.5 rounded-full bg-tinta" />
          <ul class="flex justify-between gap-2">
            <li v-for="p in arara" :key="p.id" class="w-36 shrink-0 sm:w-40">
              <NuxtLink :to="`/lojas/${loja(p.lojaId)?.slug}/${p.slug}`" class="peca block text-center">
                <PecaDesenho :peca="p.peca" :cor="p.cor" cabide class="w-full" />
                <EtiquetaPreco :centavos="precoPublico(p)" class="mt-2" />
                <span class="mt-1 block text-sm">{{ p.nome }}</span>
              </NuxtLink>
            </li>
          </ul>
        </div>
      </div>
    </section>

    <div v-if="campanhasDe('inicio-topo').length" class="conteudo mt-8 space-y-4">
      <FaixaCampanha v-for="c in campanhasDe('inicio-topo')" :key="c.id" :campanha="c" />
    </div>

    <section class="conteudo mt-12">
      <h2 class="text-2xl">Categorias</h2>
      <div class="mt-4 grid gap-x-8 gap-y-6 sm:grid-cols-2 lg:grid-cols-4">
        <div v-for="c in categoriasAtivas" :key="c.id" class="border-t-2 border-tinta pt-3">
          <NuxtLink :to="{ path: '/buscar', query: { categoria: c.id } }" class="flex min-h-11 items-center font-titulo text-xl font-semibold hover:underline">{{ c.nome }}</NuxtLink>
          <ul class="flex flex-wrap gap-x-4">
            <li v-for="s in c.subcategorias" :key="s.id">
              <NuxtLink :to="{ path: '/buscar', query: { categoria: c.id, sub: s.id } }" class="flex min-h-9 items-center text-nevoa hover:text-tinta hover:underline">{{ s.nome }}</NuxtLink>
            </li>
          </ul>
        </div>
      </div>
    </section>

    <GradeProdutos v-if="paraVoce.length" titulo="Das suas categorias" :produtos="paraVoce" class="conteudo mt-14" />
    <GradeProdutos v-if="destaques.length" titulo="Em destaque" :produtos="destaques" class="conteudo mt-14" />
    <GradeProdutos v-if="novidades.length" titulo="Novidades" :produtos="novidades" para="/buscar?novidades=1" class="conteudo mt-14" />

    <div v-if="campanhasDe('inicio-meio').length" class="conteudo mt-14 space-y-4">
      <FaixaCampanha v-for="c in campanhasDe('inicio-meio')" :key="c.id" :campanha="c" />
    </div>

    <GradeProdutos titulo="Mais vistos" :produtos="populares" para="/buscar?ordem=populares" class="conteudo mt-14" />

    <section v-if="colecoes.length" class="conteudo mt-14">
      <h2 class="text-2xl">Coleções das lojas</h2>
      <ul class="mt-4 grid gap-4 md:grid-cols-2">
        <li v-for="c in colecoes" :key="`${c.loja.id}-${c.id}`">
          <NuxtLink :to="{ path: `/lojas/${c.loja.slug}`, query: { colecao: c.id } }" class="cartao flex h-full flex-col p-5 hover:border-tinta">
            <span class="font-titulo text-xl font-semibold">{{ c.nome }}</span>
            <span class="mt-1">{{ c.descricao }}</span>
            <span class="mt-2 text-sm text-nevoa">{{ c.loja.nome }}</span>
          </NuxtLink>
        </li>
      </ul>
    </section>

    <section v-if="lojasDestaque.length" class="conteudo mt-14">
      <div class="flex items-baseline justify-between gap-4">
        <h2 class="text-2xl">Lojas em destaque</h2>
        <NuxtLink to="/lojas" class="text-anil underline underline-offset-4">Ver todas</NuxtLink>
      </div>
      <div class="mt-4 grid gap-4 md:grid-cols-2">
        <LojaCartao v-for="l in lojasDestaque" :key="l.id" :loja="l" />
      </div>
    </section>
  </div>
</template>

<style scoped>
.peca {
  transform-origin: top center;
  transition: transform 0.3s ease-out;
}
.peca:hover {
  transform: rotate(2.5deg);
}
@media (prefers-reduced-motion: reduce) {
  .peca { transition: none; }
  .peca:hover { transform: none; }
}
</style>
