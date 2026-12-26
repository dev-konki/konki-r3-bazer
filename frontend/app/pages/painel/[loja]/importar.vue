<script setup lang="ts">
import { semMetricas } from '~/mocks/dados'

definePageMeta({ layout: 'painel' })
useHead({ title: 'Importar e exportar' })
const loja = useLojaDoPainel()
const { dados, produtosDaLoja, limite } = useDados()
const { registrar } = useAcoes()
const { avisar } = useAviso()
const colunas = ['referencia', 'nome', 'descricao', 'marca', 'subcategoria', 'preco', 'tags', 'disponibilidade']

interface Linha { numero: number, valores: Record<string, string>, erros: string[], existente?: Produto }
const linhas = ref<Linha[]>([])
const falha = ref('')
const boas = computed(() => linhas.value.filter(l => !l.erros.length))

function conferir(numero: number, valores: Record<string, string>, repetida: boolean): Linha {
  const erros: string[] = []
  const v = (c: string) => valores[c] ?? ''
  const existente = produtosDaLoja(loja.id).find(p => p.referencia && p.referencia === v('referencia'))
  if (!v('referencia')) erros.push('falta a referência')
  if (repetida) erros.push('referência repetida no arquivo')
  if (!v('nome')) erros.push('falta o nome')
  if (!dados.value.categorias.some(c => c.ativa && c.subcategorias.some(s => s.id === v('subcategoria')))) erros.push(`subcategoria "${v('subcategoria')}" não existe`)
  if (Number.isNaN(lerPreco(v('preco')))) erros.push(`preço "${v('preco')}" inválido`)
  if (v('disponibilidade') && !(v('disponibilidade') in nomesDisponibilidade)) erros.push(`disponibilidade "${v('disponibilidade')}" inválida`)
  return { numero, valores, erros, existente }
}
async function ler(e: Event) {
  const campo = e.target as HTMLInputElement
  const arquivo = campo.files?.[0]
  campo.value = ''
  linhas.value = []
  falha.value = ''
  if (!arquivo) return
  const [cabecalho, ...resto] = lerCsv(await arquivo.text())
  const faltam = ['referencia', 'nome', 'subcategoria'].filter(c => !cabecalho?.includes(c))
  if (faltam.length) falha.value = `O arquivo não tem as colunas: ${faltam.join(', ')}. Baixe o modelo e tente de novo.`
  else if (resto.length > limite(loja, 'importacao')) falha.value = `O arquivo tem ${resto.length} linhas, e o plano permite ${limite(loja, 'importacao')} por vez.`
  else {
    const vistas = new Set<string>()
    linhas.value = resto.map((r, i) => {
      const valores = Object.fromEntries(cabecalho!.map((c, n) => [c, r[n] ?? '']))
      const repetida = vistas.has(valores.referencia!)
      vistas.add(valores.referencia!)
      return conferir(i + 2, valores, repetida)
    })
  }
}
function importar() {
  let ordem = Math.max(0, ...dados.value.produtos.map(p => p.ordem))
  for (const { valores, existente } of boas.value) {
    // Coluna ausente no arquivo não apaga o que já existe.
    const v = (c: string, atual: string) => c in valores ? valores[c]! : atual
    const campos = {
      nome: valores.nome!, subcategoriaId: valores.subcategoria!, descricao: v('descricao', existente?.descricao ?? ''), marca: v('marca', existente?.marca ?? ''),
      precoCentavos: 'preco' in valores ? lerPreco(valores.preco!) : existente?.precoCentavos ?? null,
      tags: 'tags' in valores ? lerLista(valores.tags!.toLowerCase()) : existente?.tags ?? [],
      disponibilidade: (valores.disponibilidade || existente?.disponibilidade || 'disponivel') as Disponibilidade,
    }
    if (existente) Object.assign(existente, campos)
    else {
      const id = novoId('p')
      dados.value.produtos.push({
        ...campos, id, lojaId: loja.id, referencia: valores.referencia!, slug: `${criarSlug(campos.nome)}-${id}`, caracteristicas: [], variacoes: [], skus: [], fotos: [],
        publicado: false, moderacao: 'aprovado', destaque: false, destaquePlataforma: false, lancamento: false, aceitaPromocao: true, aceitaCupom: true, ordem: ++ordem, criadoHaDias: 0, metricas: semMetricas(), peca: 'camiseta', cor: loja.cor,
      })
    }
  }
  registrar('Importou produtos', contar(boas.value.length, 'linha', 'linhas'), { lojaId: loja.id })
  avisar(`${contar(boas.value.length, 'produto importado', 'produtos importados')}. Os novos entram como rascunho.`)
  linhas.value = []
}
function exportar() {
  baixar(`catalogo-${loja.slug}.csv`, escreverCsv([colunas, ...produtosDaLoja(loja.id).map(p =>
    [p.referencia, p.nome, p.descricao, p.marca, p.subcategoriaId, escreverPreco(p.precoCentavos), p.tags.join(', '), p.disponibilidade])]))
}
function modelo() {
  baixar('modelo-produtos.csv', escreverCsv([colunas, ['REF001', 'Camiseta lisa', 'Malha de algodão', 'Minha marca', 'camisetas', '59,90', 'algodão, básico', 'disponivel']]))
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Importar e exportar</h1>
    <section class="cartao mt-6 p-5">
      <h2 class="text-xl">Importar produtos</h2>
      <p class="mt-1">Uma referência que já existe atualiza o produto. As outras viram rascunhos. No Excel, use "Salvar como CSV UTF-8".</p>
      <div class="mt-4 flex flex-wrap gap-3">
        <label class="botao focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-anil">Escolher arquivo CSV<input type="file" accept=".csv,text/csv" class="sr-only" @change="ler"></label>
        <button class="botao-leve" @click="modelo">Baixar modelo</button>
      </div>
      <p class="mt-2 text-sm text-nevoa">Até {{ contar(limite(loja, 'importacao'), 'linha', 'linhas') }} por vez.</p>
      <p v-if="falha" role="alert" class="mt-3 text-alerta">{{ falha }}</p>
      <template v-if="linhas.length">
        <p class="mt-5 font-medium" role="status">{{ contar(boas.length, 'linha pronta', 'linhas prontas') }}, {{ linhas.length - boas.length }} com erro</p>
        <ul class="mt-2 max-h-96 divide-y divide-linha overflow-y-auto border-y border-linha">
          <li v-for="l in linhas" :key="l.numero" class="py-2">
            <span class="text-nevoa">Linha {{ l.numero }}:</span> {{ l.valores.nome || 'sem nome' }}
            <span v-if="l.erros.length" class="block text-sm text-alerta">{{ l.erros.join('; ') }}</span>
            <span v-else class="block text-sm text-nevoa">{{ l.existente ? 'Atualiza o produto existente' : 'Produto novo' }}</span>
          </li>
        </ul>
        <button class="botao mt-4" :disabled="!boas.length" @click="importar">Importar {{ contar(boas.length, 'linha', 'linhas') }}</button>
      </template>
      <details class="mt-4">
        <summary class="flex min-h-11 items-center text-anil underline underline-offset-4">Códigos de subcategoria</summary>
        <ul class="text-sm sm:columns-2"><template v-for="c in dados.categorias" :key="c.id"><li v-for="s in c.subcategorias" :key="s.id" class="py-1"><code>{{ s.id }}</code>: {{ c.nome }}, {{ s.nome }}</li></template></ul>
      </details>
    </section>
    <section class="cartao mt-6 p-5">
      <h2 class="text-xl">Exportar catálogo</h2>
      <p class="mt-1">Baixa todos os produtos. Edite o arquivo e importe de volta para atualizar em massa.</p>
      <button class="botao-leve mt-4" @click="exportar">Baixar CSV</button>
    </section>
  </div>
</template>
