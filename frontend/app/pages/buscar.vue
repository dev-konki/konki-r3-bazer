<script setup lang="ts">
useHead({ title: 'Buscar produtos' })
const { dados, loja, lojasVisiveis, produtosVisiveis, categoriaDe, subcategoria } = useDados()
const rota = useRoute()

const texto = (v: unknown) => typeof v === 'string' ? v : ''
const f = computed(() => ({
  q: texto(rota.query.q), loja: texto(rota.query.loja), categoria: texto(rota.query.categoria),
  sub: texto(rota.query.sub), tag: texto(rota.query.tag),
}))
function filtrar(mudanca: Record<string, string | undefined>) {
  return navigateTo({ path: '/buscar', query: { ...rota.query, ...mudanca } })
}
const valor = (e: Event) => (e.target as HTMLSelectElement).value || undefined

const semAcento = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()
const resultado = computed(() => produtosVisiveis.value.filter((p) => {
  const categoria = categoriaDe(p.subcategoriaId)
  if (f.value.loja && p.lojaId !== f.value.loja) return false
  if (f.value.categoria && categoria?.id !== f.value.categoria) return false
  if (f.value.sub && p.subcategoriaId !== f.value.sub) return false
  if (f.value.tag && !p.tags.includes(f.value.tag)) return false
  const alvo = semAcento([p.nome, ...p.tags, categoria?.nome, subcategoria(p.subcategoriaId)?.nome, loja(p.lojaId)?.nome].join(' '))
  return semAcento(f.value.q).split(/\s+/).every(t => alvo.includes(t))
}))
const subcategorias = computed(() => dados.value.categorias.find(c => c.id === f.value.categoria)?.subcategorias ?? [])
const temFiltro = computed(() => Object.values(f.value).some(Boolean))
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl">Buscar produtos</h1>
    <CampoBusca :inicial="f.q" class="mt-4 max-w-2xl" />

    <div class="mt-4 grid gap-3 sm:grid-cols-3">
      <label class="text-sm font-medium">Loja
        <select class="campo mt-1" :value="f.loja" @change="filtrar({ loja: valor($event) })">
          <option value="">Todas as lojas</option>
          <option v-for="l in lojasVisiveis" :key="l.id" :value="l.id">{{ l.nome }}</option>
        </select>
      </label>
      <label class="text-sm font-medium">Categoria
        <select class="campo mt-1" :value="f.categoria" @change="filtrar({ categoria: valor($event), sub: undefined })">
          <option value="">Todas</option>
          <option v-for="c in dados.categorias" :key="c.id" :value="c.id">{{ c.nome }}</option>
        </select>
      </label>
      <label class="text-sm font-medium">Subcategoria
        <select class="campo mt-1 disabled:opacity-60" :value="f.sub" :disabled="!subcategorias.length" @change="filtrar({ sub: valor($event) })">
          <option value="">{{ subcategorias.length ? 'Todas' : 'Escolha a categoria' }}</option>
          <option v-for="s in subcategorias" :key="s.id" :value="s.id">{{ s.nome }}</option>
        </select>
      </label>
    </div>

    <div class="mt-6 flex min-h-11 flex-wrap items-center gap-x-4 gap-y-2">
      <p aria-live="polite">{{ contar(resultado.length, 'produto encontrado', 'produtos encontrados') }}</p>
      <button v-if="f.tag" class="min-h-9 rounded border border-linha bg-white px-3 text-sm" :aria-label="`Remover a tag ${f.tag}`" @click="filtrar({ tag: undefined })">{{ f.tag }} ×</button>
      <NuxtLink v-if="temFiltro" to="/buscar" class="text-anil underline underline-offset-4">Limpar busca</NuxtLink>
    </div>

    <div v-if="resultado.length" class="mt-4 grid grid-cols-2 gap-x-4 gap-y-8 lg:grid-cols-4">
      <ProdutoCartao v-for="p in resultado" :key="p.id" :produto="p" />
    </div>
    <div v-else class="cartao mt-4 p-8">
      <h2 class="text-xl">Nenhuma peça com essa busca</h2>
      <p class="mt-1 text-nevoa">Tente uma palavra mais geral ou procure em todas as lojas.</p>
    </div>
  </div>
</template>
