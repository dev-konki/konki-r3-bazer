<script setup lang="ts">
const props = defineProps<{ caminho: string, promocao?: PromocaoGerida }>()
const emit = defineEmits<{ salva: [] }>()
const api = useApi()
const p = props.promocao

const maisDias = (iso: string, n: number) => {
  const d = new Date(`${iso}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + n)
  return d.toISOString().slice(0, 10)
}
const hoje = hojeNoBrasil()
const form = reactive({
  nome: p?.nome ?? '', tipo: p?.tipo ?? 'percentual' as const, alcance: p?.alcance ?? 'loja' as const,
  categorias: [...p?.categorias ?? []], subcategorias: [...p?.subcategorias ?? []],
  inicio: p?.inicio ?? hoje, fim: p?.fim ?? maisDias(hoje, 15),
})
const quanto = ref(!p ? '' : p.tipo === 'valor' ? escreverPreco(p.quanto) : String(p.quanto))
const escolhidos = ref<Pick<ProdutoDaPromocao, 'id' | 'nome'>[]>(p?.escolhidos.map(({ id, nome }) => ({ id, nome })) ?? [])

const { data: categorias, error: semCategorias, refresh } = useFetch<CategoriaDaPromocao[]>(`/api${props.caminho}/categorias`, { server: false })
const digitado = ref('')
const busca = ref('')
let espera: ReturnType<typeof setTimeout> | undefined
watch(digitado, (v) => {
  clearTimeout(espera)
  espera = setTimeout(() => { busca.value = v.trim() }, 300)
})
onBeforeUnmount(() => clearTimeout(espera))
const { data: produtos, error: semProdutos, refresh: recarregar } = useFetch<ProdutoDaPromocao[]>(`/api${props.caminho}/produtos`, { query: { busca }, server: false })
const escolhido = (id: string) => escolhidos.value.some(e => e.id === id)
function alternar({ id, nome }: Pick<ProdutoDaPromocao, 'id' | 'nome'>) {
  escolhidos.value = escolhido(id) ? escolhidos.value.filter(e => e.id !== id) : [...escolhidos.value, { id, nome }]
}

const erro = ref('')
const ocupado = ref(false)
async function salvar() {
  const valor = form.tipo === 'valor' ? lerPreco(quanto.value) : /^\d+$/.test(quanto.value.trim()) ? Number(quanto.value) : NaN
  erro.value = valor === null || Number.isNaN(valor) ? `Digite o desconto como ${form.tipo === 'valor' ? '15,00' : '10, sem casas decimais'}.` : ''
  if (erro.value) return document.getElementById('quanto')?.focus()
  // A categoria inteira já inclui as subcategorias dela.
  const inclusas = categorias.value?.filter(c => form.categorias.includes(c.id)).flatMap(c => c.subcategorias.map(s => s.id)) ?? []
  const body: CamposPromocao = { ...form, quanto: valor!, subcategorias: form.subcategorias.filter(s => !inclusas.includes(s)), produtos: escolhidos.value.map(e => e.id) }
  ocupado.value = true
  const certo = await api(p ? `${props.caminho}/${p.id}` : props.caminho, { method: p ? 'PUT' : 'POST', body }) !== undefined
  ocupado.value = false
  if (certo) emit('salva')
}
</script>

<template>
  <form class="mt-4 grid grid-cols-2 gap-4" @submit.prevent="salvar">
    <label class="col-span-2 font-medium">Nome <input v-model="form.nome" required maxlength="60" class="campo mt-1" aria-describedby="ajuda-nome">
      <span id="ajuda-nome" class="mt-1 block text-sm font-normal text-nevoa">Só a equipe da loja vê.</span></label>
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
      <select v-model="form.alcance" class="campo mt-1"><option value="loja">Loja toda</option><option value="categorias">Categorias</option><option value="produtos">Produtos específicos</option></select>
    </label>
    <fieldset v-if="form.alcance === 'categorias'" class="col-span-2 min-w-0">
      <legend class="font-medium">Categorias</legend>
      <p class="text-sm text-nevoa">Produtos que entrarem depois na categoria também valem.</p>
      <p v-if="semCategorias" role="alert">Não deu para carregar as categorias. <button type="button" class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
      <div v-else-if="categorias" class="mt-2 max-h-60 overflow-y-auto rounded-md border border-linha py-1">
        <div v-for="c in categorias" :key="c.id">
          <label class="flex min-h-11 items-center gap-3 px-3 font-medium hover:bg-parede">
            <input v-model="form.categorias" type="checkbox" :value="c.id" class="size-4 accent-anil"> {{ c.nome }}, tudo <span class="text-sm font-normal text-nevoa">{{ contar(c.produtos, 'produto', 'produtos') }}</span>
          </label>
          <template v-if="!form.categorias.includes(c.id)">
            <label v-for="s in c.subcategorias" :key="s.id" class="flex min-h-11 items-center gap-3 pr-3 pl-10 hover:bg-parede">
              <input v-model="form.subcategorias" type="checkbox" :value="s.id" class="size-4 accent-anil"> {{ s.nome }} <span class="text-sm text-nevoa">{{ contar(s.produtos, 'produto', 'produtos') }}</span>
            </label>
          </template>
        </div>
        <p v-if="!categorias.length" class="p-3 text-nevoa">A loja ainda não tem produtos em nenhuma categoria.</p>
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
        <label v-for="x in produtos" :key="x.id" class="flex min-h-11 items-center gap-3 px-3 py-1 hover:bg-parede" :class="!x.aceitaPromocao && !escolhido(x.id) && 'text-nevoa'">
          <input type="checkbox" :checked="escolhido(x.id)" :disabled="!x.aceitaPromocao && !escolhido(x.id)" class="size-4 shrink-0 accent-anil" @change="alternar(x)">
          <span class="min-w-0 break-words">{{ x.nome }} <span class="text-sm text-nevoa">{{ formatarPreco(x.precoCentavos!) }}<template v-if="!x.aceitaPromocao"> · não aceita promoções</template><template v-else-if="!x.publicado"> · fora da vitrine</template></span></span>
        </label>
        <p v-if="!produtos.length" class="p-3 text-nevoa">Nenhum produto com preço encontrado.</p>
        <p v-else-if="produtos.length === 30" class="p-3 text-sm text-nevoa">Mostrando 30. Busque pelo nome para achar outros.</p>
      </div>
    </fieldset>
    <button class="botao justify-self-start" :disabled="ocupado">Salvar</button>
  </form>
</template>
