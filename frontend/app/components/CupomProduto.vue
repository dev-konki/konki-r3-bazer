<script setup lang="ts">
/** Cupom aplicado ao produto. Vai junto na mensagem do WhatsApp. */
const cupom = defineModel<Cupom>()
const props = defineProps<{ loja: Loja, produto: Produto }>()
const { cuponsPublicos, acharCupom, problemaCupom, precoPublico } = useDados()
const sugestoes = computed(() => cuponsPublicos(props.loja).filter(c => !problemaCupom(c, props.produto)))
const codigo = ref('')
const erro = ref('')
function aplicar() {
  const achado = acharCupom(props.loja, codigo.value)
  erro.value = achado ? problemaCupom(achado, props.produto) : 'Cupom não encontrado nesta loja.'
  if (erro.value) return
  cupom.value = achado
  codigo.value = ''
}
const preco = computed(() => precoPublico(props.produto))
const abaixoDoMinimo = computed(() => preco.value !== null && preco.value < (cupom.value?.minimoCentavos ?? 0))
</script>

<template>
  <p v-if="!produto.aceitaCupom" class="text-sm text-nevoa">Este produto não aceita cupons.</p>
  <section v-else aria-label="Cupom de desconto" class="rounded-lg border border-linha bg-white p-4">
    <div v-if="cupom" class="flex items-start justify-between gap-4">
      <div aria-live="polite">
        <p><span class="font-semibold">{{ cupom.codigo }}</span>: {{ descreverDesconto(cupom.desconto) }}</p>
        <p v-if="abaixoDoMinimo">Vale quando a compra chegar a {{ formatarPreco(cupom.minimoCentavos!) }}.</p>
        <p v-else-if="preco !== null" class="text-lg font-semibold">{{ formatarPreco(comDesconto(preco, cupom.desconto)) }} com o cupom</p>
        <p class="text-sm text-nevoa">O código vai na mensagem do WhatsApp. A loja confirma o desconto.</p>
      </div>
      <button type="button" class="min-h-11 text-sm text-anil underline underline-offset-4" @click="cupom = undefined">Tirar</button>
    </div>
    <template v-else>
      <div v-if="sugestoes.length" class="mb-3 flex flex-wrap gap-2">
        <button v-for="c in sugestoes" :key="c.id" type="button" class="min-h-11 rounded-md border-2 border-dashed border-tinta px-3 text-left" @click="cupom = c">
          <span class="font-semibold">Usar {{ c.codigo }}</span>, {{ descreverDesconto(c.desconto) }}
        </button>
      </div>
      <form class="flex items-end gap-2" @submit.prevent="aplicar">
        <label class="min-w-0 flex-1 text-sm font-medium">Tem um cupom? <input v-model="codigo" required autocomplete="off" class="campo mt-1 uppercase"></label>
        <button class="botao-leve">Aplicar</button>
      </form>
      <p v-if="erro" role="alert" class="mt-2 text-sm text-alerta">{{ erro }}</p>
    </template>
  </section>
</template>
