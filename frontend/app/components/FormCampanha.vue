<script setup lang="ts">
/** Cadastro de campanha, da loja ou, sem ela, do site. */
const props = defineProps<{ lojaId?: string, campanha?: CampanhaGerida }>()
const emit = defineEmits<{ salva: [] }>()
const api = useApi()
const { avisar } = useAviso()
const c = props.campanha
const hoje = hojeNoBrasil()
const form = reactive({ titulo: c?.titulo ?? '', texto: c?.texto ?? '', inicio: c?.inicio ?? hoje, fim: c?.fim ?? maisDias(hoje, props.lojaId ? 15 : 30) })
const doSite = reactive({ espaco: c?.espaco ?? 'inicio-topo' as const, maximoPorLoja: c?.maximoPorLoja ?? 4 })
const escolhidos = ref<Pick<ProdutoDoDesconto, 'id' | 'nome'>[]>(c?.escolhidos.map(({ id, nome }) => ({ id, nome })) ?? [])
const ocupado = ref(false)
async function salvar() {
  if (props.lojaId && !escolhidos.value.length) return avisar('Escolha pelo menos um produto')
  const caminho = props.lojaId ? `/lojas/${props.lojaId}/campanhas` : '/admin/campanhas'
  const body: CamposCampanha = { ...form, ...(props.lojaId ? { produtos: escolhidos.value.map(e => e.id) } : doSite) }
  ocupado.value = true
  const certo = await api(c ? `${caminho}/${c.id}` : caminho, { method: c ? 'PUT' : 'POST', body }) !== undefined
  ocupado.value = false
  if (certo) emit('salva')
}
</script>

<template>
  <form class="mt-4 grid grid-cols-2 gap-4" @submit.prevent="salvar">
    <label class="col-span-2 font-medium">Título <input v-model="form.titulo" required maxlength="60" class="input w-full mt-1"></label>
    <label class="col-span-2 font-medium">Texto <input v-model="form.texto" maxlength="120" class="input w-full mt-1"></label>
    <label class="font-medium">Início <input v-model="form.inicio" type="date" required class="input w-full mt-1"></label>
    <label class="font-medium">Último dia <input v-model="form.fim" type="date" required :min="form.inicio > hoje ? form.inicio : hoje" class="input w-full mt-1"></label>
    <EscolhaDeProdutos v-if="lojaId" v-model="escolhidos" :origem="`/lojas/${lojaId}/campanhas/produtos`" class="col-span-2" />
    <template v-else>
      <label class="col-span-2 font-medium">Onde aparece <select v-model="doSite.espaco" class="select w-full mt-1"><option v-for="(n, e) in nomesEspacos" :key="e" :value="e">{{ n }}</option></select></label>
      <label class="col-span-2 font-medium">Máximo de produtos por loja <input v-model.number="doSite.maximoPorLoja" type="number" min="1" max="100" required class="input w-full mt-1"></label>
      <p class="col-span-2 text-sm text-base-content/70">{{ c ? 'Um máximo menor não tira produtos já indicados. Vale quando a loja mudar a lista dela.' : 'As lojas com licença recebem um aviso para indicar produtos.' }}</p>
    </template>
    <button class="btn btn-primary justify-self-start" :disabled="ocupado">Salvar</button>
  </form>
</template>
