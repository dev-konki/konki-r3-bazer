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

const { data: categorias, error: semCategorias, refresh } = useFetch<CategoriaDoDesconto[]>(props.lojaId ? `/api/lojas/${props.lojaId}/descontos/categorias` : '/api/admin/categorias', { server: false })
/** A categoria inteira já inclui as subcategorias dela. */
function semSubcategorias(c: CategoriaDoDesconto) {
  form.subcategorias = form.subcategorias.filter(id => !c.subcategorias.some(s => s.id === id))
}
const quantos = (n?: number) => n === undefined ? '' : contar(n, 'produto', 'produtos')

/** Por que o produto ficaria de fora. */
function impedimento(p: ProdutoDoDesconto) {
  if (props.para === 'cupom') return p.aceitaCupom ? '' : 'não aceita cupons'
  if (!p.aceitaPromocao) return 'não aceita promoções'
  return p.precoCentavos === null ? 'sem preço' : ''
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
      <select v-model="form.tipo" class="select w-full mt-1"><option value="percentual">Por cento</option><option value="valor">Em reais</option></select>
    </label>
    <label class="font-medium">{{ form.tipo === 'valor' ? 'Quantos reais' : 'Quantos por cento' }}
      <input id="quanto" v-model="quanto" required inputmode="decimal" maxlength="15" class="input w-full mt-1" :aria-invalid="!!erro" aria-describedby="erro-quanto">
    </label>
    <p v-if="erro" id="erro-quanto" role="alert" class="col-span-2 text-sm text-error">{{ erro }}</p>
    <label class="font-medium">Início <input v-model="form.inicio" type="date" required class="input w-full mt-1"></label>
    <label class="font-medium">Último dia <input v-model="form.fim" type="date" required :min="form.inicio > hoje ? form.inicio : hoje" class="input w-full mt-1"></label>
    <label class="col-span-2 font-medium">Vale para
      <select v-model="form.alcance" class="select w-full mt-1"><option value="loja">{{ lojaId ? 'Loja toda' : 'Todos os produtos' }}</option><option value="categorias">Categorias</option><option v-if="lojaId" value="produtos">Produtos específicos</option></select>
    </label>
    <fieldset v-if="form.alcance === 'categorias'" class="col-span-2 min-w-0">
      <legend class="font-medium">Categorias</legend>
      <p class="text-sm text-base-content/70">Produtos que entrarem depois na categoria também valem.</p>
      <Alerta tipo="erro" v-if="semCategorias" role="alert">Não deu para carregar as categorias. <button type="button" class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
      <div v-else-if="categorias" class="mt-2 max-h-60 overflow-y-auto rounded-box border border-base-300 py-1">
        <div v-for="c in categorias" :key="c.id">
          <label class="flex min-h-11 items-center gap-3 px-3 font-medium hover:bg-base-200">
            <input v-model="form.categorias" type="checkbox" :value="c.id" class="checkbox checkbox-primary checkbox-sm" @change="semSubcategorias(c)"> {{ c.nome }}, tudo <span class="text-sm font-normal text-base-content/70">{{ quantos(c.produtos) }}</span>
          </label>
          <template v-if="!form.categorias.includes(c.id)">
            <label v-for="s in c.subcategorias" :key="s.id" class="flex min-h-11 items-center gap-3 pr-3 pl-10 hover:bg-base-200">
              <input v-model="form.subcategorias" type="checkbox" :value="s.id" class="checkbox checkbox-primary checkbox-sm"> {{ s.nome }} <span class="text-sm text-base-content/70">{{ quantos(s.produtos) }}</span>
            </label>
          </template>
        </div>
        <p v-if="!categorias.length" class="p-3 text-base-content/70">{{ lojaId ? 'A loja ainda não tem produtos em nenhuma categoria.' : 'Nenhuma categoria cadastrada.' }}</p>
      </div>
    </fieldset>
    <EscolhaDeProdutos v-if="lojaId && form.alcance === 'produtos'" v-model="escolhidos" :origem="`/lojas/${lojaId}/descontos/produtos`" :impedimento="impedimento" class="col-span-2" />
  </div>
</template>
