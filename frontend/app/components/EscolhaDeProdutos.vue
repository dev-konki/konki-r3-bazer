<script setup lang="ts">
/** Escolhe produtos da loja um a um, com busca na API. */
type Escolhido = Pick<ProdutoDoDesconto, 'id' | 'nome'>
const escolhidos = defineModel<Escolhido[]>({ required: true })
const props = defineProps<{
  /** Rota da busca, sem o /api. */
  origem: string
  maximo?: number
  /** Por que o produto não pode entrar. Vazio se pode. */
  impedimento?: (p: ProdutoDoDesconto) => string
}>()

const digitado = ref('')
const busca = ref('')
let espera: ReturnType<typeof setTimeout> | undefined
watch(digitado, (v) => {
  clearTimeout(espera)
  espera = setTimeout(() => { busca.value = v.trim() }, 300)
})
onBeforeUnmount(() => clearTimeout(espera))
const { data: produtos, error, refresh } = useFetch<ProdutoDoDesconto[]>(() => `/api${props.origem}`, { query: { busca }, server: false })
const escolhido = (id: string) => escolhidos.value.some(e => e.id === id)
const cheio = computed(() => !!props.maximo && escolhidos.value.length >= props.maximo)
function alternar({ id, nome }: Escolhido) {
  escolhidos.value = escolhido(id) ? escolhidos.value.filter(e => e.id !== id) : [...escolhidos.value, { id, nome }]
}
const linhas = computed(() => produtos.value?.map((p) => {
  const motivo = props.impedimento?.(p) ?? ''
  const detalhes = [p.precoCentavos !== null && formatarPreco(p.precoCentavos), motivo || (!p.publicado && 'fora da vitrine')].filter(Boolean).join(' · ')
  return { ...p, detalhes, marcado: escolhido(p.id), travado: !escolhido(p.id) && (!!motivo || cheio.value) }
}))
</script>

<template>
  <fieldset class="min-w-0">
    <legend class="font-medium">Produtos <span class="font-normal text-base-content/70">({{ escolhidos.length }}{{ maximo ? ` de ${maximo}` : '' }})</span></legend>
    <ul v-if="escolhidos.length" aria-label="Escolhidos" class="mt-1 flex max-h-32 flex-wrap gap-2 overflow-y-auto">
      <li v-for="e in escolhidos" :key="e.id" class="max-w-full"><button type="button" class="btn max-w-full font-normal text-sm break-words" :aria-label="`Tirar ${e.nome}`" @click="alternar(e)">{{ e.nome }} ×</button></li>
    </ul>
    <input v-model="digitado" type="search" class="input w-full mt-2" placeholder="Buscar produto" aria-label="Buscar produto para incluir" @keydown.enter.prevent>
    <Alerta tipo="erro" v-if="error" role="alert">Não deu para buscar. <button type="button" class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <div v-else-if="linhas" class="mt-2 max-h-60 overflow-y-auto rounded-box border border-base-300">
      <label v-for="p in linhas" :key="p.id" class="flex min-h-11 items-center gap-3 px-3 py-1 hover:bg-base-200" :class="p.travado && 'text-base-content/70'">
        <input type="checkbox" :checked="p.marcado" :disabled="p.travado" class="checkbox checkbox-primary checkbox-sm" @change="alternar(p)">
        <span class="min-w-0 break-words">{{ p.nome }} <span class="text-sm text-base-content/70">{{ p.detalhes }}</span></span>
      </label>
      <p v-if="!linhas.length" class="p-3 text-base-content/70">Nenhum produto encontrado.</p>
      <p v-else-if="linhas.length === 30" class="p-3 text-sm text-base-content/70">Mostrando 30. Busque pelo nome para achar outros.</p>
    </div>
  </fieldset>
</template>
