<script setup lang="ts">
const props = defineProps<{ lojaId: string, promocao?: PromocaoGerida }>()
const emit = defineEmits<{ salva: [] }>()
const api = useApi()
const p = props.promocao
const nome = ref(p?.nome ?? '')
const regra = useTemplateRef('regra')
const ocupado = ref(false)
async function salvar() {
  const lida = regra.value!.ler()
  if (!lida) return
  const caminho = `/lojas/${props.lojaId}/promocoes`
  const body: CamposPromocao = { nome: nome.value, ...lida }
  ocupado.value = true
  const certo = await api(p ? `${caminho}/${p.id}` : caminho, { method: p ? 'PUT' : 'POST', body }) !== undefined
  ocupado.value = false
  if (certo) emit('salva')
}
</script>

<template>
  <form class="mt-4 grid gap-4" @submit.prevent="salvar">
    <label class="font-medium">Nome <input v-model="nome" required maxlength="60" class="input w-full mt-1" aria-describedby="ajuda-nome">
      <span id="ajuda-nome" class="mt-1 block text-sm font-normal text-base-content/70">Só a equipe da loja vê.</span></label>
    <CamposRegra ref="regra" para="promocao" :loja-id="lojaId" :inicial="p" :dias="15" />
    <button class="btn btn-primary justify-self-start" :disabled="ocupado">Salvar</button>
  </form>
</template>
