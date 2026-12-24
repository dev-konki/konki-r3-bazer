<script setup lang="ts">
import { criarSlug } from '~/mocks/dados'

definePageMeta({ layout: 'painel' })
useHead({ title: 'Categorias' })
const { dados } = useDados()
const { avisar } = useAviso()
const nova = ref('')
const novasSubs = reactive<Record<string, string>>({})
const produtosEm = (id: string) => dados.value.produtos.filter(p => p.subcategoriaId === id).length

function criarCategoria() {
  const nome = nova.value.trim()
  const id = criarSlug(nome)
  if (!id || dados.value.categorias.some(c => c.id === id)) return avisar('Já existe uma categoria com esse nome.')
  dados.value.categorias.push({ id, nome, subcategorias: [] })
  nova.value = ''
}
function criarSubcategoria(c: Categoria) {
  const nome = (novasSubs[c.id] ?? '').trim()
  const id = `${c.id}-${criarSlug(nome)}`
  if (!criarSlug(nome) || c.subcategorias.some(s => criarSlug(s.nome) === criarSlug(nome))) return avisar('Já existe uma subcategoria com esse nome.')
  c.subcategorias.push({ id, nome })
  novasSubs[c.id] = ''
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Categorias</h1>
    <p class="mt-1 text-nevoa">As lojas escolhem uma subcategoria para cada produto.</p>
    <form class="mt-6 flex gap-2" @submit.prevent="criarCategoria">
      <input v-model="nova" required class="campo" placeholder="Nova categoria" aria-label="Nova categoria">
      <button class="botao">Criar</button>
    </form>
    <section v-for="c in dados.categorias" :key="c.id" class="cartao mt-4 p-5">
      <h2 class="text-xl">{{ c.nome }}</h2>
      <ul class="mt-2 divide-y divide-linha">
        <li v-for="s in c.subcategorias" :key="s.id" class="flex min-h-11 items-center justify-between gap-4">
          <span>{{ s.nome }}</span>
          <span class="text-sm text-nevoa">{{ contar(produtosEm(s.id), 'produto', 'produtos') }}</span>
        </li>
      </ul>
      <form class="mt-3 flex gap-2" @submit.prevent="criarSubcategoria(c)">
        <input v-model="novasSubs[c.id]" required class="campo" placeholder="Nova subcategoria" :aria-label="`Nova subcategoria em ${c.nome}`">
        <button class="botao-leve">Adicionar</button>
      </form>
    </section>
  </div>
</template>
