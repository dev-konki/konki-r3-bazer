<script setup lang="ts">
/** A página de uma campanha ou coleção. Só as campanhas do site não têm loja. */
const props = defineProps<{ tipo: 'campanhas' | 'colecoes', slug: string, loja?: string }>()
const rota = useRoute()
const pagina = computed(() => Math.max(1, Math.trunc(Number(rota.query.pagina)) || 1))
const origem = props.loja ? `/api/vitrine/lojas/${encodeURIComponent(props.loja)}` : '/api/vitrine'
const { data, error, refresh } = await useFetch<PaginaDoGrupo>(`${origem}/${props.tipo}/${encodeURIComponent(props.slug)}`, { query: { pagina } })
if (!data.value) {
  const sumiu = error.value?.statusCode === 404
  throw createError({ statusCode: sumiu ? 404 : 502, message: sumiu ? 'Página não encontrada' : 'Não deu para carregar a página', fatal: true })
}
const c = computed(() => data.value!)
const paginas = computed(() => Math.max(1, Math.ceil(c.value.total / c.value.porPagina)))
const naPagina = (n: number) => ({ query: { ...rota.query, pagina: n > 1 ? n : undefined } })
const { origin } = useRequestURL()
const titulo = computed(() => [c.value.titulo, c.value.loja].filter(Boolean).join(', '))
useSeoMeta({
  title: titulo, description: () => c.value.texto, ogTitle: titulo, ogDescription: () => c.value.texto, ogType: 'website',
  ogImage: () => c.value.produtos[0]?.foto ? origin + urlImagem(c.value.produtos[0].foto, 900) : undefined,
})
</script>

<template>
  <div class="conteudo pt-8">
    <NuxtLink v-if="loja" :to="`/lojas/${loja}`" class="mb-2 flex min-h-11 w-fit items-center break-words text-anil underline underline-offset-4">{{ c.loja }}</NuxtLink>
    <h1 class="text-4xl font-bold break-words">{{ c.titulo }}</h1>
    <p v-if="c.texto" class="mt-2 max-w-prose text-lg break-words">{{ c.texto }}</p>
    <p v-if="c.fim" class="mt-1 text-sm text-nevoa">Até {{ formatarData(c.fim) }}</p>
    <BotaoCompartilhar :titulo="titulo" :caminho="rota.path" class="mt-4" />
    <p v-if="error" role="alert" class="mt-8">Não deu para carregar os produtos. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <div v-else-if="c.produtos.length" class="mt-8 grid grid-cols-2 gap-x-4 gap-y-8 lg:grid-cols-4">
      <CartaoVitrine v-for="p in c.produtos" :key="`${p.loja}/${p.slug}`" :produto="p" :mostrar-loja="!loja" />
    </div>
    <p v-else class="cartao mt-8 p-8 text-nevoa">Não há peças aqui no momento.</p>
    <nav v-if="paginas > 1" aria-label="Páginas" class="mt-10 flex flex-wrap items-center gap-4">
      <NuxtLink v-if="pagina > 1" :to="naPagina(pagina - 1)" rel="prev" class="botao-leve">Anterior</NuxtLink>
      <span>Página {{ pagina }} de {{ paginas }}</span>
      <NuxtLink v-if="pagina < paginas" :to="naPagina(pagina + 1)" rel="next" class="botao-leve">Próxima</NuxtLink>
    </nav>
  </div>
</template>
