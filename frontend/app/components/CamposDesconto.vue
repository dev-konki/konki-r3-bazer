<script setup lang="ts">
/** Desconto, período e produtos: a parte comum de promoções e cupons. */
const regra = defineModel<Promocao | Cupom>({ required: true })
const props = defineProps<{ produtos: Produto[], semProdutos?: boolean }>()
const { categoriasAtivas, categoriaDe } = useDados()
/** Só as categorias em que a loja tem produto, mais as já escolhidas. */
const categorias = computed(() => categoriasAtivas.value.map(c => ({
  ...c,
  quantos: props.produtos.filter(p => categoriaDe(p.subcategoriaId)?.id === c.id).length,
  subcategorias: c.subcategorias
    .map(s => ({ ...s, quantos: props.produtos.filter(p => p.subcategoriaId === s.id).length }))
    .filter(s => s.quantos || regra.value.subcategorias.includes(s.id)),
})).filter(c => c.quantos || c.subcategorias.length || regra.value.categorias.includes(c.id)))
const texto = ref(!regra.value.desconto.quanto ? '' : regra.value.desconto.tipo === 'valor' ? escreverPreco(regra.value.desconto.quanto) : String(regra.value.desconto.quanto))
watch([texto, () => regra.value.desconto.tipo], () => {
  const d = regra.value.desconto
  d.quanto = (d.tipo === 'valor' ? lerPreco(texto.value) : Math.round(Number(texto.value))) || 0
})
</script>

<template>
  <label class="font-medium">Desconto
    <select v-model="regra.desconto.tipo" class="campo mt-1"><option value="percentual">Porcentagem</option><option value="valor">Valor em reais</option></select>
  </label>
  <label class="font-medium">{{ regra.desconto.tipo === 'valor' ? 'Quantos reais' : 'Quantos por cento' }}
    <input v-model="texto" required inputmode="decimal" class="campo mt-1">
  </label>
  <label class="font-medium">Início <input v-model="regra.inicio" type="date" required class="campo mt-1"></label>
  <label class="font-medium">Fim <input v-model="regra.fim" type="date" required :min="regra.inicio" class="campo mt-1"></label>
  <label class="col-span-2 font-medium">Vale para
    <select v-model="regra.alcance" class="campo mt-1"><option value="loja">{{ semProdutos ? 'Todos os produtos' : 'Loja toda' }}</option><option value="categorias">Categorias</option><option v-if="!semProdutos" value="produtos">Produtos específicos</option></select>
  </label>
  <fieldset v-if="regra.alcance === 'categorias'" class="col-span-2">
    <legend class="font-medium">Categorias</legend>
    <p class="text-sm text-nevoa">Produtos que entrarem depois na categoria também valem.</p>
    <div class="mt-2 max-h-60 overflow-y-auto rounded-md border border-linha py-1">
      <div v-for="c in categorias" :key="c.id">
        <label class="flex min-h-11 items-center gap-3 px-3 font-medium hover:bg-parede">
          <input v-model="regra.categorias" type="checkbox" :value="c.id" class="size-4 accent-anil"> {{ c.nome }}, tudo <span class="text-sm font-normal text-nevoa">{{ contar(c.quantos, 'produto', 'produtos') }}</span>
        </label>
        <template v-if="!regra.categorias.includes(c.id)">
          <label v-for="s in c.subcategorias" :key="s.id" class="flex min-h-11 items-center gap-3 pr-3 pl-10 hover:bg-parede">
            <input v-model="regra.subcategorias" type="checkbox" :value="s.id" class="size-4 accent-anil"> {{ s.nome }} <span class="text-sm text-nevoa">{{ contar(s.quantos, 'produto', 'produtos') }}</span>
          </label>
        </template>
      </div>
      <p v-if="!categorias.length" class="p-3 text-nevoa">A loja ainda não tem produtos em nenhuma categoria.</p>
    </div>
  </fieldset>
  <EscolherProdutos v-if="regra.alcance === 'produtos'" v-model="regra.produtos" :produtos="produtos" class="col-span-2" />
</template>
