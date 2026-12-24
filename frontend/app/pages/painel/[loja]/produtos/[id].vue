<script setup lang="ts">
import { criarSlug } from '~/mocks/dados'

definePageMeta({ layout: 'painel' })
const loja = useLojaDoPainel()
const { dados, categoriaDe, produtosDaLoja, uso } = useDados()
const { avisar } = useAviso()
const rota = useRoute()

const novo = rota.params.id === 'novo'
const original = produtosDaLoja(loja.id).find(p => p.id === rota.params.id)
if (!novo && !original) throw createError({ statusCode: 404, message: 'Produto não encontrado', fatal: true })
useHead({ title: novo ? 'Cadastrar produto' : original?.nome })

const form = reactive({
  nome: original?.nome ?? '',
  descricao: original?.descricao ?? '',
  preco: original?.precoCentavos != null ? (original.precoCentavos / 100).toFixed(2).replace('.', ',') : '',
  categoriaId: original ? categoriaDe(original.subcategoriaId)?.id ?? '' : '',
  subcategoriaId: original?.subcategoriaId ?? '',
  tags: original?.tags.join(', ') ?? '',
  variacoes: (original?.variacoes ?? []).map(v => ({ nome: v.nome, valores: v.valores.join(', ') })),
})
const subcategorias = computed(() => dados.value.categorias.find(c => c.id === form.categoriaId)?.subcategorias ?? [])

const fotos = ref<string[]>([])
function escolherFotos(e: Event) {
  const arquivos = [...((e.target as HTMLInputElement).files ?? [])]
  fotos.value.push(...arquivos.map(a => URL.createObjectURL(a)))
}
onBeforeUnmount(() => fotos.value.forEach(u => URL.revokeObjectURL(u)))

const lista = (s: string) => [...new Set(s.split(',').map(t => t.trim()).filter(Boolean))]
const erroPreco = ref('')
function salvar(publicar: boolean) {
  const limpo = form.preco.trim().replace(/\./g, '').replace(',', '.')
  const preco = limpo === '' ? null : Math.round(Number(limpo) * 100)
  if (preco !== null && (Number.isNaN(preco) || preco < 0)) {
    erroPreco.value = 'Digite um valor como 89,90'
    return
  }
  erroPreco.value = ''
  if (publicar && !original?.publicado && uso(loja).publicados >= uso(loja).limiteProdutos)
    return avisar('Limite de produtos publicados atingido. Salve como rascunho.')

  const campos = {
    nome: form.nome.trim(), descricao: form.descricao.trim(), precoCentavos: preco, subcategoriaId: form.subcategoriaId,
    tags: lista(form.tags.toLowerCase()),
    variacoes: form.variacoes.map(v => ({ nome: v.nome.trim(), valores: lista(v.valores) })).filter(v => v.nome && v.valores.length),
    publicado: publicar,
  }
  if (original) Object.assign(original, campos)
  else {
    const id = `p${dados.value.produtos.length + 1}`
    dados.value.produtos.push({ ...campos, id, lojaId: loja.id, slug: `${criarSlug(campos.nome)}-${id}`, peca: 'camiseta', cor: loja.cor })
  }
  avisar(publicar ? 'Produto publicado' : 'Rascunho salvo')
  return navigateTo(`/painel/${loja.id}/produtos`)
}
function enviar(e: Event) {
  const botao = (e as SubmitEvent).submitter as HTMLButtonElement | null
  return salvar(botao?.value !== 'rascunho')
}
</script>

<template>
  <form @submit.prevent="enviar">
    <NuxtLink :to="`/painel/${loja.id}/produtos`" class="text-anil underline underline-offset-4">Voltar aos produtos</NuxtLink>
    <h1 class="mt-3 text-3xl">{{ novo ? 'Cadastrar produto' : original?.nome }}</h1>

    <div class="mt-6 space-y-6">
      <section class="cartao p-5">
        <h2 class="text-lg">Fotos</h2>
        <div class="mt-3 flex flex-wrap gap-3">
          <ProdutoFoto v-if="original && !fotos.length" :produto="original" class="w-28 rounded" />
          <img v-for="(f, i) in fotos" :key="f" :src="f" :alt="`Foto ${i + 1}`" class="aspect-4/5 w-28 rounded object-cover">
          <label class="grid aspect-4/5 w-28 place-items-center rounded border-2 border-dashed border-nevoa p-2 text-center text-sm focus-within:outline-2 focus-within:outline-anil hover:border-tinta">
            Adicionar fotos
            <input type="file" accept="image/*" multiple class="sr-only" @change="escolherFotos">
          </label>
        </div>
        <p class="mt-3 text-sm text-nevoa">A primeira foto aparece na vitrine.</p>
      </section>

      <section class="cartao grid gap-4 p-5 sm:grid-cols-2">
        <label class="font-medium sm:col-span-2">Nome
          <input v-model="form.nome" required class="campo mt-1">
        </label>
        <label class="font-medium">Categoria
          <select v-model="form.categoriaId" required class="campo mt-1" @change="form.subcategoriaId = ''">
            <option value="" disabled>Escolha</option>
            <option v-for="c in dados.categorias" :key="c.id" :value="c.id">{{ c.nome }}</option>
          </select>
        </label>
        <label class="font-medium">Subcategoria
          <select v-model="form.subcategoriaId" required :disabled="!subcategorias.length" class="campo mt-1 disabled:opacity-60">
            <option value="" disabled>Escolha</option>
            <option v-for="s in subcategorias" :key="s.id" :value="s.id">{{ s.nome }}</option>
          </select>
        </label>
        <label class="font-medium">Preço em reais
          <input v-model="form.preco" inputmode="decimal" class="campo mt-1" placeholder="89,90" aria-describedby="ajuda-preco">
          <span id="ajuda-preco" class="mt-1 block text-sm font-normal" :class="erroPreco ? 'text-alerta' : 'text-nevoa'">{{ erroPreco || 'Deixe vazio para mostrar "Consulte"' }}</span>
        </label>
        <label class="font-medium">Tags
          <input v-model="form.tags" class="campo mt-1" placeholder="verão, linho">
          <span class="mt-1 block text-sm font-normal text-nevoa">Separe por vírgula. Ajudam na busca.</span>
        </label>
        <label class="font-medium sm:col-span-2">Descrição
          <textarea v-model="form.descricao" rows="4" class="campo mt-1" />
        </label>
      </section>

      <section class="cartao p-5">
        <h2 class="text-lg">Variações</h2>
        <p class="mt-1 text-sm text-nevoa">Opcional. O produto conta uma vez só na licença. Se preferir mostrar cada cor separada, cadastre outro produto.</p>
        <div v-for="(v, i) in form.variacoes" :key="i" class="mt-4 grid items-end gap-3 sm:grid-cols-[10rem_1fr_auto]">
          <label class="text-sm font-medium">Tipo <input v-model="v.nome" class="campo mt-1" placeholder="Cor"></label>
          <label class="text-sm font-medium">Opções <input v-model="v.valores" class="campo mt-1" placeholder="Azul, Preta"></label>
          <button type="button" class="botao-leve" @click="form.variacoes.splice(i, 1)">Remover</button>
        </div>
        <button type="button" class="botao-leve mt-4" @click="form.variacoes.push({ nome: '', valores: '' })">Adicionar variação</button>
      </section>
    </div>

    <div class="mt-6 flex flex-wrap gap-3">
      <button value="publicar" class="botao">{{ original?.publicado ? 'Salvar' : 'Publicar' }}</button>
      <button value="rascunho" class="botao-leve">{{ original?.publicado ? 'Tirar da vitrine' : 'Salvar rascunho' }}</button>
    </div>
  </form>
</template>
