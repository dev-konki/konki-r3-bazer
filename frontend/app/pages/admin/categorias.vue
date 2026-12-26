<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Categorias e tags' })
const { avisar } = useAviso()
const api = useApi()
const caminho = '/admin/categorias'
const { data: categorias, error, refresh } = await useFetch<CategoriaGerida[]>(`/api${caminho}`)
type Sub = CategoriaGerida['subcategorias'][number]

const ocupado = ref(false)
/** Cada envio refaz a lista, para mudar os campos de volta depois de uma recusa. */
const versao = ref(0)
async function enviar(rota: string, method: 'POST' | 'PUT' | 'PATCH' | 'DELETE', body?: object) {
  ocupado.value = true
  const certo = await api(rota, { method, body }) !== undefined
  await refresh()
  versao.value++
  ocupado.value = false
  return certo
}
const rotaDe = (c: Categoria) => `${caminho}/${c.id}`
const rotaDaSub = (s: Sub) => `/admin/subcategorias/${s.id}`
const valor = (e: Event) => (e.target as HTMLInputElement | HTMLSelectElement).value

const nova = ref('')
const novasSubs = reactive<Record<string, string>>({})
async function criarCategoria() {
  if (await enviar(caminho, 'POST', { nome: nova.value })) nova.value = ''
}
async function criarSubcategoria(c: Categoria) {
  if (await enviar(`${rotaDe(c)}/subcategorias`, 'POST', { nome: novasSubs[c.id] })) novasSubs[c.id] = ''
}
function mover(i: number, passo: number) {
  const ids = categorias.value!.map(c => c.id)
  ids.splice(i + passo, 0, ...ids.splice(i, 1))
  return enviar(`${caminho}/ordem`, 'PUT', { ids })
}

const caminhoTags = '/admin/tags'
const { data: tags, error: semTags, refresh: refreshTags } = await useFetch<TagGerida[]>(`/api${caminhoTags}`)
const sugeridas = computed(() => tags.value?.filter(t => t.sugerida) ?? [])
const usadas = computed(() => tags.value?.filter(t => !t.sugerida) ?? [])
const novaTag = ref('')
async function enviarTag(rota: string, opcoes: { method: 'PUT' | 'DELETE', body?: { nome: string } }) {
  ocupado.value = true
  const certo = await api(rota, opcoes) !== undefined
  await refreshTags()
  ocupado.value = false
  return certo
}
const sugerir = (nome: string) => enviarTag(caminhoTags, { method: 'PUT', body: { nome } })
async function criarTag() {
  if (!await sugerir(novaTag.value)) return
  avisar('Tag sugerida às lojas')
  novaTag.value = ''
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Categorias e tags</h1>
    <p class="mt-1 text-nevoa">As lojas escolhem uma subcategoria para cada produto. Uma categoria desligada some da vitrine, com os produtos dela.</p>
    <p v-if="error" role="alert" class="cartao mt-6 p-8">Não deu para carregar as categorias. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <form v-else class="mt-6 flex gap-2" @submit.prevent="criarCategoria">
      <input v-model="nova" required maxlength="60" class="campo" placeholder="Nova categoria" aria-label="Nova categoria">
      <button class="botao" :disabled="ocupado">Criar</button>
    </form>
    <p v-if="categorias && !categorias.length" class="cartao mt-4 p-5 text-nevoa">Nenhuma categoria ainda. As lojas precisam delas para cadastrar produtos.</p>
    <section v-for="(c, i) in categorias" :key="`${c.id}-${versao}`" class="cartao mt-4 p-5">
      <div class="flex items-center gap-4">
        <input class="campo font-titulo text-xl! font-semibold!" :value="c.nome" maxlength="60" :disabled="ocupado" :aria-label="`Nome da categoria ${c.nome}`" @change="enviar(rotaDe(c), 'PATCH', { nome: valor($event) })">
        <Interruptor :model-value="c.ativa" :disabled="ocupado" :rotulo="`Categoria ${c.nome} ativa`" @update:model-value="enviar(rotaDe(c), 'PATCH', { ativa: $event })" />
      </div>
      <div class="flex gap-4 text-sm text-anil *:min-h-11 *:underline *:underline-offset-4">
        <button :disabled="ocupado || i === 0" class="disabled:opacity-40" :aria-label="`Subir ${c.nome}`" @click="mover(i, -1)">Subir</button>
        <button :disabled="ocupado || i === categorias!.length - 1" class="disabled:opacity-40" :aria-label="`Descer ${c.nome}`" @click="mover(i, 1)">Descer</button>
        <button class="text-alerta" :disabled="ocupado" :aria-label="`Excluir ${c.nome}`" @click="enviar(rotaDe(c), 'DELETE')">Excluir</button>
      </div>
      <ul class="divide-y divide-linha border-y border-linha">
        <li v-for="s in c.subcategorias" :key="s.id" class="grid items-center gap-x-3 gap-y-2 py-2 sm:grid-cols-[1fr_6rem_10rem_auto]">
          <input class="campo" :value="s.nome" maxlength="60" :disabled="ocupado" :aria-label="`Nome da subcategoria ${s.nome}`" @change="enviar(rotaDaSub(s), 'PATCH', { nome: valor($event) })">
          <span class="text-sm text-nevoa">{{ contar(s.produtos, 'produto', 'produtos') }}</span>
          <select class="campo" :value="c.id" :disabled="ocupado" :aria-label="`Categoria de ${s.nome}`" @change="enviar(rotaDaSub(s), 'PATCH', { categoriaId: valor($event) })"><option v-for="x in categorias" :key="x.id" :value="x.id">Em {{ x.nome }}</option></select>
          <button class="min-h-11 justify-self-start text-sm text-alerta underline underline-offset-4" :disabled="ocupado" :aria-label="`Excluir ${s.nome}`" @click="enviar(rotaDaSub(s), 'DELETE')">Excluir</button>
        </li>
      </ul>
      <form class="mt-3 flex gap-2" @submit.prevent="criarSubcategoria(c)">
        <input v-model="novasSubs[c.id]" required maxlength="60" class="campo" placeholder="Nova subcategoria" :aria-label="`Nova subcategoria em ${c.nome}`">
        <button class="botao-leve" :disabled="ocupado">Adicionar</button>
      </form>
    </section>
    <section class="cartao mt-8 p-5">
      <h2 class="text-xl">Tags sugeridas</h2>
      <p class="text-sm text-nevoa">Aparecem no cadastro de produtos. A loja ainda pode digitar outras. Para corrigir um acento, digite a tag de novo do jeito certo: os produtos que a usam mudam junto.</p>
      <p v-if="semTags" role="alert" class="mt-3">Não deu para carregar as tags. <button class="min-h-11 text-anil underline underline-offset-4" @click="refreshTags()">Tentar de novo</button></p>
      <template v-else>
        <form class="mt-4 flex gap-2" @submit.prevent="criarTag">
          <input v-model="novaTag" required maxlength="31" class="campo" placeholder="Nova tag" aria-label="Nova tag">
          <button class="botao-leve" :disabled="ocupado">Sugerir</button>
        </form>
        <ul v-if="sugeridas.length" class="mt-4 flex flex-wrap gap-2">
          <li v-for="t in sugeridas" :key="t.chave"><button class="min-h-11 rounded border border-linha px-3 hover:border-tinta" :disabled="ocupado" :aria-label="`Deixar de sugerir ${t.nome}`" @click="enviarTag(`${caminhoTags}/${t.chave}`, { method: 'DELETE' })">{{ t.nome }} <span class="text-sm text-nevoa">{{ t.produtos }}</span> ×</button></li>
        </ul>
        <p v-else class="mt-4 text-nevoa">Nenhuma tag sugerida ainda.</p>
        <template v-if="usadas.length">
          <h3 class="mt-6 font-semibold">Mais usadas pelas lojas</h3>
          <p class="text-sm text-nevoa">Escolha as que valem para todas.</p>
          <ul class="mt-3 flex flex-wrap gap-2">
            <li v-for="t in usadas" :key="t.chave"><button class="min-h-11 rounded border border-linha px-3 hover:border-tinta" :disabled="ocupado" :aria-label="`Sugerir ${t.nome}`" @click="sugerir(t.nome)">+ {{ t.nome }} <span class="text-sm text-nevoa">{{ t.produtos }}</span></button></li>
          </ul>
        </template>
      </template>
    </section>
  </div>
</template>
