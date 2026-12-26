<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Categorias e tags' })
const { dados } = useDados()
const { registrar } = useAcoes()
const { avisar } = useAviso()
const nova = ref('')
const novaTag = ref('')
const novasSubs = reactive<Record<string, string>>({})
const produtosEm = (id: string) => dados.value.produtos.filter(p => p.subcategoriaId === id).length
const usosDaTag = (t: string) => dados.value.produtos.filter(p => p.tags.includes(t)).length

function criarCategoria() {
  const nome = nova.value.trim()
  const id = criarSlug(nome)
  if (!id || dados.value.categorias.some(c => c.id === id)) return avisar('Já existe uma categoria com esse nome.')
  dados.value.categorias.push({ id, nome, ativa: true, subcategorias: [] })
  registrar('Criou a categoria', nome)
  nova.value = ''
}
function criarSubcategoria(c: Categoria) {
  const nome = (novasSubs[c.id] ?? '').trim()
  const id = `${c.id}-${criarSlug(nome)}`
  if (!criarSlug(nome) || c.subcategorias.some(s => criarSlug(s.nome) === criarSlug(nome))) return avisar('Já existe uma subcategoria com esse nome.')
  c.subcategorias.push({ id, nome })
  registrar('Criou a subcategoria', `${c.nome}, ${nome}`)
  novasSubs[c.id] = ''
}
function renomear(alvo: { nome: string }, e: Event) {
  const campo = e.target as HTMLInputElement
  const nome = campo.value.trim()
  if (!nome) { campo.value = alvo.nome; return }
  registrar('Renomeou', alvo.nome, { de: alvo.nome, para: nome })
  alvo.nome = nome
}
function excluirSub(c: Categoria, s: Subcategoria) {
  if (produtosEm(s.id)) return avisar('Mova os produtos para outra subcategoria antes de excluir.')
  c.subcategorias = c.subcategorias.filter(x => x.id !== s.id)
  registrar('Excluiu a subcategoria', `${c.nome}, ${s.nome}`)
}
function excluir(c: Categoria) {
  if (c.subcategorias.length) return avisar('Exclua as subcategorias antes.')
  dados.value.categorias = dados.value.categorias.filter(x => x.id !== c.id)
  registrar('Excluiu a categoria', c.nome)
}
function mover<T>(lista: T[], i: number, passo: number) {
  lista.splice(i + passo, 0, ...lista.splice(i, 1))
}
function moverSub(de: Categoria, s: Subcategoria, e: Event) {
  const para = dados.value.categorias.find(c => c.id === (e.target as HTMLSelectElement).value)!
  de.subcategorias = de.subcategorias.filter(x => x.id !== s.id)
  para.subcategorias.push(s)
  registrar('Moveu a subcategoria', s.nome, { de: de.nome, para: para.nome })
}
function criarTag() {
  const t = novaTag.value.trim().toLowerCase()
  if (!t || dados.value.tags.includes(t)) return avisar('Essa tag já existe.')
  dados.value.tags = [...dados.value.tags, t].sort((a, b) => a.localeCompare(b))
  novaTag.value = ''
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Categorias e tags</h1>
    <p class="mt-1 text-nevoa">As lojas escolhem uma subcategoria para cada produto. Uma categoria desligada some da vitrine, com os produtos dela.</p>
    <form class="mt-6 flex gap-2" @submit.prevent="criarCategoria">
      <input v-model="nova" required class="campo" placeholder="Nova categoria" aria-label="Nova categoria">
      <button class="botao">Criar</button>
    </form>
    <section v-for="(c, i) in dados.categorias" :key="c.id" class="cartao mt-4 p-5">
      <div class="flex items-center gap-4">
        <input class="campo font-titulo text-xl! font-semibold!" :value="c.nome" :aria-label="`Nome da categoria ${c.nome}`" @change="renomear(c, $event)">
        <Interruptor v-model="c.ativa" :rotulo="`Categoria ${c.nome} ativa`" />
      </div>
      <div class="flex gap-4 text-sm text-anil *:min-h-11 *:underline *:underline-offset-4">
        <button :disabled="i === 0" class="disabled:opacity-40" :aria-label="`Subir ${c.nome}`" @click="mover(dados.categorias, i, -1)">Subir</button>
        <button :disabled="i === dados.categorias.length - 1" class="disabled:opacity-40" :aria-label="`Descer ${c.nome}`" @click="mover(dados.categorias, i, 1)">Descer</button>
        <button class="text-alerta" :aria-label="`Excluir ${c.nome}`" @click="excluir(c)">Excluir</button>
      </div>
      <ul class="divide-y divide-linha border-y border-linha">
        <li v-for="s in c.subcategorias" :key="s.id" class="grid items-center gap-x-3 gap-y-2 py-2 sm:grid-cols-[1fr_6rem_10rem_auto]">
          <input class="campo" :value="s.nome" :aria-label="`Nome da subcategoria ${s.nome}`" @change="renomear(s, $event)">
          <span class="text-sm text-nevoa">{{ contar(produtosEm(s.id), 'produto', 'produtos') }}</span>
          <select class="campo" :value="c.id" :aria-label="`Categoria de ${s.nome}`" @change="moverSub(c, s, $event)"><option v-for="x in dados.categorias" :key="x.id" :value="x.id">Em {{ x.nome }}</option></select>
          <button class="min-h-11 justify-self-start text-sm text-alerta underline underline-offset-4" :aria-label="`Excluir ${s.nome}`" @click="excluirSub(c, s)">Excluir</button>
        </li>
      </ul>
      <form class="mt-3 flex gap-2" @submit.prevent="criarSubcategoria(c)">
        <input v-model="novasSubs[c.id]" required class="campo" placeholder="Nova subcategoria" :aria-label="`Nova subcategoria em ${c.nome}`">
        <button class="botao-leve">Adicionar</button>
      </form>
    </section>
    <section class="cartao mt-8 p-5">
      <h2 class="text-xl">Tags sugeridas</h2>
      <p class="text-sm text-nevoa">Aparecem como sugestão no cadastro de produtos. A loja ainda pode digitar outras.</p>
      <ul class="mt-3 flex flex-wrap gap-2">
        <li v-for="t in dados.tags" :key="t"><button class="min-h-11 rounded border border-linha px-3 hover:border-tinta" :aria-label="`Remover a tag ${t}`" @click="dados.tags = dados.tags.filter(x => x !== t)">{{ t }} <span class="text-sm text-nevoa">{{ usosDaTag(t) }}</span> ×</button></li>
      </ul>
      <form class="mt-4 flex gap-2" @submit.prevent="criarTag"><input v-model="novaTag" required class="campo" placeholder="Nova tag" aria-label="Nova tag"><button class="botao-leve">Adicionar</button></form>
    </section>
  </div>
</template>
