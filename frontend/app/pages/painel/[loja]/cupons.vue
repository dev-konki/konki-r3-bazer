<script setup lang="ts">
import { emDias } from '~/mocks/dados'

definePageMeta({ layout: 'painel' })
useHead({ title: 'Cupons' })
const loja = useLojaDoPainel()
const { produtosDaLoja, acharCupom, problemaCupom, produto, valeNoProduto, descreverAlcance } = useDados()
const { pode } = useAcesso()
const { registrar } = useAcoes()
const { avisar } = useAviso()
const podeCriar = computed(() => pode('descontos.gerenciar'))

// Conferência no atendimento
const consulta = reactive({ codigo: '', valor: '' })
const conferido = computed(() => lerCodigo(consulta.codigo) ? acharCupom(loja, consulta.codigo) : undefined)
const valor = computed(() => lerPreco(consulta.valor))
const problema = computed(() => {
  if (!lerCodigo(consulta.codigo)) return ''
  if (!conferido.value) return 'Cupom não encontrado.'
  const motivo = problemaCupom(conferido.value)
  if (motivo) return motivo
  if (!valor.value) return 'Informe o valor da compra.'
  return valor.value < (conferido.value.minimoCentavos ?? 0) ? `A compra mínima é ${formatarPreco(conferido.value.minimoCentavos!)}.` : ''
})
function usar() {
  const c = conferido.value
  if (!c || problema.value) return
  c.usos++
  registrar('Registrou o uso do cupom', c.codigo, { lojaId: loja.id, de: formatarPreco(valor.value!), para: formatarPreco(comDesconto(valor.value!, c.desconto)) })
  Object.assign(consulta, { codigo: '', valor: '' })
  avisar(`Uso do cupom ${c.codigo} registrado`)
}

// Cadastro
const vazio = (): Cupom => ({ id: '', codigo: '', desconto: { tipo: 'percentual', quanto: 0 }, alcance: 'loja', categorias: [], subcategorias: [], produtos: [], inicio: emDias(0), fim: emDias(30), ativa: true, minimoCentavos: null, limiteUsos: null, usos: 0, publico: true, comPromocao: false })
const form = ref(vazio())
const minimo = ref('')
const limite = ref<number | ''>('')
const aberta = ref(false)
function abrir(c?: Cupom) {
  form.value = c ? { ...c, desconto: { ...c.desconto }, categorias: [...c.categorias], subcategorias: [...c.subcategorias], produtos: [...c.produtos] } : vazio()
  minimo.value = escreverPreco(form.value.minimoCentavos)
  limite.value = form.value.limiteUsos ?? ''
  aberta.value = true
}
const erro = computed(() => {
  const { desconto: d, id, codigo, alcance, categorias, subcategorias, produtos } = form.value
  if (!lerCodigo(codigo)) return 'Informe o código, com letras e números.'
  if (loja.cupons.some(c => c.id !== id && c.codigo === lerCodigo(codigo))) return 'Já existe um cupom com esse código.'
  if (d.quanto <= 0) return 'Informe o desconto.'
  if (d.tipo === 'percentual' && d.quanto > 99) return 'O desconto vai até 99%.'
  if (Number.isNaN(lerPreco(minimo.value))) return 'Compra mínima inválida.'
  if (d.tipo === 'valor' && (lerPreco(minimo.value) ?? 0) <= d.quanto) return 'Com desconto em reais, a compra mínima precisa ser maior que o desconto.'
  if (alcance === 'categorias' && !categorias.length && !subcategorias.length) return 'Escolha pelo menos uma categoria.'
  if (alcance === 'produtos' && !produtos.length) return 'Escolha pelo menos um produto.'
  return produtosDaLoja(loja.id).some(p => p.aceitaCupom && valeNoProduto(form.value, p)) ? '' : 'Nenhum produto dessa escolha aceita cupons.'
})
function salvar() {
  const atual = loja.cupons.find(c => c.id === form.value.id)
  const novo: Cupom = { ...form.value, codigo: lerCodigo(form.value.codigo), minimoCentavos: lerPreco(minimo.value) || null, limiteUsos: limite.value || null }
  if (atual) Object.assign(atual, novo)
  else loja.cupons.push({ ...novo, id: novoId('cp') })
  registrar(atual ? 'Editou o cupom' : 'Criou o cupom', novo.codigo, { lojaId: loja.id, para: descreverDesconto(novo.desconto) })
  aberta.value = false
  avisar('Cupom salvo')
}
function excluir(c: Cupom) {
  loja.cupons = loja.cupons.filter(x => x.id !== c.id)
  registrar('Excluiu o cupom', c.codigo, { lojaId: loja.id })
  avisar('Cupom excluído')
}
/** Estariam no cupom, mas o cadastro do produto não permite. */
const deFora = (c: Cupom) => produtosDaLoja(loja.id).filter(p => valeNoProduto(c, p) && !p.aceitaCupom).map(p => p.nome).join(', ')
const ondeVale = (c: Cupom) => c.alcance === 'categorias' ? descreverAlcance(c) : c.produtos.map(id => produto(id)?.nome).filter(Boolean).join(', ')
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Cupons</h1>
      <button v-if="podeCriar" class="botao" @click="abrir()">Criar cupom</button>
    </div>

    <form class="cartao mt-6 p-5" @submit.prevent="usar">
      <h2 class="text-xl">Conferir cupom</h2>
      <p class="text-sm text-nevoa">Use quando alguém apresentar um código. Registrar o uso faz o limite valer.</p>
      <div class="mt-4 grid gap-4 sm:grid-cols-2">
        <label class="font-medium">Código <input v-model="consulta.codigo" required autocomplete="off" class="campo mt-1 uppercase"></label>
        <label class="font-medium">Valor da compra em reais <input v-model="consulta.valor" required inputmode="decimal" class="campo mt-1"></label>
      </div>
      <div aria-live="polite" class="mt-4">
        <p v-if="problema" class="text-alerta">{{ problema }}</p>
        <template v-else-if="conferido">
          <p class="text-lg font-semibold">Cobrar {{ formatarPreco(comDesconto(valor!, conferido.desconto)) }} <span class="font-normal">({{ descreverDesconto(conferido.desconto) }})</span></p>
          <p v-if="conferido.alcance !== 'loja'">Vale só para: {{ ondeVale(conferido) }}. Informe o valor desses produtos.</p>
          <p v-if="deFora(conferido)">Não aceitam cupons: {{ deFora(conferido) }}.</p>
          <p v-if="!conferido.comPromocao">Não vale para produtos em promoção.</p>
        </template>
      </div>
      <button class="botao mt-4" :disabled="!conferido || !!problema">Registrar uso</button>
    </form>

    <ul class="mt-6 space-y-4">
      <li v-for="c in loja.cupons" :key="c.id" class="cartao p-5">
        <div class="flex items-start justify-between gap-4">
          <div>
            <h2 class="text-xl">{{ c.codigo }}</h2>
            <p>{{ descreverDesconto(c.desconto) }}</p>
            <p class="mt-1 text-sm text-nevoa">{{ condicoesCupom(c, descreverAlcance(c)) }}</p>
            <p v-if="c.alcance === 'produtos'" class="text-sm text-nevoa">{{ ondeVale(c) }}</p>
            <p v-if="deFora(c)" class="text-sm text-nevoa">Não aceitam cupons e ficam de fora: {{ deFora(c) }}.</p>
          </div>
          <Interruptor v-if="podeCriar" v-model="c.ativa" :rotulo="`Cupom ${c.codigo} ativo`" />
        </div>
        <p class="mt-3">{{ situacaoCupom(c) }} · {{ c.limiteUsos ? `${c.usos} de ${contar(c.limiteUsos, 'uso', 'usos')}` : contar(c.usos, 'uso', 'usos') }} · {{ c.publico ? 'Aparece na página da loja' : 'Só para quem tem o código' }}</p>
        <div v-if="podeCriar" class="mt-4 flex flex-wrap gap-3">
          <button class="botao-leve" :aria-label="`Editar ${c.codigo}`" @click="abrir(c)">Editar</button>
          <button class="botao-leve text-alerta" :aria-label="`Excluir ${c.codigo}`" @click="excluir(c)">Excluir</button>
        </div>
      </li>
    </ul>
    <p v-if="!loja.cupons.length" class="cartao p-8 text-nevoa">Nenhum cupom ainda.</p>

    <Janela v-model="aberta" :titulo="form.id ? 'Editar cupom' : 'Criar cupom'">
      <form class="mt-4 grid grid-cols-2 gap-4" @submit.prevent="salvar">
        <label class="col-span-2 font-medium">Código <input v-model="form.codigo" required maxlength="20" autocomplete="off" class="campo mt-1 uppercase"></label>
        <CamposDesconto v-model="form" :produtos="produtosDaLoja(loja.id).filter(p => p.aceitaCupom || form.produtos.includes(p.id))" />
        <p v-if="deFora(form)" class="col-span-2 text-sm text-nevoa">Não aceitam cupons e ficam de fora: {{ deFora(form) }}.</p>
        <label class="font-medium">Compra mínima (R$) <input v-model="minimo" inputmode="decimal" placeholder="Sem mínimo" class="campo mt-1"></label>
        <label class="font-medium">Limite de usos <input v-model.number="limite" type="number" min="1" placeholder="Sem limite" class="campo mt-1"></label>
        <div class="col-span-2">
          <label class="flex min-h-11 items-center gap-3"><input v-model="form.publico" type="checkbox" class="size-4 accent-anil"> Mostrar na página da loja</label>
          <label class="flex min-h-11 items-center gap-3"><input v-model="form.comPromocao" type="checkbox" class="size-4 accent-anil"> Vale também para produtos em promoção</label>
        </div>
        <p v-if="erro" class="col-span-2 text-sm text-nevoa">{{ erro }}</p>
        <button class="botao justify-self-start" :disabled="!!erro">Salvar</button>
      </form>
    </Janela>
  </div>
</template>
