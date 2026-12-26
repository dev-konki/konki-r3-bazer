<script setup lang="ts">
/** Cadastro de cupom, usado pela loja e pela plataforma. */
const props = defineProps<{ cupom?: Cupom, produtos: Produto[], daPlataforma?: boolean, codigoEmUso: (codigo: string) => boolean }>()
const emit = defineEmits<{ salvar: [cupom: Cupom] }>()
const { valeNoProduto } = useDados()

const c = props.cupom
const hoje = Date.now()
const dia = (n: number) => new Date(hoje + n * 86_400_000).toISOString().slice(0, 10)
const form = ref<Cupom>(c
  ? { ...c, desconto: { ...c.desconto }, categorias: [...c.categorias], subcategorias: [...c.subcategorias], produtos: [...c.produtos] }
  : {
      id: '', codigo: '', desconto: { tipo: 'percentual', quanto: 0 }, alcance: 'loja', categorias: [], subcategorias: [], produtos: [],
      inicio: dia(0), fim: dia(30), ativa: true, minimoCentavos: null, limiteUsos: null, limitePorPessoa: null, usos: 0, usosPorTelefone: {}, publico: true, comPromocao: false,
    })
const minimo = ref(escreverPreco(form.value.minimoCentavos))
const limite = ref<number | ''>(form.value.limiteUsos ?? '')
const porPessoa = ref<number | ''>(form.value.limitePorPessoa ?? '')

const deFora = computed(() => props.daPlataforma ? '' : props.produtos.filter(p => valeNoProduto(form.value, p) && !p.aceitaCupom).map(p => p.nome).join(', '))
const erro = computed(() => {
  const { desconto: d, codigo, alcance, categorias, subcategorias, produtos } = form.value
  if (!lerCodigo(codigo)) return 'Informe o código, com letras e números.'
  if (props.codigoEmUso(lerCodigo(codigo))) return 'Já existe um cupom com esse código.'
  if (d.quanto <= 0) return 'Informe o desconto.'
  if (d.tipo === 'percentual' && d.quanto > 99) return 'O desconto vai até 99%.'
  if (Number.isNaN(lerPreco(minimo.value))) return 'Compra mínima inválida.'
  if (d.tipo === 'valor' && (lerPreco(minimo.value) ?? 0) <= d.quanto) return 'Com desconto em reais, a compra mínima precisa ser maior que o desconto.'
  if (alcance === 'categorias' && !categorias.length && !subcategorias.length) return 'Escolha pelo menos uma categoria.'
  if (alcance === 'produtos' && !produtos.length) return 'Escolha pelo menos um produto.'
  return props.produtos.some(p => p.aceitaCupom && valeNoProduto(form.value, p)) ? '' : 'Nenhum produto dessa escolha aceita cupons.'
})
function salvar() {
  emit('salvar', {
    ...form.value, codigo: lerCodigo(form.value.codigo), minimoCentavos: lerPreco(minimo.value) || null,
    limiteUsos: limite.value || null, limitePorPessoa: porPessoa.value || null,
  })
}
</script>

<template>
  <form class="mt-4 grid grid-cols-2 gap-4" @submit.prevent="salvar">
    <label class="col-span-2 font-medium">Código <input v-model="form.codigo" required maxlength="20" autocomplete="off" class="campo mt-1 uppercase"></label>
    <CamposDesconto v-model="form" :produtos="produtos.filter(p => p.aceitaCupom || form.produtos.includes(p.id))" :sem-produtos="daPlataforma" />
    <p v-if="deFora" class="col-span-2 text-sm text-nevoa">Não aceitam cupons e ficam de fora: {{ deFora }}.</p>
    <label class="col-span-2 font-medium">Compra mínima em reais <input v-model="minimo" inputmode="decimal" placeholder="Sem mínimo" class="campo mt-1"></label>
    <label class="font-medium">Limite de usos <input v-model.number="limite" type="number" min="1" placeholder="Sem limite" class="campo mt-1"></label>
    <label class="font-medium">Usos por pessoa <input v-model.number="porPessoa" type="number" min="1" placeholder="Sem limite" class="campo mt-1"></label>
    <p v-if="porPessoa" class="col-span-2 text-sm text-nevoa">Para conferir, a loja pede o telefone da pessoa ao registrar o uso. Os telefones são apagados quando o cupom vence.</p>
    <div class="col-span-2">
      <label class="flex min-h-11 items-center gap-3"><input v-model="form.publico" type="checkbox" class="size-4 accent-anil"> {{ daPlataforma ? 'Mostrar na página das lojas participantes' : 'Mostrar na página da loja' }}</label>
      <label class="flex min-h-11 items-center gap-3"><input v-model="form.comPromocao" type="checkbox" class="size-4 accent-anil"> Vale também para produtos em promoção</label>
    </div>
    <p v-if="erro" class="col-span-2 text-sm text-nevoa">{{ erro }}</p>
    <button class="botao justify-self-start" :disabled="!!erro">Salvar</button>
  </form>
</template>
