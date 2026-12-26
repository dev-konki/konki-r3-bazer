<script setup lang="ts">
const rota = useRoute('lojas-slug')
const { dados, lojasVisiveis, produtosVisiveis, temRecurso, campanhasDaLoja, cuponsPublicos, promocaoDe } = useDados()
const loja = computed(() => lojasVisiveis.value.find(l => l.slug === rota.params.slug))
if (!loja.value) throw createError({ statusCode: 404, message: 'Loja não encontrada', fatal: true })
useSeoMeta({
  title: () => loja.value?.nome, description: () => loja.value?.descricao,
  ogTitle: () => loja.value?.nome, ogDescription: () => loja.value?.descricao, ogType: 'website',
})
onMounted(() => { loja.value!.metricas.visitas++ })

const produtos = computed(() => produtosVisiveis.value.filter(p => p.lojaId === loja.value?.id))
const subcategorias = computed(() => dados.value.categorias
  .flatMap(c => c.subcategorias)
  .filter(s => produtos.value.some(p => p.subcategoriaId === s.id)))
const escolhida = ref('')
const colecoes = computed(() => temRecurso(loja.value!, 'colecoes') ? loja.value!.colecoes.filter(c => c.publica) : [])
const colecao = computed(() => colecoes.value.find(c => c.id === rota.query.colecao))
const banners = computed(() => temRecurso(loja.value!, 'banners') ? loja.value!.banners.filter(b => b.ativo) : [])
const mostrados = computed(() => produtos.value.filter(p =>
  (!escolhida.value || p.subcategoriaId === escolhida.value) && (!colecao.value || colecao.value.produtos.includes(p.id))))
const emPromocao = computed(() => produtos.value.filter(promocaoDe).slice(0, 4))
const destaques = computed(() => produtos.value.filter(p => p.destaque).slice(0, 4))
</script>

<template>
  <div v-if="loja">
    <section class="border-b border-linha" :style="{ backgroundColor: `color-mix(in oklab, ${loja.cor} 18%, white)` }">
      <div class="conteudo grid gap-6 py-10 md:grid-cols-[1fr_auto] md:items-end">
        <div>
          <LojaMarca :loja="loja" class="mb-4" />
          <h1 class="text-4xl font-bold sm:text-5xl">{{ loja.nome }}</h1>
          <p class="mt-3 max-w-xl text-lg">{{ loja.descricao }}</p>
          <p class="mt-3"><template v-if="loja.publico.endereco">{{ loja.endereco }}, </template>{{ loja.cidade }}, {{ loja.uf }}</p>
        </div>
        <div>
          <LojaContatos :loja="loja" />
          <div class="mt-2 flex gap-2">
            <BotaoFavorito tipo="lojas" :id="loja.id" :nome="loja.nome" />
            <BotaoCompartilhar :titulo="colecao ? `${colecao.nome}, ${loja.nome}` : loja.nome" :caminho="rota.fullPath" :metricas="loja.metricas" :rotulo="colecao ? 'Compartilhar coleção' : 'Compartilhar catálogo'" />
          </div>
        </div>
      </div>
    </section>
    <div class="conteudo pt-8">
      <FaixaCampanha v-for="c in campanhasDaLoja(loja)" :key="c.id" :campanha="c" class="mb-6" />
      <div v-for="b in banners" :key="b.id" class="mb-6 rounded-lg bg-etiqueta px-5 py-4">
        <p class="font-titulo text-xl font-semibold">{{ b.titulo }}</p>
        <p>{{ b.texto }}</p>
      </div>
      <ul v-if="loja.fotos.length" class="mb-6 flex gap-3 overflow-x-auto">
        <li v-for="(f, i) in loja.fotos" :key="f" class="shrink-0"><img :src="f" :alt="`${loja.nome}, foto ${i + 1}`" class="h-48 rounded-lg object-cover"></li>
      </ul>
      <template v-if="!colecao">
        <CuponsLoja :cupons="cuponsPublicos(loja)" class="mb-10" />
        <GradeProdutos v-if="emPromocao.length" titulo="Em promoção" :produtos="emPromocao" :para="`/buscar?loja=${loja.id}&promocao=1`" esconder-loja class="mb-10" />
      </template>
      <GradeProdutos v-if="destaques.length && !colecao" titulo="Destaques da loja" :produtos="destaques" esconder-loja class="mb-10" />
      <div v-if="colecoes.length" class="mb-8">
        <h2 class="text-2xl">Coleções</h2>
        <ul class="mt-3 flex flex-wrap gap-3">
          <li v-for="c in colecoes" :key="c.id">
            <NuxtLink
              :to="{ query: colecao?.id === c.id ? {} : { colecao: c.id } }" :aria-current="colecao?.id === c.id || undefined"
              class="block rounded-lg border px-4 py-3" :class="colecao?.id === c.id ? 'border-tinta bg-tinta text-white' : 'border-linha bg-white hover:border-tinta'"
            ><span class="block font-medium">{{ c.nome }}</span><span class="text-sm">{{ c.descricao }}</span></NuxtLink>
          </li>
        </ul>
      </div>
      <h2 class="mb-3 text-2xl">{{ colecao?.nome ?? 'Catálogo' }}</h2>
      <CampoBusca :loja="loja.id" :dica="`Buscar em ${loja.nome}`" class="max-w-xl" />
      <template v-if="produtos.length">
        <div class="mt-6 flex flex-wrap gap-2" role="group" aria-label="Filtrar por subcategoria">
          <button
            v-for="s in [{ id: '', nome: 'Tudo' }, ...subcategorias]" :key="s.id" :aria-pressed="escolhida === s.id"
            class="min-h-11 rounded-md border px-4" :class="escolhida === s.id ? 'border-tinta bg-tinta text-white' : 'border-linha bg-white hover:border-tinta'"
            @click="escolhida = s.id"
          >{{ s.nome }}</button>
        </div>
        <div class="mt-6 grid grid-cols-2 gap-x-4 gap-y-8 lg:grid-cols-4">
          <ProdutoCartao v-for="p in mostrados" :key="p.id" :produto="p" esconder-loja />
        </div>
      </template>
      <p v-else class="mt-10 text-nevoa">Esta loja ainda não publicou produtos.</p>
      <LojaAvaliacoes v-if="dados.configuracoes.avaliacoes" :loja="loja" class="mt-14" />
      <BotaoDenunciar tipo="loja" :alvo-id="loja.id" class="mt-8" />
    </div>
  </div>
</template>
