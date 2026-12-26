<script setup lang="ts">
useHead({ title: 'Buscar produtos' })
const { loja, lojasVisiveis, produtosVisiveis, categoriasAtivas, categoriaDe, subcategoria, precoPublico, precoAntes, ehNovidade, campanhasDe } = useDados()
const { eu } = useConsumidor()
const { avisar } = useAviso()
const rota = useRoute()

const chaves = ['q', 'loja', 'categoria', 'sub', 'tag', 'marca', 'cidade', 'min', 'max', 'promocao', 'novidades', 'disponiveis', 'ordem'] as const
const f = computed(() => Object.fromEntries(chaves.map((c) => {
  const v = rota.query[c]
  return [c, typeof v === 'string' ? v : '']
})) as Record<typeof chaves[number], string>)
function filtrar(mudanca: Record<string, string | undefined>) {
  return navigateTo({ path: '/buscar', query: { ...rota.query, ...mudanca } })
}
const valor = (e: Event) => (e.target as HTMLInputElement).value.trim() || undefined
const marcado = (e: Event) => (e.target as HTMLInputElement).checked ? '1' : undefined

const unicos = (l: string[]) => [...new Set(l)].sort((a, b) => a.localeCompare(b))
const marcas = computed(() => unicos(produtosVisiveis.value.map(p => p.marca).filter(Boolean)))
const cidades = computed(() => unicos(lojasVisiveis.value.map(l => l.cidade)))

const resultado = computed(() => {
  const min = lerPreco(f.value.min)
  const max = lerPreco(f.value.max)
  const palavras = semAcento(f.value.q).split(/\s+/)
  const lista = produtosVisiveis.value.filter((p) => {
    const categoria = categoriaDe(p.subcategoriaId)
    const dona = loja(p.lojaId)
    const preco = precoPublico(p)
    if (f.value.loja && p.lojaId !== f.value.loja) return false
    if (f.value.categoria && categoria?.id !== f.value.categoria) return false
    if (f.value.sub && p.subcategoriaId !== f.value.sub) return false
    if (f.value.tag && !p.tags.includes(f.value.tag)) return false
    if (f.value.marca && p.marca !== f.value.marca) return false
    if (f.value.cidade && dona?.cidade !== f.value.cidade) return false
    if (f.value.promocao && precoAntes(p) === null) return false
    if (f.value.novidades && !ehNovidade(p)) return false
    if (f.value.disponiveis && p.disponibilidade === 'indisponivel') return false
    // Sem preço público, o produto não entra em uma faixa de preço.
    if (min && (preco === null || preco < min)) return false
    if (max && (preco === null || preco > max)) return false
    const alvo = semAcento([p.nome, p.marca, p.descricao, ...p.tags, categoria?.nome, subcategoria(p.subcategoriaId)?.nome, dona?.nome].join(' '))
    return palavras.every(t => alvo.includes(t))
  })
  const porPreco = (sentido: 1 | -1) => (a: Produto, b: Produto) => {
    const [x, y] = [precoPublico(a), precoPublico(b)]
    if (x === null || y === null) return Number(x === null) - Number(y === null)
    return (x - y) * sentido
  }
  const ordens: Record<string, (a: Produto, b: Produto) => number> = {
    'menor-preco': porPreco(1), 'maior-preco': porPreco(-1),
    populares: (a, b) => b.metricas.visitas - a.metricas.visitas,
    recentes: (a, b) => a.criadoHaDias - b.criadoHaDias,
  }
  return ordens[f.value.ordem] ? [...lista].sort(ordens[f.value.ordem]) : lista
})
const subcategorias = computed(() => categoriasAtivas.value.find(c => c.id === f.value.categoria)?.subcategorias ?? [])
const quantos = computed(() => chaves.filter(c => !['q', 'ordem'].includes(c) && f.value[c]).length)
const filtrosAbertos = ref(false)

function salvarBusca() {
  const query = Object.fromEntries(chaves.filter(c => f.value[c]).map(c => [c, f.value[c]]))
  if (eu.value.buscas.some(b => JSON.stringify(b.query) === JSON.stringify(query))) return avisar('Essa busca já está salva')
  const nome = [f.value.q, subcategorias.value.find(s => s.id === f.value.sub)?.nome ?? categoriasAtivas.value.find(c => c.id === f.value.categoria)?.nome, f.value.marca, f.value.tag, loja(f.value.loja)?.nome, f.value.cidade].filter(Boolean).join(', ')
  eu.value.buscas.unshift({ nome: nome || 'Busca com filtros', query })
  avisar('Busca salva na sua conta')
}
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl">Produtos</h1>
    <CampoBusca :inicial="f.q" dica="Nome, marca, categoria ou loja" class="mt-4 max-w-2xl" />
    <FaixaCampanha v-for="c in campanhasDe('busca')" :key="c.id" :campanha="c" class="mt-6" />

    <div class="mt-6 grid gap-8 lg:grid-cols-[14rem_1fr]">
      <div>
        <button type="button" class="botao-leve w-full lg:hidden" :aria-expanded="filtrosAbertos" aria-controls="filtros" @click="filtrosAbertos = !filtrosAbertos">
          Filtros{{ quantos ? ` (${quantos})` : '' }}
        </button>
        <div id="filtros" class="mt-4 grid gap-4 sm:max-lg:grid-cols-2 lg:mt-0 lg:grid" :class="!filtrosAbertos && 'max-lg:hidden'">
          <label class="text-sm font-medium">Categoria
            <select class="campo mt-1" :value="f.categoria" @change="filtrar({ categoria: valor($event), sub: undefined })">
              <option value="">Todas</option>
              <option v-for="c in categoriasAtivas" :key="c.id" :value="c.id">{{ c.nome }}</option>
            </select>
          </label>
          <label v-if="subcategorias.length" class="text-sm font-medium">Subcategoria
            <select class="campo mt-1" :value="f.sub" @change="filtrar({ sub: valor($event) })">
              <option value="">Todas</option>
              <option v-for="s in subcategorias" :key="s.id" :value="s.id">{{ s.nome }}</option>
            </select>
          </label>
          <fieldset class="text-sm font-medium">
            <legend>Preço em reais</legend>
            <div class="mt-1 flex gap-2">
              <input class="campo" inputmode="decimal" placeholder="De" aria-label="Preço mínimo" :value="f.min" @change="filtrar({ min: valor($event) })">
              <input class="campo" inputmode="decimal" placeholder="Até" aria-label="Preço máximo" :value="f.max" @change="filtrar({ max: valor($event) })">
            </div>
          </fieldset>
          <label class="text-sm font-medium">Marca
            <select class="campo mt-1" :value="f.marca" @change="filtrar({ marca: valor($event) })">
              <option value="">Todas</option>
              <option v-for="m in marcas" :key="m">{{ m }}</option>
            </select>
          </label>
          <label class="text-sm font-medium">Cidade
            <select class="campo mt-1" :value="f.cidade" @change="filtrar({ cidade: valor($event) })">
              <option value="">Todas</option>
              <option v-for="c in cidades" :key="c">{{ c }}</option>
            </select>
          </label>
          <label class="text-sm font-medium">Loja
            <select class="campo mt-1" :value="f.loja" @change="filtrar({ loja: valor($event) })">
              <option value="">Todas</option>
              <option v-for="l in lojasVisiveis" :key="l.id" :value="l.id">{{ l.nome }}</option>
            </select>
          </label>
          <div>
            <label class="flex min-h-11 items-center gap-3"><input type="checkbox" class="size-4 accent-anil" :checked="!!f.promocao" @change="filtrar({ promocao: marcado($event) })"> Só em promoção</label>
            <label class="flex min-h-11 items-center gap-3"><input type="checkbox" class="size-4 accent-anil" :checked="!!f.novidades" @change="filtrar({ novidades: marcado($event) })"> Só novidades</label>
            <label class="flex min-h-11 items-center gap-3"><input type="checkbox" class="size-4 accent-anil" :checked="!!f.disponiveis" @change="filtrar({ disponiveis: marcado($event) })"> Esconder indisponíveis</label>
          </div>
        </div>
      </div>

      <div>
        <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3">
          <p aria-live="polite">{{ contar(resultado.length, 'produto', 'produtos') }}</p>
          <label class="flex items-center gap-2 text-sm font-medium">Ordenar
            <select class="campo" :value="f.ordem" @change="filtrar({ ordem: valor($event) })">
              <option value="">Relevância</option>
              <option value="recentes">Mais recentes</option>
              <option value="populares">Mais vistos</option>
              <option value="menor-preco">Menor preço</option>
              <option value="maior-preco">Maior preço</option>
            </select>
          </label>
        </div>
        <div v-if="quantos || f.q" class="mt-2 flex flex-wrap items-center gap-x-5 text-anil">
          <button v-if="f.tag" class="min-h-9 rounded border border-linha bg-white px-3 text-sm text-tinta" :aria-label="`Remover a tag ${f.tag}`" @click="filtrar({ tag: undefined })">{{ f.tag }} ×</button>
          <button class="min-h-11 underline underline-offset-4" @click="salvarBusca">Salvar busca</button>
          <NuxtLink to="/buscar" class="flex min-h-11 items-center underline underline-offset-4">Limpar</NuxtLink>
        </div>
        <div v-if="resultado.length" class="mt-4 grid grid-cols-2 gap-x-4 gap-y-8 md:grid-cols-3">
          <ProdutoCartao v-for="p in resultado" :key="p.id" :produto="p" />
        </div>
        <div v-else class="cartao mt-4 p-8">
          <h2 class="text-xl">Nenhuma peça com essa busca</h2>
          <p class="mt-1 text-nevoa">Tente uma palavra mais geral ou tire algum filtro.</p>
        </div>
      </div>
    </div>
  </div>
</template>
