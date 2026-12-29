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
  useFiltrosDaVitrine(),
  useFetch<ListaPublica>('/api/vitrine/produtos', { query: consulta }),
])

/** Um filtro novo volta à primeira página. */
const filtrar = (mudanca: Partial<Record<Chave, string>>) => navigateTo({ path: '/buscar', query: { ...rota.query, pagina: undefined, ...mudanca } })
const valor = (e: Event) => (e.target as HTMLInputElement).value.trim() || undefined
const naPagina = (n: number) => ({ query: { ...rota.query, pagina: n > 1 ? n : undefined } })
const paginas = computed(() => Math.max(1, Math.ceil((lista.value?.total ?? 0) / (lista.value?.porPagina ?? 1))))

const quantos = computed(() => chaves.filter(c => c !== 'q' && c !== 'ordem' && f.value[c]).length)
const filtrosAbertos = ref(false)
const ordens = { '': 'Mais recentes', 'menor-preco': 'Menor preço', 'maior-preco': 'Maior preço' }
const lojaEscolhida = computed(() => opcoes.value?.lojas.find(l => l.valor === f.value.loja)?.nome)
const secao = computed(() => opcoes.value?.secoes.find(s => s.categoria === f.value.categoria && (!f.value.sub || s.sub === f.value.sub)))
const titulo = computed(() => f.value.q ? `Resultados para "${f.value.q}"` : lojaEscolhida.value ? `Produtos de ${lojaEscolhida.value}` : secao.value ? f.value.sub ? secao.value.nome : secao.value.nomeCategoria : f.value.promocao === '1' ? 'Promoções' : 'Produtos')
const soPromocao = computed(() => quantos.value === 1 && f.value.promocao === '1' && !f.value.q)
useHead({ title: titulo })
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl break-words">{{ titulo }}</h1>
    <FaixaCampanha v-for="c in opcoes?.campanhas" :key="c.slug" :campanha="c" :para="`/campanhas/${c.slug}`" class="mt-6" />

    <div class="mt-4 grid gap-8 lg:mt-6 lg:grid-cols-[14rem_1fr]">
      <FiltrosBusca class="max-lg:hidden" :filtro="f" :opcoes="opcoes" @filtrar="filtrar" />

      <div class="min-w-0">
        <Alerta tipo="erro" v-if="error" role="alert">Não deu para buscar. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
        <template v-else-if="lista">
          <div class="mb-3 grid grid-cols-2 gap-3 lg:hidden">
            <button type="button" class="btn" @click="filtrosAbertos = true"><Icone nome="filtros" /> Filtros<span v-if="quantos" class="badge badge-neutral badge-sm">{{ quantos }}</span></button>
            <select class="select w-full" aria-label="Ordem" :value="f.ordem" @change="filtrar({ ordem: valor($event) })">
              <option v-for="(nome, o) in ordens" :key="o" :value="o">{{ nome }}</option>
            </select>
          </div>
          <div class="flex min-h-11 flex-wrap items-center gap-x-6">
            <p aria-live="polite">{{ contar(lista.total, 'produto', 'produtos') }}</p>
            <NuxtLink v-if="quantos || f.q" to="/buscar" class="flex min-h-11 items-center link link-primary">Limpar busca</NuxtLink>
            <label class="ml-auto flex items-center gap-2 text-sm max-lg:hidden">Ordem
              <select class="select" :value="f.ordem" @change="filtrar({ ordem: valor($event) })">
                <option v-for="(nome, o) in ordens" :key="o" :value="o">{{ nome }}</option>
              </select>
            </label>
          </div>
          <div v-if="lista.produtos.length" class="mt-4 grid grid-cols-2 gap-x-4 gap-y-8 md:grid-cols-3">
            <CartaoVitrine v-for="p in lista.produtos" :key="`${p.loja}/${p.slug}`" :produto="p" mostrar-loja />
          </div>
          <div v-else class="cartao mt-4 p-8">
            <h2 class="text-xl">{{ soPromocao ? 'Nenhuma peça em promoção agora' : 'Nenhuma peça com essa busca' }}</h2>
            <p v-if="soPromocao" class="mt-1 text-base-content/70">As lojas criam promoções a qualquer momento. <NuxtLink to="/buscar" class="link">Ver todos os produtos</NuxtLink></p>
            <p v-else class="mt-1 text-base-content/70">Tente uma palavra mais geral ou tire algum filtro.</p>
          </div>
          <nav v-if="paginas > 1" aria-label="Páginas" class="mt-10 flex flex-wrap items-center gap-4">
            <NuxtLink v-if="pagina > 1" :to="naPagina(pagina - 1)" rel="prev" class="btn">Anterior</NuxtLink>
            <span>Página {{ pagina }} de {{ paginas }}</span>
            <NuxtLink v-if="pagina < paginas" :to="naPagina(pagina + 1)" rel="next" class="btn">Próxima</NuxtLink>
          </nav>
        </template>
      </div>
    </div>
    <Janela v-model="filtrosAbertos" titulo="Filtros">
      <FiltrosBusca class="mt-3" :filtro="f" :opcoes="opcoes" @filtrar="filtrar" />
      <!-- Os filtros valem na hora; o botão só mostra o resultado. -->
      <button type="button" class="btn btn-primary sticky bottom-0 mt-5 w-full" @click="filtrosAbertos = false">Ver {{ contar(lista?.total ?? 0, 'produto', 'produtos') }}</button>
    </Janela>
  </div>
</template>
