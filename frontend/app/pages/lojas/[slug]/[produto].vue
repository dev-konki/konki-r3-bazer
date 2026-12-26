<script setup lang="ts">
const rota = useRoute('lojas-slug-produto')
const { lojasVisiveis, produtosVisiveis, categoriaDe, subcategoria, precoPublico, temRecurso } = useDados()
const { marcarVisto } = useConsumidor()
const loja = computed(() => lojasVisiveis.value.find(l => l.slug === rota.params.slug))
const produto = computed(() => produtosVisiveis.value.find(p => p.lojaId === loja.value?.id && p.slug === rota.params.produto))
if (!produto.value) throw createError({ statusCode: 404, message: 'Produto não encontrado', fatal: true })
useSeoMeta({
  title: () => `${produto.value?.nome}, ${loja.value?.nome}`, description: () => produto.value?.descricao,
  ogTitle: () => produto.value?.nome, ogDescription: () => produto.value?.descricao, ogType: 'website',
  ogImage: () => produto.value?.fotos[0]?.url,
})
onMounted(() => {
  produto.value!.metricas.visitas++
  marcarVisto(produto.value!.id)
})

const cupom = ref<Cupom>()
const foto = ref(produto.value.fotos[0])
const escolha = ref<string[]>(produto.value.variacoes.map(() => ''))
function escolher(i: number, opcao: string) {
  escolha.value[i] = escolha.value[i] === opcao ? '' : opcao
  foto.value = produto.value?.fotos.find(f => escolha.value[i] && f.opcao === opcao) ?? foto.value
}
const skus = computed(() => temRecurso(loja.value!, 'skus') ? produto.value!.skus : [])
/** Há alguma combinação disponível com esta opção e com o que já foi escolhido? */
const temOpcao = (i: number, opcao: string) => !skus.value.length
  || skus.value.some(s => s.disponivel && s.opcoes[i] === opcao && escolha.value.every((e, n) => n === i || !e || s.opcoes[n] === e))
const sku = computed(() => skus.value.find(s => s.opcoes.every((o, i) => o === escolha.value[i])))

const categoria = computed(() => produto.value && categoriaDe(produto.value.subcategoriaId))
const outros = computed(() => produtosVisiveis.value.filter(p => p.lojaId === loja.value?.id && p.id !== produto.value?.id).slice(0, 4))
</script>

<template>
  <div v-if="produto && loja" class="conteudo pt-6">
    <nav aria-label="Caminho" class="flex flex-wrap gap-x-2 text-sm text-nevoa">
      <NuxtLink :to="{ path: '/buscar', query: { categoria: categoria?.id } }" class="hover:underline">{{ categoria?.nome }}</NuxtLink>
      <span aria-hidden="true">/</span>
      <NuxtLink :to="{ path: '/buscar', query: { categoria: categoria?.id, sub: produto.subcategoriaId } }" class="hover:underline">{{ subcategoria(produto.subcategoriaId)?.nome }}</NuxtLink>
    </nav>
    <div class="mt-4 grid gap-8 md:grid-cols-2 lg:gap-14">
      <div class="self-start">
        <ProdutoFoto :produto="produto" :foto="foto" class="w-full rounded-lg" />
        <ul v-if="produto.fotos.length > 1" class="mt-3 flex flex-wrap gap-3">
          <li v-for="(f, i) in produto.fotos" :key="f.id">
            <button type="button" :aria-label="`Ver foto ${i + 1}${f.opcao ? `, ${f.opcao}` : ''}`" :aria-pressed="foto?.id === f.id" class="block overflow-hidden rounded border-2" :class="foto?.id === f.id ? 'border-tinta' : 'border-transparent'" @click="foto = f">
              <ProdutoFoto :produto="produto" :foto="f" class="w-16" />
            </button>
          </li>
        </ul>
      </div>
      <div>
        <NuxtLink v-if="produto.marca" :to="{ path: '/buscar', query: { marca: produto.marca } }" class="text-nevoa hover:underline">{{ produto.marca }}</NuxtLink>
        <h1 class="text-3xl sm:text-4xl">{{ produto.nome }}</h1>
        <EtiquetaPreco :centavos="precoPublico(produto)" class="mt-4 text-xl!" />
        <PrecoAntes :produto="produto" com-prazo class="mt-2" />
        <p v-if="produto.disponibilidade !== 'disponivel'" class="mt-3 font-medium" :class="produto.disponibilidade === 'indisponivel' && 'text-alerta'">{{ produto.disponibilidade === 'indisponivel' ? 'Indisponível no momento. Pergunte à loja quando volta.' : 'Preço e disponibilidade sob consulta.' }}</p>
        <p class="mt-5 max-w-prose">{{ produto.descricao }}</p>
        <dl class="mt-6 space-y-4">
          <div v-for="(v, i) in produto.variacoes" :key="v.nome">
            <dt class="text-sm font-medium">{{ v.nome }}</dt>
            <dd class="mt-1.5 flex flex-wrap gap-2">
              <button
                v-for="o in v.valores" :key="o" type="button" :aria-pressed="escolha[i] === o" :disabled="!temOpcao(i, o) && escolha[i] !== o"
                class="min-h-11 min-w-11 rounded border px-3 disabled:cursor-not-allowed disabled:text-nevoa disabled:line-through"
                :class="escolha[i] === o ? 'border-tinta bg-tinta text-white' : 'border-linha bg-white enabled:hover:border-tinta'"
                @click="escolher(i, o)"
              >{{ o }}</button>
            </dd>
          </div>
        </dl>
        <p v-if="sku" class="mt-3 text-sm text-nevoa">Código {{ sku.codigo }}</p>
        <CupomProduto v-if="temRecurso(loja, 'cupons') && loja.cupons.length" v-model="cupom" :loja="loja" :produto="produto" class="mt-6" />
        <LojaContatos :loja="loja" :produto="produto" :escolha="escolha.filter(Boolean).join(', ')" :cupom="cupom?.codigo" class="mt-8" />
        <div class="mt-2 flex gap-2">
          <BotaoFavorito tipo="produtos" :id="produto.id" :nome="produto.nome" />
          <BotaoCompartilhar :titulo="produto.nome" :caminho="rota.path" :metricas="produto.metricas" />
        </div>
        <section v-if="produto.caracteristicas.length" class="mt-8">
          <h2 class="text-lg">Características</h2>
          <dl class="mt-2 divide-y divide-linha border-y border-linha">
            <div v-for="c in produto.caracteristicas" :key="c.nome" class="flex justify-between gap-6 py-2"><dt class="text-nevoa">{{ c.nome }}</dt><dd class="text-right">{{ c.valor }}</dd></div>
            <div v-if="produto.referencia" class="flex justify-between gap-6 py-2"><dt class="text-nevoa">Referência</dt><dd>{{ produto.referencia }}</dd></div>
          </dl>
        </section>
        <NuxtLink :to="`/lojas/${loja.slug}`" class="mt-8 flex items-center gap-4 border-t border-linha pt-6">
          <LojaMarca :loja="loja" />
          <span><span class="block font-medium underline underline-offset-4">{{ loja.nome }}</span>
            <span class="text-sm text-nevoa"><template v-if="loja.publico.endereco">{{ loja.endereco }}, </template>{{ loja.cidade }}</span></span>
        </NuxtLink>
        <ul v-if="produto.tags.length" aria-label="Tags" class="mt-6 flex flex-wrap gap-x-4">
          <li v-for="t in produto.tags" :key="t">
            <NuxtLink :to="{ path: '/buscar', query: { tag: t } }" class="flex min-h-9 items-center text-sm text-anil underline underline-offset-4">{{ t }}</NuxtLink>
          </li>
        </ul>
        <BotaoDenunciar tipo="produto" :alvo-id="produto.id" class="mt-4" />
      </div>
    </div>
    <section v-if="outros.length" class="mt-14">
      <h2 class="text-2xl">Mais de {{ loja.nome }}</h2>
      <div class="mt-4 grid grid-cols-2 gap-x-4 gap-y-8 lg:grid-cols-4">
        <ProdutoCartao v-for="p in outros" :key="p.id" :produto="p" esconder-loja />
      </div>
    </section>
  </div>
</template>
