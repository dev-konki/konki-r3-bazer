<script setup lang="ts">
const rota = useRoute('lojas-slug-produto')
const { lojasVisiveis, produtosVisiveis, categoriaDe, subcategoria } = useDados()
const loja = computed(() => lojasVisiveis.value.find(l => l.slug === rota.params.slug))
const produto = computed(() => produtosVisiveis.value.find(p => p.lojaId === loja.value?.id && p.slug === rota.params.produto))
if (!produto.value) throw createError({ statusCode: 404, message: 'Produto não encontrado', fatal: true })
useHead({ title: () => produto.value?.nome })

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
      <ProdutoFoto :produto="produto" class="rounded-lg" />
      <div>
        <h1 class="text-3xl sm:text-4xl">{{ produto.nome }}</h1>
        <EtiquetaPreco :centavos="produto.precoCentavos" class="mt-4 text-xl!" />
        <p class="mt-5 max-w-prose">{{ produto.descricao }}</p>
        <dl class="mt-6 space-y-4">
          <div v-for="v in produto.variacoes" :key="v.nome">
            <dt class="text-sm font-medium">{{ v.nome }}</dt>
            <dd class="mt-1.5 flex flex-wrap gap-2">
              <span v-for="o in v.valores" :key="o" class="rounded border border-linha bg-white px-3 py-1.5">{{ o }}</span>
            </dd>
          </div>
        </dl>
        <BotaoWhatsapp :loja="loja" :produto="produto" class="mt-8 w-full sm:w-auto" />
        <NuxtLink :to="`/lojas/${loja.slug}`" class="mt-8 flex items-center gap-4 border-t border-linha pt-6">
          <LojaMarca :loja="loja" />
          <span><span class="block font-medium underline underline-offset-4">{{ loja.nome }}</span>
            <span class="text-sm text-nevoa">{{ loja.endereco }}, {{ loja.cidade }}</span></span>
        </NuxtLink>
        <ul v-if="produto.tags.length" aria-label="Tags" class="mt-6 flex flex-wrap gap-x-4">
          <li v-for="t in produto.tags" :key="t">
            <NuxtLink :to="{ path: '/buscar', query: { tag: t } }" class="flex min-h-9 items-center text-sm text-anil underline underline-offset-4">{{ t }}</NuxtLink>
          </li>
        </ul>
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
