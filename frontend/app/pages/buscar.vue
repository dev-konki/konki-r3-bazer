<script setup lang="ts">
const rota = useRoute('buscar')
const chaves = ['q', 'loja', 'categoria', 'sub', 'bairro', 'tag', 'min', 'max', 'promocao', 'ordem'] as const
type Chave = typeof chaves[number]
const f = computed(() => Object.fromEntries(chaves.map((c) => {
  const v = rota.query[c]
  return [c, typeof v === 'string' ? v : '']
})) as Record<Chave, string>)
const pagina = computed(() => Math.max(1, Math.trunc(Number(rota.query.pagina)) || 1))
/** No endereço, o preço fica em reais. A API recebe centavos. */
const centavos = (v: string) => lerPreco(v) || undefined
const consulta = computed(() => ({ ...f.value, min: centavos(f.value.min), max: centavos(f.value.max), pagina: pagina.value }))

const [{ data: opcoes }, { data: lista, error, refresh }] = await Promise.all([
  useFetch<FiltrosPublicos>('/api/vitrine/filtros'),
  useFetch<ListaPublica>('/api/vitrine/produtos', { query: consulta }),
])

/** Um filtro novo volta à primeira página. */
const filtrar = (mudanca: Partial<Record<Chave, string>>) => navigateTo({ path: '/buscar', query: { ...rota.query, pagina: undefined, ...mudanca } })
const valor = (e: Event) => (e.target as HTMLInputElement).value.trim() || undefined
const naPagina = (n: number) => ({ query: { ...rota.query, pagina: n > 1 ? n : undefined } })
const paginas = computed(() => Math.max(1, Math.ceil((lista.value?.total ?? 0) / (lista.value?.porPagina ?? 1))))

const secoes = computed(() => opcoes.value?.secoes ?? [])
const categorias = computed(() => [...new Map(secoes.value.map(s => [s.categoria, s.nomeCategoria]))])
const subcategorias = computed(() => secoes.value.filter(s => s.categoria === f.value.categoria))
const seletores = computed(() => [
  { chave: 'loja', nome: 'Loja', todos: 'Todas', opcoes: opcoes.value?.lojas ?? [] },
  { chave: 'bairro', nome: 'Bairro', todos: 'Todos', opcoes: opcoes.value?.bairros ?? [] },
  { chave: 'tag', nome: 'Tag', todos: 'Todas', opcoes: opcoes.value?.tags ?? [] },
] as const)
const quantos = computed(() => chaves.filter(c => c !== 'q' && c !== 'ordem' && f.value[c]).length)
const filtrosAbertos = ref(false)
const lojaEscolhida = computed(() => opcoes.value?.lojas.find(l => l.valor === f.value.loja)?.nome)
const titulo = computed(() => lojaEscolhida.value ? `Produtos de ${lojaEscolhida.value}` : 'Produtos')
useHead({ title: titulo })
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl break-words">{{ titulo }}</h1>
    <CampoBusca :inicial="f.q" dica="Nome, marca, referência ou tag" class="mt-4 max-w-2xl" />
    <FaixaCampanha v-for="c in opcoes?.campanhas" :key="c.slug" :campanha="c" :para="`/campanhas/${c.slug}`" class="mt-6" />

    <div class="mt-6 grid gap-8 lg:grid-cols-[14rem_1fr]">
      <div>
        <button type="button" class="botao-leve w-full lg:hidden" :aria-expanded="filtrosAbertos" aria-controls="filtros" @click="filtrosAbertos = !filtrosAbertos">
          Filtros{{ quantos ? ` (${quantos})` : '' }}
        </button>
        <div id="filtros" class="mt-4 grid content-start gap-4 sm:max-lg:grid-cols-2 lg:mt-0" :class="!filtrosAbertos && 'max-lg:hidden'">
          <label class="text-sm font-medium">Categoria
            <select class="campo mt-1" :value="f.categoria" @change="filtrar({ categoria: valor($event), sub: undefined })">
              <option value="">Todas</option>
              <option v-for="[slug, nome] in categorias" :key="slug" :value="slug">{{ nome }}</option>
            </select>
          </label>
          <label v-if="subcategorias.length" class="text-sm font-medium">Subcategoria
            <select class="campo mt-1" :value="f.sub" @change="filtrar({ sub: valor($event) })">
              <option value="">Todas</option>
              <option v-for="s in subcategorias" :key="s.sub" :value="s.sub">{{ s.nome }}</option>
            </select>
          </label>
          <fieldset class="text-sm font-medium">
            <legend>Preço em reais</legend>
            <div class="mt-1 flex gap-2">
              <input class="campo" inputmode="decimal" placeholder="De" aria-label="Preço mínimo" :value="f.min" @change="filtrar({ min: valor($event) })">
              <input class="campo" inputmode="decimal" placeholder="Até" aria-label="Preço máximo" :value="f.max" @change="filtrar({ max: valor($event) })">
            </div>
            <p v-if="f.min || f.max" class="mt-1 font-normal text-nevoa">Peças sem preço na página ficam de fora.</p>
          </fieldset>
          <label class="flex min-h-11 items-center gap-3 text-sm font-medium">
            <input type="checkbox" class="size-4 accent-anil" :checked="f.promocao === '1'" @change="filtrar({ promocao: ($event.target as HTMLInputElement).checked ? '1' : undefined })"> Só em promoção
          </label>
          <label v-for="s in seletores" :key="s.chave" class="text-sm font-medium">{{ s.nome }}
            <select class="campo mt-1" :value="f[s.chave]" @change="filtrar({ [s.chave]: valor($event) })">
              <option value="">{{ s.todos }}</option>
              <option v-for="o in s.opcoes" :key="o.valor" :value="o.valor">{{ o.nome }}</option>
            </select>
          </label>
        </div>
      </div>

      <div class="min-w-0">
        <p v-if="error" role="alert">Não deu para buscar. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
        <template v-else-if="lista">
          <div class="flex min-h-11 flex-wrap items-center gap-x-6">
            <p aria-live="polite">{{ contar(lista.total, 'produto', 'produtos') }}</p>
            <NuxtLink v-if="quantos || f.q" to="/buscar" class="flex min-h-11 items-center text-anil underline underline-offset-4">Limpar busca</NuxtLink>
            <label class="ml-auto flex items-center gap-2 text-sm">Ordem
              <select class="campo" :value="f.ordem" @change="filtrar({ ordem: valor($event) })">
                <option value="">Mais recentes</option>
                <option value="menor-preco">Menor preço</option>
                <option value="maior-preco">Maior preço</option>
              </select>
            </label>
          </div>
          <div v-if="lista.produtos.length" class="mt-4 grid grid-cols-2 gap-x-4 gap-y-8 md:grid-cols-3">
            <CartaoVitrine v-for="p in lista.produtos" :key="`${p.loja}/${p.slug}`" :produto="p" mostrar-loja />
          </div>
          <div v-else class="cartao mt-4 p-8">
            <h2 class="text-xl">Nenhuma peça com essa busca</h2>
            <p class="mt-1 text-nevoa">Tente uma palavra mais geral ou tire algum filtro.</p>
          </div>
          <nav v-if="paginas > 1" aria-label="Páginas" class="mt-10 flex flex-wrap items-center gap-4">
            <NuxtLink v-if="pagina > 1" :to="naPagina(pagina - 1)" rel="prev" class="botao-leve">Anterior</NuxtLink>
            <span>Página {{ pagina }} de {{ paginas }}</span>
            <NuxtLink v-if="pagina < paginas" :to="naPagina(pagina + 1)" rel="next" class="botao-leve">Próxima</NuxtLink>
          </nav>
        </template>
      </div>
    </div>
  </div>
</template>
