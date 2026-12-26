<script setup lang="ts">
import { criarSkus, semMetricas } from '~/mocks/dados'

definePageMeta({ layout: 'painel' })
const loja = useLojaDoPainel()
const { dados, categoriasAtivas, categoriaDe, produtosDaLoja, limite, uso, temRecurso } = useDados()
const { publicar: publicarProduto, registrar, registrarMudancas } = useAcoes()
const { pode } = useAcesso()
const { avisar } = useAviso()
const rota = useRoute()

const novo = (rota.params as Record<string, string>).id === 'novo'
const original = produtosDaLoja(loja.id).find(p => p.id === (rota.params as Record<string, string>).id)
if (!novo && !original) throw createError({ statusCode: 404, message: 'Produto não encontrado', fatal: true })
useHead({ title: novo ? 'Cadastrar produto' : original?.nome })

const form = reactive({
  nome: original?.nome ?? '',
  descricao: original?.descricao ?? '',
  marca: original?.marca ?? '',
  referencia: original?.referencia ?? '',
  preco: escreverPreco(original?.precoCentavos ?? null),
  categoriaId: original ? categoriaDe(original.subcategoriaId)?.id ?? '' : '',
  subcategoriaId: original?.subcategoriaId ?? '',
  tags: original?.tags.join(', ') ?? '',
  disponibilidade: original?.disponibilidade ?? 'disponivel' as Disponibilidade,
  destaque: original?.destaque ?? false,
  lancamento: original?.lancamento ?? false,
  aceitaPromocao: original?.aceitaPromocao ?? true,
  aceitaCupom: original?.aceitaCupom ?? true,
  caracteristicas: (original?.caracteristicas ?? []).map(c => ({ ...c })),
  variacoes: (original?.variacoes ?? []).map(v => ({ nome: v.nome, valores: v.valores.join(', ') })),
  fotos: (original?.fotos ?? []).map(f => ({ ...f })),
})
const subcategorias = computed(() => categoriasAtivas.value.find(c => c.id === form.categoriaId)?.subcategorias ?? [])

const maxFotos = computed(() => limite(loja, 'imagens'))
function adicionarFotos(arquivos: File[]) {
  let espaco = (uso(loja).limiteArmazenamento - uso(loja).armazenamento) * 1024
  const cabem = arquivos.slice(0, Math.max(0, maxFotos.value - form.fotos.length)).filter(a => (espaco -= a.size / 1024) >= 0)
  form.fotos.push(...cabem.map(a => ({ id: novoId('f'), url: URL.createObjectURL(a), vista: 'frente' as const, tamanhoKb: Math.round(a.size / 1024) })))
  if (cabem.length < arquivos.length) avisar(`${contar(arquivos.length - cabem.length, 'foto não coube', 'fotos não couberam')} no limite do plano`)
}
function moverFoto(i: number, para: number) {
  form.fotos.splice(para, 0, ...form.fotos.splice(i, 1))
}

const variacoes = computed(() => form.variacoes.map(v => ({ nome: v.nome.trim(), valores: lerLista(v.valores) })).filter(v => v.nome && v.valores.length))
const opcoes = computed(() => variacoes.value.flatMap(v => v.valores))
const comSkus = computed(() => temRecurso(loja, 'skus'))
const combinacoes = computed(() => variacoes.value.reduce((n, v) => n * v.valores.length, variacoes.value.length ? 1 : 0))
const skus = ref<Sku[]>((original?.skus ?? []).map(s => ({ ...s, opcoes: [...s.opcoes] })))
watch(variacoes, (v) => { if (combinacoes.value <= 100) skus.value = criarSkus(form.referencia || 'REF', v, skus.value) })

const erroPreco = ref('')
function salvar(publicar: boolean) {
  const preco = lerPreco(form.preco)
  if (Number.isNaN(preco)) {
    erroPreco.value = 'Digite um valor como 89,90'
    return
  }
  erroPreco.value = ''
  if (combinacoes.value > 100) return avisar('São mais de 100 combinações. Reduza as opções ou separe em dois produtos.')
  const campos = {
    nome: form.nome.trim(), descricao: form.descricao.trim(), marca: form.marca.trim(), referencia: form.referencia.trim(),
    precoCentavos: preco, subcategoriaId: form.subcategoriaId, tags: lerLista(form.tags.toLowerCase()), disponibilidade: form.disponibilidade,
    destaque: form.destaque, lancamento: form.lancamento, aceitaPromocao: form.aceitaPromocao, aceitaCupom: form.aceitaCupom, caracteristicas: form.caracteristicas.filter(c => c.nome.trim() && c.valor.trim()),
    variacoes: variacoes.value, skus: skus.value, fotos: form.fotos,
  }
  let produto = original
  if (produto) {
    registrarMudancas(produto.nome, loja.id,
      { nome: produto.nome, descrição: produto.descricao, preço: produto.precoCentavos !== null && formatarPreco(produto.precoCentavos), marca: produto.marca, disponibilidade: produto.disponibilidade, 'aceita promoções': produto.aceitaPromocao ? 'sim' : 'não', 'aceita cupons': produto.aceitaCupom ? 'sim' : 'não' },
      { nome: campos.nome, descrição: campos.descricao, preço: preco !== null && formatarPreco(preco), marca: campos.marca, disponibilidade: campos.disponibilidade, 'aceita promoções': campos.aceitaPromocao ? 'sim' : 'não', 'aceita cupons': campos.aceitaCupom ? 'sim' : 'não' })
    Object.assign(produto, campos)
  }
  else {
    const id = novoId('p')
    dados.value.produtos.push({
      ...campos, id, lojaId: loja.id, slug: `${criarSlug(campos.nome)}-${id}`, peca: 'camiseta', cor: loja.cor, publicado: false, moderacao: 'aprovado',
      destaquePlataforma: false, ordem: Math.max(0, ...dados.value.produtos.map(p => p.ordem)) + 1, criadoHaDias: 0, metricas: semMetricas(),
    })
    produto = dados.value.produtos.at(-1)!
    registrar('Cadastrou o produto', campos.nome, { lojaId: loja.id })
  }
  if (!pode('produtos.publicar') || (publicar === produto.publicado && produto.moderacao !== 'reprovado')) avisar(novo ? 'Rascunho salvo' : 'Produto salvo')
  // Sem espaço na licença, o que foi digitado fica como rascunho.
  else publicarProduto(produto, publicar)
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
    <p v-if="original?.moderacao === 'reprovado'" class="mt-4 rounded-md bg-etiqueta px-4 py-3">A plataforma reprovou este produto. Corrija e publique de novo para outra análise.</p>

    <div class="mt-6 space-y-6">
      <section class="cartao p-5">
        <h2 class="text-lg">Fotos <span class="font-sans text-base font-normal text-nevoa">{{ form.fotos.length }} de {{ maxFotos }}</span></h2>
        <p class="text-sm text-nevoa">A primeira é a principal e aparece na vitrine.</p>
        <ul class="mt-3 flex flex-wrap gap-4">
          <li v-for="(f, i) in form.fotos" :key="f.id" class="w-32">
            <ProdutoFoto :produto="original ?? { nome: `Foto ${i + 1}`, peca: 'camiseta', cor: loja.cor, fotos: [] }" :foto="f" class="w-full rounded" />
            <select v-if="opcoes.length" v-model="f.opcao" class="campo mt-2 px-2 text-sm" :aria-label="`Variação da foto ${i + 1}`">
              <option :value="undefined">Todas</option>
              <option v-for="o in opcoes" :key="o">{{ o }}</option>
            </select>
            <div class="flex justify-between text-sm text-anil *:min-h-11 *:underline *:underline-offset-4">
              <button type="button" :disabled="i === 0" class="disabled:opacity-40" :aria-label="`Tornar a foto ${i + 1} principal`" @click="moverFoto(i, 0)">Principal</button>
              <button type="button" :disabled="i === 0" class="px-1 disabled:opacity-40" :aria-label="`Mover a foto ${i + 1} para antes`" @click="moverFoto(i, i - 1)">←</button>
              <button type="button" class="text-alerta" :aria-label="`Remover a foto ${i + 1}`" @click="form.fotos.splice(i, 1)">Tirar</button>
            </div>
          </li>
        </ul>
        <CampoImagem rotulo="Adicionar fotos" varias class="mt-3" @escolhidas="adicionarFotos" />
      </section>

      <section class="cartao grid gap-4 p-5 sm:grid-cols-2">
        <label class="font-medium sm:col-span-2">Nome <input v-model="form.nome" required class="campo mt-1"></label>
        <label class="font-medium">Marca <input v-model="form.marca" class="campo mt-1"></label>
        <label class="font-medium">Código de referência <input v-model="form.referencia" class="campo mt-1"></label>
        <label class="font-medium">Categoria
          <select v-model="form.categoriaId" required class="campo mt-1" @change="form.subcategoriaId = ''">
            <option value="" disabled>Escolha</option>
            <option v-for="c in categoriasAtivas" :key="c.id" :value="c.id">{{ c.nome }}</option>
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
        <label class="font-medium">Disponibilidade
          <select v-model="form.disponibilidade" class="campo mt-1"><option v-for="(nome, d) in nomesDisponibilidade" :key="d" :value="d">{{ nome }}</option></select>
        </label>
        <label class="font-medium sm:col-span-2">Descrição <textarea v-model="form.descricao" rows="4" class="campo mt-1" /></label>
        <label class="font-medium sm:col-span-2">Tags
          <input v-model="form.tags" class="campo mt-1" placeholder="verão, linho">
          <span class="mt-1 block text-sm font-normal text-nevoa">Separe por vírgula. Sugestões: {{ dados.tags.join(', ') }}.</span>
        </label>
        <label class="flex min-h-11 items-center gap-3"><input v-model="form.destaque" type="checkbox" class="size-4 accent-anil"> Destacar na página da loja</label>
        <label class="flex min-h-11 items-center gap-3"><input v-model="form.lancamento" type="checkbox" class="size-4 accent-anil"> Marcar como lançamento</label>
        <label class="flex items-start gap-3 py-2 sm:col-span-2"><input v-model="form.aceitaPromocao" type="checkbox" class="mt-1 size-4 accent-anil">
          <span>Aceita promoções <span class="block text-sm text-nevoa">Desmarque para manter sempre o preço normal, mesmo em promoções da loja toda ou da categoria.</span></span>
        </label>
        <label class="flex items-start gap-3 py-2 sm:col-span-2"><input v-model="form.aceitaCupom" type="checkbox" class="mt-1 size-4 accent-anil">
          <span>Aceita cupons <span class="block text-sm text-nevoa">Desmarque para recusar qualquer cupom neste produto.</span></span>
        </label>
      </section>

      <section class="cartao p-5">
        <h2 class="text-lg">Características</h2>
        <div v-for="(c, i) in form.caracteristicas" :key="i" class="mt-3 grid items-end gap-3 sm:grid-cols-[12rem_1fr_auto]">
          <label class="text-sm font-medium">Nome <input v-model="c.nome" class="campo mt-1" placeholder="Tecido"></label>
          <label class="text-sm font-medium">Valor <input v-model="c.valor" class="campo mt-1" placeholder="100% algodão"></label>
          <button type="button" class="botao-leve" @click="form.caracteristicas.splice(i, 1)">Remover</button>
        </div>
        <button type="button" class="botao-leve mt-4" @click="form.caracteristicas.push({ nome: '', valor: '' })">Adicionar característica</button>
      </section>

      <section class="cartao p-5">
        <h2 class="text-lg">Variações</h2>
        <p class="mt-1 text-sm text-nevoa">Opcional. O produto conta uma vez só no plano. Se preferir mostrar cada cor separada, cadastre outro produto.</p>
        <div v-for="(v, i) in form.variacoes" :key="i" class="mt-4 grid items-end gap-3 sm:grid-cols-[10rem_1fr_auto]">
          <label class="text-sm font-medium">Tipo <input v-model="v.nome" class="campo mt-1" placeholder="Cor"></label>
          <label class="text-sm font-medium">Opções <input v-model="v.valores" class="campo mt-1" placeholder="Azul, Preta"></label>
          <button type="button" class="botao-leve" @click="form.variacoes.splice(i, 1)">Remover</button>
        </div>
        <button type="button" class="botao-leve mt-4" @click="form.variacoes.push({ nome: '', valores: '' })">Adicionar variação</button>
        <template v-if="combinacoes">
          <p v-if="!comSkus" class="mt-4 text-sm">O plano da loja não inclui códigos por variação.</p>
          <p v-else-if="combinacoes > 100" class="mt-4 text-sm text-alerta">São {{ combinacoes }} combinações, e o máximo é 100.</p>
          <div v-else class="mt-5 max-h-96 overflow-auto">
            <table class="w-full text-left">
              <thead class="text-sm text-nevoa"><tr><th class="py-2 pr-4 font-medium">Combinação</th><th class="py-2 pr-4 font-medium">SKU</th><th class="py-2 text-right font-medium">Disponível</th></tr></thead>
              <tbody class="divide-y divide-linha">
                <tr v-for="s in skus" :key="s.opcoes.join('|')">
                  <th class="py-2 pr-4 font-medium">{{ s.opcoes.join(', ') }}</th>
                  <td class="py-2 pr-4"><input v-model="s.codigo" class="campo min-w-0 px-2 text-sm" :aria-label="`SKU de ${s.opcoes.join(', ')}`"></td>
                  <td class="px-2 py-2 text-right"><Interruptor v-model="s.disponivel" :rotulo="`${s.opcoes.join(', ')} disponível`" /></td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>
      </section>
    </div>

    <div class="mt-6 flex flex-wrap gap-3">
      <button v-if="pode('produtos.publicar')" value="publicar" class="botao">{{ original?.publicado ? 'Salvar' : 'Publicar' }}</button>
      <button v-if="pode('produtos.publicar') || !original?.publicado" value="rascunho" class="botao-leve">{{ original?.publicado ? 'Salvar e tirar da vitrine' : 'Salvar rascunho' }}</button>
      <button v-else class="botao">Salvar</button>
    </div>
  </form>
</template>
