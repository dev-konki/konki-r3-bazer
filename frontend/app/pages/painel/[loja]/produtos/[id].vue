<script setup lang="ts">
definePageMeta({ layout: 'painel' })
const { acesso, pode } = useAcesso()
const { avisar } = useAviso()
const api = useApi()
const loja = acesso.value!
const id = String((useRoute().params as Record<string, string>).id)
const novo = id === 'novo'
const caminho = `/lojas/${loja.id}/produtos`
const immediate = pode('produtos.editar')

const [{ data: original, error }, { data: categorias, error: semCategorias, refresh }, { data: tags }] = await Promise.all([
  useFetch<ProdutoGerido>(`/api${caminho}/${id}`, { immediate: immediate && !novo }),
  useFetch<Categoria[]>('/api/categorias', { immediate }),
  useFetch<string[]>(`/api/lojas/${loja.id}/tags`, { immediate, default: () => [] }),
])
if (error.value) {
  const sumiu = error.value.statusCode === 404
  throw createError({ statusCode: sumiu ? 404 : 502, message: sumiu ? 'Produto não encontrado' : 'Não deu para carregar o produto', fatal: true })
}
const o = original.value
useHead({ title: o?.nome ?? 'Cadastrar produto' })

const form = reactive({
  nome: o?.nome ?? '', descricao: o?.descricao ?? '', marca: o?.marca ?? '', referencia: o?.referencia ?? '',
  preco: escreverPreco(o?.precoCentavos ?? null),
  categoriaId: categorias.value?.find(c => c.subcategorias.some(s => s.id === o?.subcategoriaId))?.id ?? '',
  subcategoriaId: o?.subcategoriaId ?? '',
  disponivel: o?.disponivel ?? true,
  aceitaPromocao: o?.aceitaPromocao ?? true,
  aceitaCupom: o?.aceitaCupom ?? true,
  lancamento: o?.lancamento ?? false,
  tags: o?.tags.join(', ') ?? '',
  caracteristicas: (o?.caracteristicas ?? []).map(c => ({ ...c })),
  variacoes: (o?.variacoes ?? []).map(v => ({ nome: v.nome, valores: v.valores.join(', ') })),
})
/** A categoria desligada só aparece no produto que já é dela. */
const opcoes = computed(() => categorias.value?.filter(c => c.ativa || c.subcategorias.some(s => s.id === o?.subcategoriaId)) ?? [])
const subcategorias = computed(() => opcoes.value.find(c => c.id === form.categoriaId)?.subcategorias ?? [])

// Sugerir a tag que já existe evita "verao" ao lado de "verão".
const sugestoes = computed(() => {
  const partes = form.tags.split(',').map(criarSlug)
  const digitando = partes.at(-1)!
  const usadas = new Set(partes.slice(0, -1))
  const livres = tags.value.filter(t => !usadas.has(criarSlug(t)) && t !== form.tags.split(',').at(-1)!.trim())
  const parecidas = livres.filter(t => criarSlug(t).includes(digitando))
  // Com a última tag já completa, as próximas voltam a aparecer.
  return (parecidas.length ? parecidas : livres).slice(0, 12)
})
const campoTags = useTemplateRef('campoTags')
function usarTag(t: string) {
  const partes = form.tags.split(',').map(p => p.trim()).filter(Boolean)
  // Troca o que estava sendo digitado, se for o começo dela. Senão, acrescenta.
  if (partes.length && !/,\s*$/.test(form.tags) && criarSlug(t).includes(criarSlug(partes.at(-1)!))) partes.pop()
  form.tags = `${[...partes, t].join(', ')}, `
  campoTags.value?.focus()
}

const podePublicar = !!o && !o.retirado && (!o.publicado || o.podeRenovar) && pode('produtos.publicar')
const erroPreco = ref('')
const ocupado = ref(false)
async function salvar(publicar: boolean) {
  const precoCentavos = lerPreco(form.preco)
  erroPreco.value = Number.isNaN(precoCentavos) ? 'Digite um valor como 89,90' : ''
  if (erroPreco.value) return document.getElementById('preco')?.focus()
  const { preco, categoriaId, ...campos } = form
  const body: CamposProduto = {
    ...campos, precoCentavos, tags: lerLista(form.tags),
    variacoes: form.variacoes.map(v => ({ nome: v.nome, valores: lerLista(v.valores) })),
  }
  ocupado.value = true
  const r = await api<{ id: string } | null>(novo ? caminho : `${caminho}/${id}`, { method: novo ? 'POST' : 'PUT', body })
  const p = r !== undefined && publicar ? await api<ResultadoPublicacao>(`/lojas/${loja.id}/vitrine/publicar`, { method: 'POST', body: { ids: [id] } }) : null
  ocupado.value = false
  if (r === undefined || p === undefined) return
  if (p) {
    avisar(resumoPublicacao(p))
    // O que foi digitado já está salvo. Fica na página para adicionar a foto.
    if (p.semFoto) return
  }
  else avisar(novo ? 'Rascunho salvo. Agora adicione as fotos.' : 'Produto salvo')
  // As fotos precisam do produto já salvo. Voltar não deve abrir o cadastro de novo.
  await navigateTo(`/painel/${loja.slug}/produtos${r ? `/${r.id}` : ''}`, { replace: novo })
}
</script>

<template>
  <form @submit.prevent="salvar(($event as SubmitEvent).submitter?.getAttribute('value') === 'publicar')">
    <NuxtLink :to="`/painel/${loja.slug}/produtos`" class="link link-primary">Voltar aos produtos</NuxtLink>
    <h1 class="mt-3 text-2xl sm:text-3xl break-words">{{ o?.nome ?? 'Cadastrar produto' }}</h1>
    <p v-if="o" class="mt-1 text-base-content/70">{{ situacaoNaVitrine(o) }}.<template v-if="o.publicado"> O que você salvar aparece na hora.</template></p>
    <Alerta v-if="o?.retirado" class="mt-3">A moderação tirou este produto da vitrine. <NuxtLink :to="`/painel/${loja.slug}/moderacao`" class="link">Ver o motivo</NuxtLink></Alerta>

    <div class="mt-6 space-y-6">
      <EditorFotos v-if="o" :caminho="`${caminho}/${id}`" :iniciais="o.fotos" :maximo="8" primeira="principal" ajuda="A primeira é a principal e aparece na vitrine." :opcoes="[...new Set(o.variacoes.flatMap(v => v.valores))]" />
      <p v-else class="cartao p-5 text-base-content/70">As fotos entram depois de salvar o rascunho.</p>
      <section class="cartao grid gap-4 p-4 sm:p-5 sm:grid-cols-2">
        <label class="font-medium sm:col-span-2">Nome <input v-model="form.nome" required maxlength="120" class="input w-full mt-1"></label>
        <label class="font-medium">Marca (opcional) <input v-model="form.marca" maxlength="60" class="input w-full mt-1"></label>
        <label class="font-medium">Código de referência (opcional) <input v-model="form.referencia" maxlength="60" class="input w-full mt-1"></label>
        <Alerta tipo="erro" v-if="semCategorias" role="alert" class="sm:col-span-2">Não deu para carregar as categorias. <button type="button" class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
        <template v-else>
          <label class="font-medium">Categoria
            <select v-model="form.categoriaId" required class="select w-full mt-1" @change="form.subcategoriaId = ''">
              <option value="" disabled>Escolha</option>
              <option v-for="c in opcoes" :key="c.id" :value="c.id">{{ c.nome }}</option>
            </select>
          </label>
          <label class="font-medium">Subcategoria
            <select v-model="form.subcategoriaId" required :disabled="!subcategorias.length" class="select w-full mt-1 disabled:opacity-60">
              <option value="" disabled>Escolha</option>
              <option v-for="s in subcategorias" :key="s.id" :value="s.id">{{ s.nome }}</option>
            </select>
          </label>
        </template>
        <label class="font-medium">Preço em reais (opcional)
          <input id="preco" v-model="form.preco" inputmode="decimal" maxlength="15" class="input w-full mt-1" placeholder="89,90" aria-describedby="ajuda-preco" :aria-invalid="!!erroPreco">
          <span id="ajuda-preco" class="mt-1 block text-sm font-normal" :class="erroPreco ? 'text-error' : 'text-base-content/70'">{{ erroPreco || 'Deixe vazio para mostrar "Consulte"' }}</span>
        </label>
        <div class="divide-y divide-base-300 self-start rounded-field border border-base-300 px-4 sm:mt-7">
          <label class="flex min-h-12 items-center justify-between gap-3">Disponível na loja <input v-model="form.disponivel" type="checkbox" class="toggle toggle-primary"></label>
          <label class="flex min-h-12 items-center justify-between gap-3">Aceita promoções <input v-model="form.aceitaPromocao" type="checkbox" class="toggle toggle-primary"></label>
          <label class="flex min-h-12 items-center justify-between gap-3">Aceita cupons <input v-model="form.aceitaCupom" type="checkbox" class="toggle toggle-primary"></label>
          <label class="flex min-h-12 items-center justify-between gap-3">Mostrar como lançamento <input v-model="form.lancamento" type="checkbox" class="toggle toggle-primary"></label>
        </div>
        <label class="font-medium sm:col-span-2">Descrição (opcional) <textarea v-model="form.descricao" rows="4" maxlength="5000" class="textarea w-full mt-1" /></label>
        <div class="sm:col-span-2">
          <label class="font-medium">Tags (opcional)
            <input ref="campoTags" v-model="form.tags" class="input w-full mt-1" placeholder="verão, linho" autocomplete="off" aria-describedby="ajuda-tags">
          </label>
          <p id="ajuda-tags" class="mt-1 text-sm text-base-content/70">Separe por vírgula, até 10. "verao" e "Verão" contam como a mesma tag.</p>
          <ul v-if="sugestoes.length" aria-label="Tags sugeridas" class="mt-2 flex flex-wrap gap-2">
            <li v-for="t in sugestoes" :key="t"><button type="button" class="btn font-normal text-sm" @click="usarTag(t)">{{ t }}</button></li>
          </ul>
        </div>
      </section>

      <section class="cartao p-4 sm:p-5">
        <h2 class="text-lg">Características</h2>
        <p class="mt-1 text-sm text-base-content/70">Opcional.</p>
        <div v-for="(c, i) in form.caracteristicas" :key="i" class="mt-3 grid items-end gap-3 sm:grid-cols-[12rem_1fr_auto]">
          <label class="text-sm font-medium">Nome <input v-model="c.nome" maxlength="40" class="input w-full mt-1" placeholder="Tecido"></label>
          <label class="text-sm font-medium">Valor <input v-model="c.valor" maxlength="200" class="input w-full mt-1" placeholder="100% algodão"></label>
          <button type="button" class="btn" :aria-label="`Remover a característica ${c.nome || i + 1}`" @click="form.caracteristicas.splice(i, 1)">Remover</button>
        </div>
        <button v-if="form.caracteristicas.length < 20" type="button" class="btn mt-4" @click="form.caracteristicas.push({ nome: '', valor: '' })">Adicionar característica</button>
      </section>

      <section class="cartao p-4 sm:p-5">
        <h2 class="text-lg">Variações</h2>
        <p class="mt-1 text-sm text-base-content/70">Opcional. O produto conta uma vez só no plano. Se preferir mostrar cada cor separada, cadastre outro produto.</p>
        <div v-for="(v, i) in form.variacoes" :key="i" class="mt-4 grid items-end gap-3 sm:grid-cols-[10rem_1fr_auto]">
          <label class="text-sm font-medium">Tipo <input v-model="v.nome" maxlength="40" class="input w-full mt-1" placeholder="Cor"></label>
          <label class="text-sm font-medium">Opções, separadas por vírgula <input v-model="v.valores" class="input w-full mt-1" placeholder="Azul, Preta"></label>
          <button type="button" class="btn" :aria-label="`Remover a variação ${v.nome || i + 1}`" @click="form.variacoes.splice(i, 1)">Remover</button>
        </div>
        <button v-if="form.variacoes.length < 5" type="button" class="btn mt-4" @click="form.variacoes.push({ nome: '', valores: '' })">Adicionar variação</button>
      </section>
    </div>

    <BarraAcoes>
      <button :class="podePublicar ? 'btn' : 'btn btn-primary'" :disabled="ocupado">{{ o?.publicado ? 'Salvar' : 'Salvar rascunho' }}</button>
      <button v-if="podePublicar" value="publicar" class="btn btn-primary" :disabled="ocupado">{{ o?.podeRenovar ? 'Salvar e renovar' : 'Salvar e publicar' }}</button>
    </BarraAcoes>
  </form>
</template>
