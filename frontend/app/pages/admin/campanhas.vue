<script setup lang="ts">
import { emDias } from '~/mocks/dados'

definePageMeta({ layout: 'painel' })
useHead({ title: 'Campanhas e destaques' })
const { dados, lojasVisiveis, produtosVisiveis, produto, loja } = useDados()
const { registrar, notificar } = useAcoes()
const { avisar } = useAviso()
const hoje = emDias(0)
/** Produtos indicados, agrupados pela loja que indicou. */
const participantes = (c: Campanha) => dados.value.lojas
  .map(l => ({ loja: l, nomes: c.produtos.map(produto).filter(p => p?.lojaId === l.id).map(p => p!.nome) }))
  .filter(x => x.nomes.length)
const dasLojas = computed(() => dados.value.lojas.flatMap(l => l.campanhas.map(c => ({ ...c, loja: l }))))
const aberta = ref(false)
const vazia = (): CampanhaSite => ({ id: '', titulo: '', texto: '', espaco: 'inicio-topo', inicio: hoje, fim: emDias(30), ativa: true, maximoPorLoja: 4, produtos: [] })
const form = ref(vazia())
function abrir(c?: CampanhaSite) {
  form.value = c ? { ...c } : vazia()
  aberta.value = true
}
function salvar() {
  const atual = dados.value.campanhas.find(c => c.id === form.value.id)
  if (atual) Object.assign(atual, form.value)
  else {
    dados.value.campanhas.push({ ...form.value, id: novoId(`${criarSlug(form.value.titulo) || 'campanha'}-`) })
    for (const l of dados.value.lojas.filter(l => l.situacao === 'ativa'))
      notificar(l.id, `Nova campanha: ${form.value.titulo}`, `De ${formatarData(form.value.inicio)} a ${formatarData(form.value.fim)}. Para participar, indique seus produtos em Campanhas.`)
  }
  registrar(atual ? 'Editou a campanha' : 'Criou a campanha', form.value.titulo)
  aberta.value = false
  avisar(atual ? 'Campanha salva' : 'Campanha criada. As lojas ativas foram avisadas.')
}
function excluir(c: Campanha) {
  dados.value.campanhas = dados.value.campanhas.filter(x => x.id !== c.id)
  registrar('Excluiu a campanha', c.titulo)
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4"><h1 class="text-3xl">Campanhas e destaques</h1><button class="botao" @click="abrir()">Criar campanha</button></div>
    <p class="mt-1 text-nevoa">Você cria as campanhas do site. Cada loja decide se participa e com quais produtos.</p>
    <section v-for="(nome, e) in nomesEspacos" :key="e" class="mt-8">
      <h2 class="text-xl">{{ nome }}</h2>
      <ul class="cartao mt-3 divide-y divide-linha">
        <li v-for="c in dados.campanhas.filter(c => c.espaco === e)" :key="c.id" class="flex flex-wrap items-center gap-x-5 gap-y-2 p-5">
          <div class="min-w-52 flex-1"><p class="font-medium">{{ c.titulo }}</p><p class="text-sm text-nevoa">{{ formatarData(c.inicio) }} a {{ formatarData(c.fim) }} · até {{ contar(c.maximoPorLoja, 'produto', 'produtos') }} por loja</p>
            <details v-if="participantes(c).length" class="text-sm">
              <summary class="flex min-h-11 w-fit cursor-pointer items-center text-anil underline underline-offset-4">{{ contar(participantes(c).length, 'loja', 'lojas') }}, {{ contar(c.produtos.length, 'produto', 'produtos') }}</summary>
              <ul class="space-y-1 pb-2"><li v-for="x in participantes(c)" :key="x.loja.id"><span class="font-medium">{{ x.loja.nome }}:</span> {{ x.nomes.join(', ') }}</li></ul>
            </details>
            <p v-else class="mt-1 text-sm">Nenhuma loja participa ainda. Até lá, não aparece para o consumidor.</p>
          </div>
          <span class="text-sm">{{ situacaoPeriodo(c) }}</span>
          <button class="min-h-11 text-sm text-anil underline underline-offset-4" :aria-label="`Editar ${c.titulo}`" @click="abrir(c)">Editar</button>
          <button class="min-h-11 text-sm text-alerta underline underline-offset-4" :aria-label="`Excluir ${c.titulo}`" @click="excluir(c)">Excluir</button>
          <Interruptor v-model="c.ativa" :rotulo="`Campanha ${c.titulo} ativa`" />
        </li>
        <li v-if="!dados.campanhas.some(c => c.espaco === e)" class="p-5 text-nevoa">Espaço livre.</li>
      </ul>
    </section>
    <section class="mt-8">
      <h2 class="text-xl">Campanhas das lojas</h2>
      <p class="text-sm text-nevoa">Criadas pelas lojas e divulgadas só na página de cada uma.</p>
      <ul class="cartao mt-3 divide-y divide-linha">
        <li v-for="c in dasLojas" :key="c.id" class="flex flex-wrap items-center justify-between gap-x-5 gap-y-1 p-5">
          <div><p class="font-medium">{{ c.titulo }}</p><p class="text-sm text-nevoa">{{ c.loja.nome }} · {{ formatarData(c.inicio) }} a {{ formatarData(c.fim) }} · {{ contar(c.produtos.length, 'produto', 'produtos') }}</p></div>
          <span class="text-sm">{{ situacaoPeriodo(c) }}</span>
        </li>
        <li v-if="!dasLojas.length" class="p-5 text-nevoa">Nenhuma loja criou campanha própria.</li>
      </ul>
    </section>
    <div class="mt-8 grid gap-6 md:grid-cols-2">
      <section class="cartao p-5">
        <h2 class="text-xl">Lojas em destaque</h2>
        <ul class="mt-2 divide-y divide-linha"><li v-for="l in lojasVisiveis" :key="l.id" class="flex min-h-12 items-center justify-between gap-4">{{ l.nome }}<Interruptor v-model="l.destaque" :rotulo="`Destacar ${l.nome}`" /></li></ul>
      </section>
      <section class="cartao p-5">
        <h2 class="text-xl">Produtos em destaque</h2>
        <p class="text-sm text-nevoa">Os quatro primeiros aparecem no início.</p>
        <ul class="mt-2 max-h-96 divide-y divide-linha overflow-y-auto pr-2"><li v-for="p in produtosVisiveis" :key="p.id" class="flex min-h-14 items-center justify-between gap-4"><span>{{ p.nome }} <span class="block text-sm text-nevoa">{{ loja(p.lojaId)?.nome }}</span></span><Interruptor v-model="p.destaquePlataforma" :rotulo="`Destacar ${p.nome}`" /></li></ul>
      </section>
    </div>
    <Janela v-model="aberta" :titulo="form.id ? 'Editar campanha do site' : 'Criar campanha do site'">
      <form class="mt-4 grid grid-cols-2 gap-4" @submit.prevent="salvar">
        <label class="col-span-2 font-medium">Título <input v-model="form.titulo" required maxlength="60" class="campo mt-1"></label>
        <label class="col-span-2 font-medium">Texto <input v-model="form.texto" maxlength="120" class="campo mt-1"></label>
        <label class="col-span-2 font-medium">Espaço <select v-model="form.espaco" class="campo mt-1"><option v-for="(n, e) in nomesEspacos" :key="e" :value="e">{{ n }}</option></select></label>
        <label class="font-medium">Início <input v-model="form.inicio" type="date" required class="campo mt-1"></label>
        <label class="font-medium">Fim <input v-model="form.fim" type="date" required :min="form.inicio" class="campo mt-1"></label>
        <label class="col-span-2 font-medium">Máximo de produtos por loja <input v-model.number="form.maximoPorLoja" type="number" min="1" required class="campo mt-1"></label>
        <p v-if="!form.id" class="col-span-2 text-sm text-nevoa">As lojas ativas recebem um aviso para indicar produtos.</p>
        <button class="botao justify-self-start">Salvar</button>
      </form>
    </Janela>
  </div>
</template>
