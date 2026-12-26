<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Planos' })
const { dados } = useDados()
const { registrar } = useAcoes()
const { avisar } = useAviso()
const lojasNo = (id: string) => dados.value.lojas.filter(l => l.licenca.planoId === id).length
const aberta = ref(false)
const vazio = (): Plano => ({ id: '', nome: '', ativo: true, precoCentavos: 0, periodo: 'mês', recursos: [], limites: { produtos: 20, usuarios: 3, imagens: 5, armazenamentoMb: 300, lojas: 3, categorias: 0, importacao: 0, colecoes: 3, campanhas: 2, promocoes: 2, cupons: 2 } })
const form = ref(vazio())
const preco = ref('')
function abrir(p?: Plano) {
  form.value = p ? { ...p, limites: { ...p.limites }, recursos: [...p.recursos] } : vazio()
  preco.value = p ? escreverPreco(p.precoCentavos) : ''
  aberta.value = true
}
function salvar() {
  const centavos = lerPreco(preco.value)
  if (centavos === null || Number.isNaN(centavos)) return avisar('Digite um preço como 99,90')
  form.value.precoCentavos = centavos
  const atual = dados.value.planos.find(p => p.id === form.value.id)
  if (atual) {
    for (const [l, n] of Object.entries(form.value.limites)) if (atual.limites[l as Limite] !== n) registrar(`Mudou o limite: ${nomesLimites[l as Limite]}`, `Plano ${atual.nome}`, { de: String(atual.limites[l as Limite]), para: String(n) })
    if (atual.precoCentavos !== centavos) registrar('Mudou o preço do plano', atual.nome, { de: formatarPreco(atual.precoCentavos), para: formatarPreco(centavos) })
    Object.assign(atual, form.value)
  }
  else {
    dados.value.planos.push({ ...form.value, id: novoId('pl') })
    registrar('Criou o plano', form.value.nome)
  }
  aberta.value = false
  avisar('Plano salvo')
}
function ativar(p: Plano, valor: boolean) {
  p.ativo = valor
  registrar(valor ? 'Ativou o plano' : 'Desativou o plano', p.nome)
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4"><h1 class="text-3xl">Planos</h1><button class="botao" @click="abrir()">Criar plano</button></div>
    <p class="mt-1 text-nevoa">Nomes, limites e preços de exemplo. Um plano desativado continua valendo para quem já o tem.</p>
    <ul class="mt-6 space-y-4">
      <li v-for="p in dados.planos" :key="p.id" class="cartao p-5">
        <div class="flex items-start justify-between gap-4">
          <div><h2 class="text-xl">{{ p.nome }}</h2><p>{{ formatarPreco(p.precoCentavos) }} por {{ p.periodo }} · {{ contar(lojasNo(p.id), 'loja', 'lojas') }}</p></div>
          <Interruptor :model-value="p.ativo" :rotulo="`Oferecer o plano ${p.nome}`" @update:model-value="ativar(p, $event)" />
        </div>
        <dl class="mt-4 grid grid-cols-2 gap-x-6 gap-y-2 text-sm sm:grid-cols-4">
          <div v-for="(nome, l) in nomesLimites" :key="l"><dt class="text-nevoa">{{ nome }}</dt><dd class="font-medium tabular-nums">{{ formatarNumero(p.limites[l]) }}</dd></div>
        </dl>
        <p class="mt-4 text-sm">Inclui: {{ dados.recursos.filter(r => p.recursos.includes(r.id)).map(r => r.nome).join(', ') || 'nenhuma funcionalidade extra' }}</p>
        <button class="botao-leve mt-4" @click="abrir(p)">Editar</button>
      </li>
    </ul>
    <Janela v-model="aberta" :titulo="form.id ? `Editar ${form.nome}` : 'Criar plano'">
      <form class="mt-4 grid grid-cols-2 gap-4" @submit.prevent="salvar">
        <label class="col-span-2 font-medium">Nome <input v-model="form.nome" required class="campo mt-1"></label>
        <label class="font-medium">Preço em reais <input v-model="preco" required inputmode="decimal" class="campo mt-1"></label>
        <label class="font-medium">Cobrança a cada <select v-model="form.periodo" class="campo mt-1"><option>mês</option><option>trimestre</option><option>ano</option></select></label>
        <label v-for="(nome, l) in nomesLimites" :key="l" class="flex flex-col justify-end text-sm font-medium">{{ nome }} <input v-model.number="form.limites[l]" type="number" min="0" required class="campo mt-1"></label>
        <fieldset class="col-span-2">
          <legend class="font-medium">Funcionalidades</legend>
          <label v-for="r in dados.recursos.filter(r => r.estado === 'ativo')" :key="r.id" class="flex min-h-11 items-center gap-3"><input v-model="form.recursos" type="checkbox" :value="r.id" class="size-4 accent-anil"> {{ r.nome }}</label>
        </fieldset>
        <button class="botao justify-self-start">Salvar</button>
      </form>
    </Janela>
  </div>
</template>
