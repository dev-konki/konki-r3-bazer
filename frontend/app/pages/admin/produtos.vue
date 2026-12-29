<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Produtos' })
const { dados, loja, subcategoria } = useDados()
const { moderar, excluirProduto } = useAcoes()
const { avisar } = useAviso()
const busca = ref('')
const lojaId = ref('')
const mostrar = ref('')
const denunciado = (id: string) => dados.value.denuncias.some(d => d.tipo === 'produto' && d.alvoId === id && d.situacao === 'aberta')
const chave = (p: Produto) => `${p.lojaId} ${criarSlug(p.nome.replace(/\(cópia\)/, ''))}`
const repetidas = computed(() => {
  const n = new Map<string, number>()
  for (const p of dados.value.produtos) n.set(chave(p), (n.get(chave(p)) ?? 0) + 1)
  return n
})
const duplicado = (p: Produto) => repetidas.value.get(chave(p))! > 1
const produtos = computed(() => dados.value.produtos.filter((p) => {
  if (lojaId.value && p.lojaId !== lojaId.value) return false
  if (!semAcento(`${p.nome} ${p.marca} ${p.referencia}`).includes(semAcento(busca.value.trim()))) return false
  if (mostrar.value === 'denunciados') return denunciado(p.id)
  if (mostrar.value === 'duplicados') return duplicado(p)
  return !mostrar.value || p.moderacao === mostrar.value
}))
const removendo = ref<Produto>()
const confirmar = computed({ get: () => !!removendo.value, set: (v) => { if (!v) removendo.value = undefined } })
function remover() {
  excluirProduto(removendo.value!)
  removendo.value = undefined
  avisar('Produto removido')
}
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Produtos</h1>
    <div class="mt-6 grid gap-3 sm:grid-cols-[1fr_12rem_12rem]">
      <input v-model="busca" type="search" class="input w-full" placeholder="Nome, marca ou referência" aria-label="Buscar produtos">
      <select v-model="lojaId" class="select w-full" aria-label="Loja"><option value="">Todas as lojas</option><option v-for="l in dados.lojas" :key="l.id" :value="l.id">{{ l.nome }}</option></select>
      <select v-model="mostrar" class="select w-full" aria-label="Mostrar"><option value="">Todos</option><option value="pendente">Aguardando análise</option><option value="reprovado">Reprovados</option><option value="denunciados">Denunciados</option><option value="duplicados">Possíveis duplicados</option></select>
    </div>
    <p class="mt-4" aria-live="polite">{{ contar(produtos.length, 'produto', 'produtos') }}</p>
    <ul class="cartao mt-2 divide-y divide-base-300">
      <li v-for="p in produtos" :key="p.id" class="flex flex-wrap items-center gap-4 p-4">
        <ProdutoFoto :produto="p" class="w-14 shrink-0 rounded" />
        <div class="min-w-48 flex-1">
          <p class="font-medium">{{ p.nome }}</p>
          <p class="text-sm text-base-content/70">{{ loja(p.lojaId)?.nome }} · {{ subcategoria(p.subcategoriaId)?.nome }} · {{ p.publicado ? 'Publicado' : 'Rascunho' }}</p>
          <p class="text-sm font-medium text-error">{{ [p.moderacao === 'pendente' && 'Aguardando análise', p.moderacao === 'reprovado' && 'Reprovado', denunciado(p.id) && 'Denunciado', duplicado(p) && 'Possível duplicado'].filter(Boolean).join(', ') }}</p>
        </div>
        <div class="flex gap-4 text-sm text-primary *:min-h-11 *:underline *:underline-offset-4">
          <button v-if="p.moderacao !== 'aprovado'" :aria-label="`Aprovar ${p.nome}`" @click="moderar(p, 'aprovado')">Aprovar</button>
          <button v-if="p.moderacao !== 'reprovado'" :aria-label="`Reprovar ${p.nome}`" @click="moderar(p, 'reprovado')">Reprovar</button>
          <button class="text-error" :aria-label="`Remover ${p.nome}`" @click="removendo = p">Remover</button>
        </div>
      </li>
    </ul>
    <Janela v-model="confirmar" :titulo="`Remover ${removendo?.nome}?`">
      <p class="mt-3">O produto é apagado também para a loja. Reprovar tira da vitrine e deixa a loja corrigir.</p>
      <div class="mt-5 flex gap-3"><button class="btn btn-error" @click="remover">Remover</button><button class="btn" @click="confirmar = false">Cancelar</button></div>
    </Janela>
  </div>
</template>
