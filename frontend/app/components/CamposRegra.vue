<script setup lang="ts">
/** Quanto se desconta, onde e quando: a parte comum de promoções e cupons. */
const props = defineProps<{
  para: 'promocao' | 'cupom'
  /** Sem ela, é da plataforma: vale para as categorias do site, e não para produtos. */
  lojaId?: string
  inicial?: CamposRegra & { escolhidos: ProdutoDoDesconto[] }
  dias: number
}>()
const r = props.inicial
const hoje = hojeNoBrasil()
const form = reactive({
  tipo: r?.tipo ?? 'percentual' as const, alcance: r?.alcance ?? 'loja' as const,
  categorias: [...r?.categorias ?? []], subcategorias: [...r?.subcategorias ?? []],
  inicio: r?.inicio ?? hoje, fim: r?.fim ?? maisDias(hoje, props.dias),
})
const quanto = ref(!r ? '' : r.tipo === 'valor' ? escreverPreco(r.quanto) : String(r.quanto))
const escolhidos = ref<Pick<ProdutoDoDesconto, 'id' | 'nome'>[]>(r?.escolhidos.map(({ id, nome }) => ({ id, nome })) ?? [])

const origem = props.lojaId ? `/api/lojas/${props.lojaId}/descontos` : ''
const { data: categorias, error: semCategorias, refresh } = useFetch<CategoriaDoDesconto[]>(origem ? `${origem}/categorias` : '/api/admin/categorias', { server: false })
/** A categoria inteira já inclui as subcategorias dela. */
function semSubcategorias(c: CategoriaDoDesconto) {
  form.subcategorias = form.subcategorias.filter(id => !c.subcategorias.some(s => s.id === id))
}
const quantos = (n?: number) => n === undefined ? '' : contar(n, 'produto', 'produtos')

const digitado = ref('')
const busca = ref('')
let espera: ReturnType<typeof setTimeout> | undefined
watch(digitado, (v) => {
  clearTimeout(espera)
  espera = setTimeout(() => { busca.value = v.trim() }, 300)
})
onBeforeUnmount(() => clearTimeout(espera))
const { data: produtos, error: semProdutos, refresh: recarregar } = useFetch<ProdutoDoDesconto[]>(`${origem}/produtos`, { query: { busca }, server: false, immediate: !!origem, watch: origem ? undefined : false })
const escolhido = (id: string) => escolhidos.value.some(e => e.id === id)
/** Por que o produto ficaria de fora. */
function impedimento(p: ProdutoDoDesconto) {
  if (props.para === 'cupom') return p.aceitaCupom ? '' : 'não aceita cupons'
  if (!p.aceitaPromocao) return 'não aceita promoções'
  return p.precoCentavos === null ? 'sem preço' : ''
}
function alternar({ id, nome }: Pick<ProdutoDoDesconto, 'id' | 'nome'>) {
  escolhidos.value = escolhido(id) ? escolhidos.value.filter(e => e.id !== id) : [...escolhidos.value, { id, nome }]
}

const erro = ref('')
/** Nulo se o desconto digitado não vale: a tela já mostra o motivo. O resto é conferido pela API. */
function ler(): CamposRegra | null {
  const valor = form.tipo === 'valor' ? lerPreco(quanto.value) : /^\d+$/.test(quanto.value.trim()) ? Number(quanto.value) : NaN
  erro.value = valor === null || Number.isNaN(valor) ? `Digite o desconto como ${form.tipo === 'valor' ? '15,00' : '10, sem casas decimais'}.` : ''
  if (!erro.value) return { ...form, quanto: valor!, produtos: escolhidos.value.map(e => e.id) }
  document.getElementById('quanto')?.focus()
  return null
}
defineExpose({ ler })
</script>

<template>
  <div class="grid grid-cols-2 gap-4">
    <label class="font-medium">Desconto
      <select v-model="form.tipo" class="campo mt-1"><option value="percentual">Por cento</option><option value="valor">Em reais</option></select>
    </label>
    <label class="font-medium">{{ form.tipo === 'valor' ? 'Quantos reais' : 'Quantos por cento' }}
      <input id="quanto" v-model="quanto" required inputmode="decimal" maxlength="15" class="campo mt-1" :aria-invalid="!!erro" aria-describedby="erro-quanto">
    </label>
    <p v-if="erro" id="erro-quanto" role="alert" class="col-span-2 text-sm text-alerta">{{ erro }}</p>
    <label class="font-medium">Início <input v-model="form.inicio" type="date" required class="campo mt-1"></label>
    <label class="font-medium">Último dia <input v-model="form.fim" type="date" required :min="form.inicio > hoje ? form.inicio : hoje" class="campo mt-1"></label>
    <label class="col-span-2 font-medium">Vale para
      <select v-model="form.alcance" class="campo mt-1"><option value="loja">{{ lojaId ? 'Loja toda' : 'Todos os produtos' }}</option><option value="categorias">Categorias</option><option v-if="lojaId" value="produtos">Produtos específicos</option></select>
    </label>
    <fieldset v-if="form.alcance === 'categorias'" class="col-span-2 min-w-0">
      <legend class="font-medium">Categorias</legend>
      <p class="text-sm text-nevoa">Produtos que entrarem depois na categoria também valem.</p>
      <p v-if="semCategorias" role="alert">Não deu para carregar as categorias. <button type="button" class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
      <div v-else-if="categorias" class="mt-2 max-h-60 overflow-y-auto rounded-md border border-linha py-1">
        <div v-for="c in categorias" :key="c.id">
          <label class="flex min-h-11 items-center gap-3 px-3 font-medium hover:bg-parede">
            <input v-model="form.categorias" type="checkbox" :value="c.id" class="size-4 accent-anil" @change="semSubcategorias(c)"> {{ c.nome }}, tudo <span class="text-sm font-normal text-nevoa">{{ quantos(c.produtos) }}</span>
          </label>
          <template v-if="!form.categorias.includes(c.id)">
            <label v-for="s in c.subcategorias" :key="s.id" class="flex min-h-11 items-center gap-3 pr-3 pl-10 hover:bg-parede">
              <input v-model="form.subcategorias" type="checkbox" :value="s.id" class="size-4 accent-anil"> {{ s.nome }} <span class="text-sm text-nevoa">{{ quantos(s.produtos) }}</span>
            </label>
          </template>
        </div>
        <p v-if="!categorias.length" class="p-3 text-nevoa">{{ lojaId ? 'A loja ainda não tem produtos em nenhuma categoria.' : 'Nenhuma categoria cadastrada.' }}</p>
      </div>
    </fieldset>
    <fieldset v-if="form.alcance === 'produtos'" class="col-span-2 min-w-0">
      <legend class="font-medium">Produtos <span class="font-normal text-nevoa">({{ escolhidos.length }})</span></legend>
      <ul v-if="escolhidos.length" aria-label="Escolhidos" class="mt-1 flex max-h-32 flex-wrap gap-2 overflow-y-auto">
        <li v-for="e in escolhidos" :key="e.id" class="max-w-full"><button type="button" class="min-h-11 max-w-full rounded border border-linha px-3 text-sm break-words hover:border-tinta" :aria-label="`Tirar ${e.nome}`" @click="alternar(e)">{{ e.nome }} ×</button></li>
      </ul>
      <input v-model="digitado" type="search" class="campo mt-2" placeholder="Buscar produto" aria-label="Buscar produto para incluir" @keydown.enter.prevent>
      <p v-if="semProdutos" role="alert">Não deu para buscar. <button type="button" class="min-h-11 text-anil underline underline-offset-4" @click="recarregar()">Tentar de novo</button></p>
      <div v-else-if="produtos" class="mt-2 max-h-60 overflow-y-auto rounded-md border border-linha">
        <label v-for="p in produtos" :key="p.id" class="flex min-h-11 items-center gap-3 px-3 py-1 hover:bg-parede" :class="impedimento(p) && !escolhido(p.id) && 'text-nevoa'">
          <input type="checkbox" :checked="escolhido(p.id)" :disabled="!!impedimento(p) && !escolhido(p.id)" class="size-4 shrink-0 accent-anil" @change="alternar(p)">
          <span class="min-w-0 break-words">{{ p.nome }} <span class="text-sm text-nevoa">{{ [p.precoCentavos !== null && formatarPreco(p.precoCentavos), impedimento(p) || (!p.publicado && 'fora da vitrine')].filter(Boolean).join(' · ') }}</span></span>
        </label>
        <p v-if="!produtos.length" class="p-3 text-nevoa">Nenhum produto encontrado.</p>
        <p v-else-if="produtos.length === 30" class="p-3 text-sm text-nevoa">Mostrando 30. Busque pelo nome para achar outros.</p>
      </div>
    </fieldset>
  </div>
</template>
