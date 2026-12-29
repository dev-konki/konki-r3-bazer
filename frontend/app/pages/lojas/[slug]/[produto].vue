<script setup lang="ts">
definePageMeta({ semBarra: true })
const rota = useRoute('lojas-slug-produto')
const { data, error } = await useFetch<PaginaDoProduto>(`/api/vitrine/lojas/${encodeURIComponent(String(rota.params.slug))}/produtos/${encodeURIComponent(String(rota.params.produto))}`)
if (error.value || !data.value) {
  const sumiu = error.value?.statusCode === 404
  throw createError({ statusCode: sumiu ? 404 : 502, message: sumiu ? 'Produto não encontrado' : 'Não deu para carregar o produto', fatal: true })
}
const { loja, produto, outros } = data.value
const evento = useRequestEvent()
// Buscadores devem esquecer o endereço enquanto o produto estiver fora.
if (!produto && evento) setResponseStatus(evento, 404)

const { origin } = useRequestURL()
const descricao = produto?.descricao.slice(0, 160) || `${produto?.nome ?? 'Produto'} na ${loja.nome}`
useSeoMeta({
  title: produto ? `${produto.nome}, ${loja.nome}` : 'Produto fora da vitrine', description: descricao,
  ogTitle: produto?.nome, ogDescription: descricao, ogType: 'website', ogImage: produto?.foto ? origin + urlImagem(produto.foto, 900) : undefined,
})

onMounted(() => { if (produto) contarAcesso(loja.slug, 'visita', produto.slug) })
const atual = ref(0)
const carrossel = useTemplateRef('carrossel')
/** O carrossel rola sozinho com o dedo; aqui, só acompanha onde parou. */
function acompanhar() {
  const c = carrossel.value
  if (c) atual.value = Math.round(c.scrollLeft / c.clientWidth)
}
function mostrar(i: number) {
  const c = carrossel.value
  c?.scrollTo({ left: i * c.clientWidth, behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' })
}
/** Com o cupom, o que o cliente vai pagar. */
const preco = computed(() => cupom.value?.precoCentavos ?? produto?.precoCentavos ?? null)
const escolha = ref<string[]>(produto?.variacoes.map(() => '') ?? [])
const cupom = ref<CupomNoProduto | null>(null)
function escolher(i: number, opcao: string) {
  escolha.value[i] = escolha.value[i] === opcao ? '' : opcao
  const daOpcao = produto?.fotos.findIndex(f => f.opcao === opcao) ?? -1
  if (escolha.value[i] && daOpcao >= 0) mostrar(daOpcao)
}
</script>

<template>
  <div class="conteudo pt-6">
    <nav aria-label="Caminho" class="flex flex-wrap gap-x-2 text-sm text-base-content/70">
      <NuxtLink :to="`/lojas/${loja.slug}`" class="hover:underline">{{ loja.nome }}</NuxtLink>
      <template v-if="produto">
        <span aria-hidden="true">/</span>
        <NuxtLink :to="{ path: `/lojas/${loja.slug}`, query: { categoria: produto.secao.categoria, sub: produto.secao.sub } }" class="hover:underline">{{ produto.secao.nome }}</NuxtLink>
      </template>
    </nav>
    <div v-if="produto" class="mt-3 grid gap-5 md:grid-cols-2 md:gap-8 lg:gap-14">
      <div class="min-w-0 self-start">
        <div v-if="produto.fotos.length" class="relative max-md:-mx-4 max-sm:-mt-1 sm:max-md:-mx-6">
          <div ref="carrossel" class="carousel w-full bg-base-300 md:rounded-box" tabindex="0" role="group" aria-label="Fotos do produto" @scroll.passive="acompanhar">
            <div v-for="(f, i) in produto.fotos" :key="f.arquivo" class="carousel-item w-full">
              <img :src="urlImagem(f.arquivo, 900)" :srcset="`${urlImagem(f.arquivo, 900)} 1x, ${urlImagem(f.arquivo, 1600)} 2x`" :alt="`${produto.nome}${f.opcao ? `, ${f.opcao}` : ''}`" :loading="i ? 'lazy' : 'eager'" class="aspect-4/5 w-full object-contain">
            </div>
          </div>
          <span v-if="produto.fotos.length > 1" class="badge badge-neutral absolute right-3 bottom-3 tabular-nums" aria-hidden="true">{{ atual + 1 }}/{{ produto.fotos.length }}</span>
        </div>
        <ul v-if="produto.fotos.length > 1" class="mt-3 flex gap-2 overflow-x-auto">
          <li v-for="(f, i) in produto.fotos" :key="f.arquivo" class="shrink-0">
            <button type="button" :aria-label="`Ver foto ${i + 1}${f.opcao ? `, ${f.opcao}` : ''}`" :aria-pressed="atual === i" class="block overflow-hidden rounded-field border-2" :class="atual === i ? 'border-base-content' : 'border-transparent'" @click="mostrar(i)">
              <img :src="urlImagem(f.arquivo, 400)" alt="" class="aspect-4/5 w-14 object-cover sm:w-16">
            </button>
          </li>
        </ul>
      </div>
      <div class="min-w-0">
        <p v-if="produto.lancamento" class="mb-3 badge badge-neutral">Lançamento</p>
        <p v-if="produto.marca" class="text-base-content/70">{{ produto.marca }}</p>
        <h1 class="text-3xl break-words sm:text-4xl">{{ produto.nome }}</h1>
        <Preco :produto="produto" com-prazo class="mt-3 text-2xl" />
        <p v-if="!produto.disponivel" class="mt-3 font-medium text-error">Indisponível no momento. Pergunte à loja quando volta.</p>
        <p v-if="produto.descricao" class="mt-5 max-w-prose break-words whitespace-pre-line">{{ produto.descricao }}</p>
        <dl v-if="produto.variacoes.length" class="mt-6 space-y-4">
          <div v-for="(v, i) in produto.variacoes" :key="v.nome">
            <dt class="text-sm font-medium">{{ v.nome }}</dt>
            <dd class="mt-1.5 flex flex-wrap gap-2">
              <button
                v-for="opcao in v.valores" :key="opcao" type="button" :aria-pressed="escolha[i] === opcao"
                class="btn min-w-11" :class="escolha[i] === opcao && 'btn-neutral'"
                @click="escolher(i, opcao)"
              >{{ opcao }}</button>
            </dd>
          </div>
        </dl>
        <CupomDoProduto v-if="produto.aceitaCupom" v-model="cupom" :loja="loja.slug" :produto="produto.slug" class="mt-6" />
        <LojaContatos :loja="loja" :produto="produto.nome" :escolha="escolha.filter(Boolean).join(', ')" :cupom="cupom?.codigo" fixo class="mt-6 md:mt-8" @contato="contarAcesso(loja.slug, $event, produto.slug)">
          <p class="text-lg leading-tight font-semibold tabular-nums">{{ preco === null ? 'Consulte' : formatarPreco(preco) }}</p>
        </LojaContatos>
        <div class="mt-2 flex items-center gap-3"><BotaoCompartilhar :titulo="produto.nome" :caminho="rota.path" @compartilhado="contarAcesso(loja.slug, 'compartilhamento', produto.slug)" /><BotaoFavorito tipo="produtos" :chave="`${loja.slug}/${produto.slug}`" :nome="produto.nome" /></div>
        <section v-if="produto.caracteristicas.length || produto.referencia" class="mt-8">
          <h2 class="text-lg">Características</h2>
          <dl class="mt-2 divide-y divide-base-300 border-y border-base-300">
            <div v-for="c in produto.caracteristicas" :key="c.nome" class="flex justify-between gap-6 py-2"><dt class="text-base-content/70">{{ c.nome }}</dt><dd class="min-w-0 text-right break-words">{{ c.valor }}</dd></div>
            <div v-if="produto.referencia" class="flex justify-between gap-6 py-2"><dt class="text-base-content/70">Referência</dt><dd>{{ produto.referencia }}</dd></div>
          </dl>
        </section>
        <section v-if="produto.tags.length" class="mt-8">
          <h2 class="text-lg">Tags</h2>
          <ul class="mt-2 flex flex-wrap gap-2">
            <li v-for="t in produto.tags" :key="t.valor"><NuxtLink :to="{ path: '/buscar', query: { tag: t.valor } }" class="btn font-normal">{{ t.nome }}</NuxtLink></li>
          </ul>
        </section>
        <NuxtLink :to="{ path: '/denunciar', query: { loja: loja.slug, produto: produto.slug } }" rel="nofollow" class="mt-6 flex min-h-11 w-fit items-center text-sm text-base-content/70 link">Denunciar este produto</NuxtLink>
        <NuxtLink :to="`/lojas/${loja.slug}`" class="mt-4 flex items-center gap-4 border-t border-base-300 pt-6">
          <LojaMarca :loja="{ nome: loja.nome, cor: loja.cor, logo: loja.logo ? urlImagem(loja.logo, 400) : undefined }" />
          <span><span class="block font-medium link">{{ loja.nome }}</span>
            <span class="text-sm text-base-content/70">{{ [loja.endereco, loja.bairro].filter(Boolean).join(', ') }}</span></span>
        </NuxtLink>
      </div>
    </div>
    <div v-else class="mt-6">
      <h1 class="text-3xl">Este produto saiu da vitrine</h1>
      <p class="mt-3 max-w-prose text-lg text-base-content/70">A {{ loja.nome }} pode ainda ter a peça ou algo parecido. Pergunte ou veja o que está na vitrine.</p>
      <LojaContatos :loja="loja" class="mt-6" @contato="contarAcesso(loja.slug, $event)" />
      <NuxtLink :to="`/lojas/${loja.slug}`" class="btn mt-4">Ver a loja</NuxtLink>
    </div>
    <section v-if="outros.length" class="mt-14">
      <h2 class="text-2xl">Mais de {{ loja.nome }}</h2>
      <div class="mt-4 grid grid-cols-2 gap-x-4 gap-y-8 lg:grid-cols-4">
        <CartaoVitrine v-for="p in outros" :key="p.slug" :produto="p" />
      </div>
    </section>
  </div>
</template>
