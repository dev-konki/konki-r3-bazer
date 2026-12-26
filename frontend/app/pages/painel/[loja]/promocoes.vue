<script setup lang="ts">
import { emDias } from '~/mocks/dados'

definePageMeta({ layout: 'painel' })
useHead({ title: 'Promoções' })
const loja = useLojaDoPainel()
const { produtosDaLoja, valeNoProduto, entraNaPromocao, descreverAlcance, limite, emUso, semVaga } = useDados()
const { registrar } = useAcoes()
const { avisar } = useAviso()
const comPreco = computed(() => produtosDaLoja(loja.id).filter(p => p.precoCentavos !== null))
const incluidos = (r: Promocao) => comPreco.value.filter(p => entraNaPromocao(r, p))
/** Estariam na promoção, mas o cadastro do produto não permite. */
const deFora = (r: Promocao) => comPreco.value.filter(p => valeNoProduto(r, p) && !p.aceitaPromocao).map(p => p.nome).join(', ')

const vazia = (): Promocao => ({ id: '', nome: '', desconto: { tipo: 'percentual', quanto: 0 }, alcance: 'loja', categorias: [], subcategorias: [], produtos: [], inicio: emDias(0), fim: emDias(15), ativa: true })
const form = ref(vazia())
const aberta = ref(false)
function abrir(r?: Promocao) {
  form.value = r ? { ...r, desconto: { ...r.desconto }, categorias: [...r.categorias], subcategorias: [...r.subcategorias], produtos: [...r.produtos] } : vazia()
  aberta.value = true
}
const erro = computed(() => {
  const { desconto: d } = form.value
  if (d.quanto <= 0) return 'Informe o desconto.'
  if (d.tipo === 'percentual' && d.quanto > 99) return 'O desconto vai até 99%.'
  if (!incluidos(form.value).length) return form.value.alcance === 'loja' ? 'Nenhum produto com preço aceita promoções.' : 'Escolha pelo menos um produto ou categoria com produtos que aceitam promoções.'
  const zerado = incluidos(form.value).find(p => comDesconto(p.precoCentavos!, d) <= 0)
  return zerado ? `O desconto é maior que o preço de ${zerado.nome}.` : ''
})
function salvar() {
  const atual = loja.promocoes.find(r => r.id === form.value.id)
  if (semVaga(loja, 'promocoes', form.value, atual)) return avisar('Limite de promoções do plano atingido')
  if (atual) Object.assign(atual, form.value)
  else loja.promocoes.push({ ...form.value, id: novoId('pr') })
  registrar(atual ? 'Editou a promoção' : 'Criou a promoção', form.value.nome, { lojaId: loja.id, para: descreverDesconto(form.value.desconto) })
  aberta.value = false
  avisar('Promoção salva')
}
function excluir(r: Promocao) {
  loja.promocoes = loja.promocoes.filter(x => x.id !== r.id)
  registrar('Excluiu a promoção', r.nome, { lojaId: loja.id })
  avisar('Promoção excluída. Os preços voltaram ao normal.')
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Promoções</h1>
      <button class="botao" :disabled="emUso(loja, 'promocoes') >= limite(loja, 'promocoes')" @click="abrir()">Criar promoção</button>
    </div>
    <p class="mt-1 text-nevoa">O preço muda na vitrine durante o período e volta sozinho no fim. Se duas valerem para o mesmo produto, fica o menor preço.</p>
    <MedidorUso rotulo="Promoções no plano, sem contar as encerradas" :usado="emUso(loja, 'promocoes')" :limite="limite(loja, 'promocoes')" class="cartao mt-6 p-5" />
    <ul class="mt-4 space-y-4">
      <li v-for="r in loja.promocoes" :key="r.id" class="cartao p-5">
        <div class="flex items-start justify-between gap-4">
          <div>
            <h2 class="text-xl">{{ r.nome }}</h2>
            <p>{{ descreverDesconto(r.desconto) }} · {{ descreverAlcance(r) }}</p>
            <p class="mt-1 text-sm text-nevoa">{{ situacaoPeriodo(r) }} · {{ formatarData(r.inicio) }} a {{ formatarData(r.fim) }}</p>
          </div>
          <Interruptor v-model="r.ativa" :rotulo="`Promoção ${r.nome} ativa`" />
        </div>
        <ul v-if="r.alcance !== 'loja'" class="mt-4 divide-y divide-linha border-y border-linha">
          <li v-for="p in incluidos(r)" :key="p.id" class="flex flex-wrap justify-between gap-x-4 py-2">
            <span>{{ p.nome }}<span v-if="!p.publicado" class="text-sm text-nevoa"> (fora da vitrine)</span></span>
            <span class="tabular-nums"><s class="text-nevoa">{{ formatarPreco(p.precoCentavos!) }}</s> {{ formatarPreco(comDesconto(p.precoCentavos!, r.desconto)) }}</span>
          </li>
        </ul>
        <p v-if="deFora(r)" class="mt-3 text-sm text-nevoa">Não aceitam promoções e ficam de fora: {{ deFora(r) }}.</p>
        <div class="mt-4 flex flex-wrap gap-3">
          <button class="botao-leve" :aria-label="`Editar ${r.nome}`" @click="abrir(r)">Editar</button>
          <button class="botao-leve text-alerta" :aria-label="`Excluir ${r.nome}`" @click="excluir(r)">Excluir</button>
        </div>
      </li>
    </ul>
    <p v-if="!loja.promocoes.length" class="cartao mt-4 p-8 text-nevoa">Nenhuma promoção ainda.</p>
    <Janela v-model="aberta" :titulo="form.id ? 'Editar promoção' : 'Criar promoção'">
      <form class="mt-4 grid grid-cols-2 gap-4" @submit.prevent="salvar">
        <label class="col-span-2 font-medium">Nome <input v-model="form.nome" required maxlength="60" class="campo mt-1"></label>
        <CamposDesconto v-model="form" :produtos="comPreco.filter(p => p.aceitaPromocao || form.produtos.includes(p.id))" />
        <p v-if="deFora(form)" class="col-span-2 text-sm text-nevoa">Não aceitam promoções e ficam de fora: {{ deFora(form) }}.</p>
        <p v-if="erro" class="col-span-2 text-sm text-nevoa">{{ erro }}</p>
        <button class="botao justify-self-start" :disabled="!!erro">Salvar</button>
      </form>
    </Janela>
  </div>
</template>
