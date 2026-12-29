<script setup lang="ts">
const props = defineProps<{ lojaId: string, colecao?: ColecaoGerida }>()
const emit = defineEmits<{ salva: [] }>()
const api = useApi()
const { avisar } = useAviso()
const c = props.colecao
const caminho = `/lojas/${props.lojaId}/colecoes`
const form = reactive({ nome: c?.nome ?? '', descricao: c?.descricao ?? '' })
const escolhidos = ref<Pick<ProdutoDoDesconto, 'id' | 'nome'>[]>(c?.escolhidos.map(({ id, nome }) => ({ id, nome })) ?? [])
const ocupado = ref(false)
async function salvar() {
  if (!escolhidos.value.length) return avisar('Escolha pelo menos um produto')
  const body: CamposColecao = { ...form, produtos: escolhidos.value.map(e => e.id) }
  ocupado.value = true
  const certo = await api(c ? `${caminho}/${c.id}` : caminho, { method: c ? 'PUT' : 'POST', body }) !== undefined
  ocupado.value = false
  if (certo) emit('salva')
}
</script>

<template>
  <form class="mt-4 grid gap-4" @submit.prevent="salvar">
    <label class="font-medium">Nome <input v-model="form.nome" required maxlength="60" class="input w-full mt-1" :aria-describedby="c && 'ajuda-nome'">
      <span v-if="c" id="ajuda-nome" class="mt-1 block text-sm font-normal text-base-content/70">O endereço da página continua o mesmo.</span></label>
    <label class="font-medium">Descrição <input v-model="form.descricao" maxlength="120" class="input w-full mt-1"></label>
    <EscolhaDeProdutos v-model="escolhidos" :origem="`${caminho}/produtos`" />
    <button class="btn btn-primary justify-self-start" :disabled="ocupado">Salvar</button>
  </form>
</template>
