<script setup lang="ts">
const rota = useRoute('lojas-slug')
const caminho = `/api/vitrine/lojas/${encodeURIComponent(String(rota.params.slug))}`
const texto = (v: unknown) => typeof v === 'string' ? v : ''
const filtro = computed(() => ({ categoria: texto(rota.query.categoria), sub: texto(rota.query.sub), pagina: Math.max(1, Math.trunc(Number(rota.query.pagina)) || 1) }))
const [{ data, error }, { data: lista, error: semLista, refresh }] = await Promise.all([
  useFetch<PaginaDaLoja>(caminho),
  useFetch<ListaPublica>(`${caminho}/produtos`, { query: filtro }),
])
if (error.value || !data.value) {
  const sumiu = error.value?.statusCode === 404
  throw createError({ statusCode: sumiu ? 404 : 502, message: sumiu ? 'Loja não encontrada' : 'Não deu para carregar a loja', fatal: true })
}
const loja = computed(() => data.value!.loja)
const cupons = computed(() => data.value!.cupons)
const banners = computed(() => data.value!.banners)
const colecoes = computed(() => data.value!.colecoes)
const campanhas = computed(() => data.value!.campanhas)
const secoes = computed(() => data.value!.secoes)
const paginas = computed(() => Math.max(1, Math.ceil((lista.value?.total ?? 0) / (lista.value?.porPagina ?? 1))))
const naPagina = (n: number) => ({ query: { ...rota.query, pagina: n > 1 ? n : undefined }, hash: '#produtos' })
/** O nome da categoria só aparece quando duas têm uma subcategoria igual. */
const nomeDa = (s: SecaoPublica) => secoes.value.some(x => x !== s && x.nome === s.nome) ? `${s.nome}, ${s.nomeCategoria}` : s.nome
const escolhida = (s?: SecaoPublica) => s ? filtro.value.categoria === s.categoria && filtro.value.sub === s.sub : !filtro.value.categoria && !filtro.value.sub

const capa = computed(() => loja.value.fotos[0])
const onde = computed(() => [loja.value.endereco, loja.value.bairro].filter(Boolean).join(' · '))
const resumo = computed(() => loja.value.descricao.slice(0, 160) || [loja.value.nome, loja.value.cidade].filter(Boolean).join(', em '))
onMounted(() => contarAcesso(loja.value.slug, 'visita'))
const { origin } = useRequestURL()
useSeoMeta({
  title: () => loja.value.nome, description: resumo,
  ogTitle: () => loja.value.nome, ogDescription: resumo, ogType: 'website',
  ogImage: () => capa.value ? origin + urlImagem(capa.value, 900) : undefined,
})
</script>

<template>
  <div>
    <section class="border-b border-linha" :style="{ backgroundColor: `color-mix(in oklab, ${loja.cor} 18%, white)` }">
      <img v-if="capa" :src="urlImagem(capa, 1600)" :srcset="`${urlImagem(capa, 900)} 900w, ${urlImagem(capa, 1600)} 1600w`" sizes="100vw" alt="" class="h-48 w-full object-cover sm:h-72">
      <div class="conteudo grid gap-6 py-10 md:grid-cols-[1fr_auto] md:items-end">
        <div class="min-w-0">
          <LojaMarca :loja="{ nome: loja.nome, cor: loja.cor, logo: loja.logo ? urlImagem(loja.logo, 400) : undefined }" class="mb-4" />
          <h1 class="text-4xl font-bold break-words sm:text-5xl">{{ loja.nome }}</h1>
          <p v-if="loja.descricao" class="mt-3 max-w-xl text-lg break-words whitespace-pre-line">{{ loja.descricao }}</p>
          <p v-if="onde" class="mt-3">{{ onde }}</p>
        </div>
        <div>
          <LojaContatos :loja="loja" @contato="contarAcesso(loja.slug, $event)" />
          <div class="mt-2 flex items-center gap-3"><BotaoCompartilhar :titulo="loja.nome" :caminho="rota.path" @compartilhado="contarAcesso(loja.slug, 'compartilhamento')" /><BotaoFavorito tipo="lojas" :chave="loja.slug" :nome="loja.nome" /></div>
        </div>
      </div>
    </section>
    <div class="conteudo pt-8">
      <div v-if="banners.length" class="mb-8 grid items-start gap-4" :class="banners.length > 1 && 'md:grid-cols-2'">
        <BannerLoja v-for="(b, i) in banners" :key="i" :banner="b" />
      </div>
      <ul v-if="loja.fotos.length > 1" class="mb-8 flex gap-3 overflow-x-auto" tabindex="0" aria-label="Fotos da loja">
        <li v-for="(f, i) in loja.fotos.slice(1)" :key="f" class="shrink-0"><img :src="urlImagem(f, 900)" :alt="`${loja.nome}, foto ${i + 2}`" loading="lazy" class="h-48 rounded-lg object-cover"></li>
      </ul>
      <div v-if="campanhas.length" class="mb-10 space-y-4">
        <FaixaCampanha v-for="c in campanhas" :key="c.slug" :campanha="c" :para="`${rota.path.replace(/\/$/, '')}/campanhas/${c.slug}`" />
      </div>
      <section v-if="cupons.length" class="mb-10">
        <h2 class="text-2xl">Cupons</h2>
        <p class="mt-1 text-nevoa">Digite o código na página do produto ou apresente-o à loja.</p>
        <ul class="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <li v-for="c in cupons" :key="c.codigo" class="cartao p-5">
            <p class="text-xl font-semibold break-words">{{ c.codigo }}</p>
            <p>{{ descreverDesconto(c) }}</p>
            <p class="mt-1 text-sm break-words text-nevoa">{{ condicoesCupom(c) }}</p>
          </li>
        </ul>
      </section>
      <section v-if="colecoes.length" class="mb-10">
        <h2 class="text-2xl">Coleções</h2>
        <div class="mt-4 grid gap-4 md:grid-cols-2"><CartaoColecao v-for="c in colecoes" :key="c.slug" :colecao="c" /></div>
      </section>
      <h2 id="produtos" class="scroll-mt-4 text-2xl">Produtos</h2>
      <CampoBusca v-if="secoes.length" :loja="loja.slug" dica="Buscar nesta loja" class="mt-4 max-w-md" />
      <nav v-if="secoes.length > 1" class="mt-4 flex flex-wrap gap-2" aria-label="Filtrar por subcategoria">
        <NuxtLink
          v-for="s in [undefined, ...secoes]" :key="s ? `${s.categoria}/${s.sub}` : ''"
          :to="{ query: s && { categoria: s.categoria, sub: s.sub }, hash: '#produtos' }" :aria-current="escolhida(s) || undefined"
          class="flex min-h-11 items-center rounded-md border px-4" :class="escolhida(s) ? 'border-tinta bg-tinta text-white' : 'border-linha bg-white hover:border-tinta'"
        >{{ s ? nomeDa(s) : 'Tudo' }}</NuxtLink>
      </nav>
      <p v-if="semLista" role="alert" class="mt-6">Não deu para carregar os produtos. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
      <template v-else-if="lista?.produtos.length">
        <div class="mt-6 grid grid-cols-2 gap-x-4 gap-y-8 lg:grid-cols-4">
          <CartaoVitrine v-for="p in lista.produtos" :key="p.slug" :produto="p" />
        </div>
        <nav v-if="paginas > 1" aria-label="Páginas" class="mt-10 flex flex-wrap items-center gap-4">
          <NuxtLink v-if="filtro.pagina > 1" :to="naPagina(filtro.pagina - 1)" rel="prev" class="botao-leve">Anterior</NuxtLink>
          <span>Página {{ filtro.pagina }} de {{ paginas }}</span>
          <NuxtLink v-if="filtro.pagina < paginas" :to="naPagina(filtro.pagina + 1)" rel="next" class="botao-leve">Próxima</NuxtLink>
        </nav>
      </template>
      <p v-else class="mt-6 text-nevoa">{{ secoes.length ? 'Nenhum produto aqui.' : 'Esta loja ainda não publicou produtos.' }} <NuxtLink v-if="secoes.length" :to="rota.path" class="text-anil underline underline-offset-4">Ver todos</NuxtLink></p>
      <NuxtLink :to="{ path: '/denunciar', query: { loja: loja.slug } }" rel="nofollow" class="mt-10 flex min-h-11 w-fit items-center text-sm text-nevoa underline underline-offset-4">Denunciar esta loja</NuxtLink>
    </div>
  </div>
</template>
