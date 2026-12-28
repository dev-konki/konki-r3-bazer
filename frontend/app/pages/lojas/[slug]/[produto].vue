<script setup lang="ts">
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
const foto = ref(produto?.fotos[0])
const escolha = ref<string[]>(produto?.variacoes.map(() => '') ?? [])
const cupom = ref<CupomNoProduto | null>(null)
function escolher(i: number, opcao: string) {
  escolha.value[i] = escolha.value[i] === opcao ? '' : opcao
  if (escolha.value[i]) foto.value = produto?.fotos.find(f => f.opcao === opcao) ?? foto.value
}
</script>

<template>
  <div class="conteudo pt-6">
    <nav aria-label="Caminho" class="flex flex-wrap gap-x-2 text-sm text-nevoa">
      <NuxtLink :to="`/lojas/${loja.slug}`" class="hover:underline">{{ loja.nome }}</NuxtLink>
      <template v-if="produto">
        <span aria-hidden="true">/</span>
        <NuxtLink :to="{ path: `/lojas/${loja.slug}`, query: { categoria: produto.secao.categoria, sub: produto.secao.sub } }" class="hover:underline">{{ produto.secao.nome }}</NuxtLink>
      </template>
    </nav>
    <div v-if="produto" class="mt-4 grid gap-8 md:grid-cols-2 lg:gap-14">
      <div class="min-w-0 self-start">
        <img v-if="foto" :src="urlImagem(foto.arquivo, 900)" :srcset="`${urlImagem(foto.arquivo, 900)} 1x, ${urlImagem(foto.arquivo, 1600)} 2x`" :alt="`${produto.nome}${foto.opcao ? `, ${foto.opcao}` : ''}`" class="aspect-4/5 w-full rounded-lg bg-linha object-contain">
        <ul v-if="produto.fotos.length > 1" class="mt-3 flex flex-wrap gap-3">
          <li v-for="(f, i) in produto.fotos" :key="f.arquivo">
            <button type="button" :aria-label="`Ver foto ${i + 1}${f.opcao ? `, ${f.opcao}` : ''}`" :aria-pressed="foto?.arquivo === f.arquivo" class="block overflow-hidden rounded border-2" :class="foto?.arquivo === f.arquivo ? 'border-tinta' : 'border-transparent'" @click="foto = f">
              <img :src="urlImagem(f.arquivo, 400)" alt="" class="aspect-4/5 w-16 object-cover">
            </button>
          </li>
        </ul>
      </div>
      <div class="min-w-0">
        <p v-if="produto.lancamento" class="mb-3 w-fit rounded bg-tinta px-2 py-1 text-sm font-medium text-white">Lançamento</p>
        <p v-if="produto.marca" class="text-nevoa">{{ produto.marca }}</p>
        <h1 class="text-3xl break-words sm:text-4xl">{{ produto.nome }}</h1>
        <EtiquetaPreco :centavos="produto.precoCentavos" class="mt-4 text-xl!" />
        <PrecoPromocao :produto="produto" com-prazo class="mt-2" />
        <p v-if="!produto.disponivel" class="mt-3 font-medium text-alerta">Indisponível no momento. Pergunte à loja quando volta.</p>
        <p v-if="produto.descricao" class="mt-5 max-w-prose break-words whitespace-pre-line">{{ produto.descricao }}</p>
        <dl v-if="produto.variacoes.length" class="mt-6 space-y-4">
          <div v-for="(v, i) in produto.variacoes" :key="v.nome">
            <dt class="text-sm font-medium">{{ v.nome }}</dt>
            <dd class="mt-1.5 flex flex-wrap gap-2">
              <button
                v-for="opcao in v.valores" :key="opcao" type="button" :aria-pressed="escolha[i] === opcao"
                class="min-h-11 min-w-11 rounded border px-3" :class="escolha[i] === opcao ? 'border-tinta bg-tinta text-white' : 'border-linha bg-white hover:border-tinta'"
                @click="escolher(i, opcao)"
              >{{ opcao }}</button>
            </dd>
          </div>
        </dl>
        <CupomDoProduto v-if="produto.aceitaCupom" v-model="cupom" :loja="loja.slug" :produto="produto.slug" class="mt-6" />
        <LojaContatos :loja="loja" :produto="produto.nome" :escolha="escolha.filter(Boolean).join(', ')" :cupom="cupom?.codigo" class="mt-8" @contato="contarAcesso(loja.slug, $event, produto.slug)" />
        <div class="mt-2 flex items-center gap-3"><BotaoCompartilhar :titulo="produto.nome" :caminho="rota.path" @compartilhado="contarAcesso(loja.slug, 'compartilhamento', produto.slug)" /><BotaoFavorito tipo="produtos" :chave="`${loja.slug}/${produto.slug}`" :nome="produto.nome" /></div>
        <section v-if="produto.caracteristicas.length || produto.referencia" class="mt-8">
          <h2 class="text-lg">Características</h2>
          <dl class="mt-2 divide-y divide-linha border-y border-linha">
            <div v-for="c in produto.caracteristicas" :key="c.nome" class="flex justify-between gap-6 py-2"><dt class="text-nevoa">{{ c.nome }}</dt><dd class="min-w-0 text-right break-words">{{ c.valor }}</dd></div>
            <div v-if="produto.referencia" class="flex justify-between gap-6 py-2"><dt class="text-nevoa">Referência</dt><dd>{{ produto.referencia }}</dd></div>
          </dl>
        </section>
        <section v-if="produto.tags.length" class="mt-8">
          <h2 class="text-lg">Tags</h2>
          <ul class="mt-2 flex flex-wrap gap-2">
            <li v-for="t in produto.tags" :key="t.valor"><NuxtLink :to="{ path: '/buscar', query: { tag: t.valor } }" class="flex min-h-11 items-center rounded border border-linha bg-white px-3 hover:border-tinta">{{ t.nome }}</NuxtLink></li>
          </ul>
        </section>
        <NuxtLink :to="{ path: '/denunciar', query: { loja: loja.slug, produto: produto.slug } }" rel="nofollow" class="mt-6 flex min-h-11 w-fit items-center text-sm text-nevoa underline underline-offset-4">Denunciar este produto</NuxtLink>
        <NuxtLink :to="`/lojas/${loja.slug}`" class="mt-4 flex items-center gap-4 border-t border-linha pt-6">
          <LojaMarca :loja="{ nome: loja.nome, cor: loja.cor, logo: loja.logo ? urlImagem(loja.logo, 400) : undefined }" />
          <span><span class="block font-medium underline underline-offset-4">{{ loja.nome }}</span>
            <span class="text-sm text-nevoa">{{ [loja.endereco, loja.bairro].filter(Boolean).join(', ') }}</span></span>
        </NuxtLink>
      </div>
    </div>
    <div v-else class="mt-6">
      <h1 class="text-3xl">Este produto saiu da vitrine</h1>
      <p class="mt-3 max-w-prose text-lg text-nevoa">A {{ loja.nome }} pode ainda ter a peça ou algo parecido. Pergunte ou veja o que está na vitrine.</p>
      <LojaContatos :loja="loja" class="mt-6" @contato="contarAcesso(loja.slug, $event)" />
      <NuxtLink :to="`/lojas/${loja.slug}`" class="botao-leve mt-4">Ver a loja</NuxtLink>
    </div>
    <section v-if="outros.length" class="mt-14">
      <h2 class="text-2xl">Mais de {{ loja.nome }}</h2>
      <div class="mt-4 grid grid-cols-2 gap-x-4 gap-y-8 lg:grid-cols-4">
        <CartaoVitrine v-for="p in outros" :key="p.slug" :produto="p" />
      </div>
    </section>
  </div>
</template>
