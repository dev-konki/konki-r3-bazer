<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Produtos' })
const loja = useLojaDoPainel()
const { produtosDaLoja, subcategoria, uso } = useDados()
const { avisar } = useAviso()

const busca = ref('')
const filtro = ref<'todos' | 'publicados' | 'rascunhos'>('todos')
const produtos = computed(() => produtosDaLoja(loja.id).filter(p =>
  p.nome.toLowerCase().includes(busca.value.trim().toLowerCase())
  && (filtro.value === 'todos' || p.publicado === (filtro.value === 'publicados'))))
const cheio = computed(() => uso(loja).publicados >= uso(loja).limiteProdutos)

function publicar(p: Produto, valor: boolean) {
  if (valor && cheio.value) return avisar('Limite de produtos publicados atingido. Despublique um ou mude de licença.')
  p.publicado = valor
  avisar(valor ? 'Produto publicado' : 'Produto fora da vitrine')
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Produtos</h1>
      <NuxtLink :to="`/painel/${loja.id}/produtos/novo`" class="botao">Cadastrar produto</NuxtLink>
    </div>
    <div class="cartao mt-6 p-5">
      <MedidorUso rotulo="Produtos publicados" :usado="uso(loja).publicados" :limite="uso(loja).limiteProdutos" />
      <p v-if="cheio" class="mt-3 text-sm">Você chegou ao limite da licença. Ainda dá para cadastrar rascunhos.</p>
    </div>
    <div class="mt-6 grid gap-3 sm:grid-cols-[1fr_12rem]">
      <input v-model="busca" type="search" class="campo" placeholder="Buscar pelo nome" aria-label="Buscar pelo nome">
      <select v-model="filtro" class="campo" aria-label="Mostrar">
        <option value="todos">Todos</option>
        <option value="publicados">Publicados</option>
        <option value="rascunhos">Rascunhos</option>
      </select>
    </div>
    <ul v-if="produtos.length" class="cartao mt-4 divide-y divide-linha">
      <li v-for="p in produtos" :key="p.id" class="flex items-center gap-4 p-4">
        <ProdutoFoto :produto="p" class="w-14 shrink-0 rounded" />
        <div class="min-w-0 flex-1">
          <NuxtLink :to="`/painel/${loja.id}/produtos/${p.id}`" class="font-medium underline underline-offset-4">{{ p.nome }}</NuxtLink>
          <p class="text-sm text-nevoa">{{ subcategoria(p.subcategoriaId)?.nome }} · {{ p.precoCentavos === null ? 'Preço sob consulta' : formatarPreco(p.precoCentavos) }}</p>
        </div>
        <span class="hidden text-sm sm:inline">{{ p.publicado ? 'Publicado' : 'Rascunho' }}</span>
        <Interruptor :model-value="p.publicado" :rotulo="`Publicar ${p.nome}`" @update:model-value="publicar(p, $event)" />
      </li>
    </ul>
    <p v-else class="cartao mt-4 p-8 text-nevoa">Nenhum produto encontrado.</p>
  </div>
</template>
