<script setup lang="ts">
/** O cliente digita o código, e ele segue na mensagem para a loja. */
const props = defineProps<{ loja: string, produto: string }>()
const aplicado = defineModel<CupomNoProduto | null>({ required: true })
const codigo = ref('')
const erro = ref('')
const ocupado = ref(false)
async function aplicar() {
  erro.value = ''
  ocupado.value = true
  try {
    aplicado.value = await $fetch<CupomNoProduto>(`/api/vitrine/lojas/${encodeURIComponent(props.loja)}/produtos/${encodeURIComponent(props.produto)}/cupom`, { query: { codigo: codigo.value } })
  }
  catch (e) {
    const { data } = e as { data?: { erro?: string, data?: { erro?: string } } }
    erro.value = data?.erro ?? data?.data?.erro ?? 'Não deu para conferir o cupom. Tente de novo.'
  }
  ocupado.value = false
}
function tirar() {
  aplicado.value = null
  codigo.value = ''
}
</script>

<template>
  <div v-if="aplicado" class="rounded-md border border-linha bg-white p-4" role="status">
    <p class="font-medium break-words">Cupom {{ aplicado.codigo }}: {{ descreverDesconto(aplicado) }}</p>
    <p v-if="aplicado.precoCentavos !== null" class="mt-1 text-lg font-semibold tabular-nums">{{ formatarPreco(aplicado.precoCentavos) }} com o cupom</p>
    <p class="mt-1 text-sm text-nevoa">{{ condicoesCupom(aplicado) }}. O código segue na mensagem para a loja, que confirma o desconto.</p>
    <button type="button" class="min-h-11 text-anil underline underline-offset-4" @click="tirar">Tirar o cupom</button>
  </div>
  <form v-else @submit.prevent="aplicar">
    <label for="cupom" class="text-sm font-medium">Tem um cupom de desconto?</label>
    <div class="mt-1 flex max-w-sm gap-2">
      <input id="cupom" v-model="codigo" required maxlength="30" autocomplete="off" autocapitalize="characters" class="campo min-w-0 uppercase" aria-describedby="erro-cupom" :aria-invalid="!!erro">
      <button class="botao-leve shrink-0" :disabled="ocupado">Aplicar</button>
    </div>
    <p id="erro-cupom" role="alert" class="mt-1 text-sm text-alerta">{{ erro }}</p>
  </form>
</template>
