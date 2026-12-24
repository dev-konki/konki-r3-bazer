<script setup lang="ts">
const rota = useRoute('lojas-slug')
const { dados, lojasVisiveis, produtosVisiveis } = useDados()
const loja = computed(() => lojasVisiveis.value.find(l => l.slug === rota.params.slug))
if (!loja.value) throw createError({ statusCode: 404, message: 'Loja não encontrada', fatal: true })
useHead({ title: () => loja.value?.nome })

const produtos = computed(() => produtosVisiveis.value.filter(p => p.lojaId === loja.value?.id))
const subcategorias = computed(() => dados.value.categorias
  .flatMap(c => c.subcategorias)
  .filter(s => produtos.value.some(p => p.subcategoriaId === s.id)))
const escolhida = ref('')
const mostrados = computed(() => produtos.value.filter(p => !escolhida.value || p.subcategoriaId === escolhida.value))
</script>

<template>
  <div v-if="loja">
    <section class="border-b border-linha" :style="{ backgroundColor: `color-mix(in oklab, ${loja.cor} 18%, white)` }">
      <div class="conteudo grid gap-6 py-10 md:grid-cols-[1fr_auto] md:items-end">
        <div>
          <h1 class="text-4xl font-bold sm:text-5xl">{{ loja.nome }}</h1>
          <p class="mt-3 max-w-xl text-lg">{{ loja.descricao }}</p>
          <p class="mt-3">{{ loja.endereco }}, {{ loja.cidade }}, {{ loja.uf }}</p>
        </div>
        <BotaoWhatsapp :loja="loja" />
      </div>
    </section>
    <div class="conteudo pt-8">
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
    </div>
  </div>
</template>
