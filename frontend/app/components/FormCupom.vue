<script setup lang="ts">
/** Cadastro de cupom, da loja ou, sem ela, da plataforma. */
const props = defineProps<{ lojaId?: string, cupom?: CupomGerido, lojasQueAceitam?: number }>()
const emit = defineEmits<{ salvo: [] }>()
const api = useApi()
const { avisar } = useAviso()
const c = props.cupom
const form = reactive({ codigo: c?.codigo ?? '', publico: c?.publico ?? true, comPromocao: c?.comPromocao ?? false })
const minimo = ref(escreverPreco(c?.minimoCentavos ?? null))
const limiteUsos = ref<number | ''>(c?.limiteUsos ?? '')
const porPessoa = ref<number | ''>(c?.limitePorPessoa ?? '')
const regra = useTemplateRef('regra')
const ocupado = ref(false)
async function salvar() {
  const lida = regra.value!.ler()
  if (!lida) return
  const minimoCentavos = lerPreco(minimo.value)
  if (Number.isNaN(minimoCentavos)) return avisar('Digite a compra mínima como 100,00')
  const caminho = props.lojaId ? `/lojas/${props.lojaId}/cupons` : '/admin/cupons'
  const body: CamposCupom = { ...form, ...lida, minimoCentavos: minimoCentavos || null, limiteUsos: limiteUsos.value || null, limitePorPessoa: porPessoa.value || null }
  ocupado.value = true
  const certo = await api(c ? `${caminho}/${c.id}` : caminho, { method: c ? 'PUT' : 'POST', body }) !== undefined
  ocupado.value = false
  if (certo) emit('salvo')
}
</script>

<template>
  <form class="mt-4 grid gap-4" @submit.prevent="salvar">
    <label class="font-medium">Código <input v-model="form.codigo" required maxlength="30" autocomplete="off" autocapitalize="characters" class="input w-full mt-1 uppercase" aria-describedby="ajuda-codigo">
      <span id="ajuda-codigo" class="mt-1 block text-sm font-normal text-base-content/70">De 3 a 20 letras e números. Acentos e espaços são retirados.</span></label>
    <CamposRegra ref="regra" para="cupom" :loja-id="lojaId" :inicial="c" :dias="30" />
    <label class="font-medium">Compra mínima em reais <input v-model="minimo" inputmode="decimal" maxlength="15" placeholder="Sem mínimo" class="input w-full mt-1" aria-describedby="ajuda-minimo">
      <span id="ajuda-minimo" class="mt-1 block text-sm font-normal text-base-content/70">Obrigatória quando o desconto é em reais.</span></label>
    <div class="grid grid-cols-2 gap-4">
      <label class="font-medium">Limite de usos <input v-model.number="limiteUsos" type="number" min="1" placeholder="Sem limite" class="input w-full mt-1"></label>
      <label class="font-medium">Usos por pessoa <input v-model.number="porPessoa" type="number" min="1" max="1000" placeholder="Sem limite" class="input w-full mt-1"></label>
    </div>
    <p v-if="porPessoa" class="text-sm text-base-content/70">Para conferir, a loja pede o telefone da pessoa ao registrar o uso. Os telefones são apagados quando o cupom vence.</p>
    <div>
      <label class="flex min-h-11 items-center gap-3"><input v-model="form.publico" type="checkbox" class="checkbox checkbox-primary checkbox-sm"> {{ lojaId ? 'Mostrar na página da loja' : 'Mostrar na página das lojas que aceitarem' }}</label>
      <label class="flex min-h-11 items-center gap-3"><input v-model="form.comPromocao" type="checkbox" class="checkbox checkbox-primary checkbox-sm"> Vale também para produtos em promoção</label>
    </div>
    <Alerta v-if="lojasQueAceitam" class="text-sm">{{ contar(lojasQueAceitam, 'loja aceita', 'lojas aceitam') }} este cupom. Se você mudar algo além do código e de onde ele aparece, elas precisarão aceitar de novo.</Alerta>
    <button class="btn btn-primary justify-self-start" :disabled="ocupado">Salvar</button>
  </form>
</template>
