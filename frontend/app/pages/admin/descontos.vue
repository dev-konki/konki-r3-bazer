<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Promoções e cupons' })
const { dados, descreverAlcance, temRecurso, loja: acharLoja } = useDados()
const { registrar, notificar } = useAcoes()
const { avisar } = useAviso()

const editando = ref<CupomSite>()
const aberta = ref(false)
function abrir(c?: CupomSite) {
  editando.value = c
  aberta.value = true
}
const codigoEmUso = (codigo: string) =>
  [...dados.value.cupons, ...dados.value.lojas.flatMap(l => l.cupons)].some(c => c.id !== editando.value?.id && c.codigo === codigo)
function salvar(novo: Cupom) {
  const atual = editando.value
  if (atual) Object.assign(atual, novo)
  else {
    dados.value.cupons.push({ ...novo, id: novoId('cs'), lojas: [], usosPorLoja: {} })
    for (const l of dados.value.lojas.filter(l => l.situacao === 'ativa' && temRecurso(l, 'cupons')))
      notificar(l.id, `Novo cupom da plataforma: ${novo.codigo}`, `${descreverDesconto(novo.desconto)}, até ${formatarData(novo.fim)}. Para aceitar na sua loja, abra Cupons.`)
  }
  registrar(atual ? 'Editou o cupom da plataforma' : 'Criou o cupom da plataforma', novo.codigo, { para: descreverDesconto(novo.desconto) })
  aberta.value = false
  avisar(atual ? 'Cupom salvo' : 'Cupom criado. As lojas com cupons no plano foram avisadas.')
}
function excluir(c: CupomSite) {
  dados.value.cupons = dados.value.cupons.filter(x => x.id !== c.id)
  registrar('Excluiu o cupom da plataforma', c.codigo)
  avisar('Cupom excluído')
}
const participantes = (c: CupomSite) => c.lojas.map(id => `${acharLoja(id)?.nome} (${contar(c.usosPorLoja[id] ?? 0, 'uso', 'usos')})`).join(', ')
const promocoes = computed(() => dados.value.lojas.flatMap(l => l.promocoes.map(r => ({ r, loja: l }))))
const cupons = computed(() => dados.value.lojas.flatMap(l => l.cupons.map(c => ({ c, loja: l }))))
</script>

<template>
  <div>
    <h1 class="text-3xl">Promoções e cupons</h1>
    <section class="mt-8">
      <div class="flex flex-wrap items-center justify-between gap-4"><h2 class="text-xl">Cupons da plataforma</h2><button class="botao" @click="abrir()">Criar cupom</button></div>
      <p class="text-sm text-nevoa">Cada loja decide se aceita e paga o desconto que der. O limite de usos soma todas as lojas.</p>
      <ul class="cartao mt-3 divide-y divide-linha">
        <li v-for="c in dados.cupons" :key="c.id" class="flex flex-wrap items-center gap-x-5 gap-y-2 p-5">
          <div class="min-w-52 flex-1">
            <p class="font-medium">{{ c.codigo }}</p>
            <p class="text-sm text-nevoa">{{ descreverDesconto(c.desconto) }} · {{ c.limiteUsos ? `${c.usos} de ${contar(c.limiteUsos, 'uso', 'usos')}` : contar(c.usos, 'uso', 'usos') }} · {{ condicoesCupom(c, descreverAlcance(c)) }}</p>
            <p class="mt-1 text-sm">{{ c.lojas.length ? `Lojas que aceitam: ${participantes(c)}` : 'Nenhuma loja aceitou ainda.' }}</p>
          </div>
          <span class="text-sm">{{ situacaoCupom(c) }}</span>
          <button class="min-h-11 text-sm text-anil underline underline-offset-4" :aria-label="`Editar ${c.codigo}`" @click="abrir(c)">Editar</button>
          <button class="min-h-11 text-sm text-alerta underline underline-offset-4" :aria-label="`Excluir ${c.codigo}`" @click="excluir(c)">Excluir</button>
          <Interruptor v-model="c.ativa" :rotulo="`Cupom ${c.codigo} ativo`" />
        </li>
        <li v-if="!dados.cupons.length" class="p-5 text-nevoa">Nenhum cupom da plataforma.</li>
      </ul>
    </section>
    <section class="mt-8">
      <h2 class="text-xl">Promoções das lojas</h2>
      <p class="text-sm text-nevoa">Para liberar ou limitar, use os planos ou as exceções da loja.</p>
      <ul class="cartao mt-3 divide-y divide-linha">
        <li v-for="{ r, loja } in promocoes" :key="r.id" class="flex flex-wrap items-center justify-between gap-x-5 gap-y-1 p-5">
          <div><p class="font-medium">{{ r.nome }}</p><p class="text-sm text-nevoa">{{ loja.nome }} · {{ descreverDesconto(r.desconto) }} · {{ r.alcance === 'produtos' ? contar(r.produtos.length, 'produto', 'produtos') : descreverAlcance(r) }} · {{ formatarData(r.inicio) }} a {{ formatarData(r.fim) }}</p></div>
          <span class="text-sm">{{ situacaoPeriodo(r) }}</span>
        </li>
        <li v-if="!promocoes.length" class="p-5 text-nevoa">Nenhuma promoção.</li>
      </ul>
    </section>
    <section class="mt-8">
      <h2 class="text-xl">Cupons das lojas</h2>
      <ul class="cartao mt-3 divide-y divide-linha">
        <li v-for="{ c, loja } in cupons" :key="c.id" class="flex flex-wrap items-center justify-between gap-x-5 gap-y-1 p-5">
          <div><p class="font-medium">{{ c.codigo }}</p><p class="text-sm text-nevoa">{{ loja.nome }} · {{ descreverDesconto(c.desconto) }} · {{ contar(c.usos, 'uso', 'usos') }} · {{ condicoesCupom(c, descreverAlcance(c)) }}</p></div>
          <span class="text-sm">{{ situacaoCupom(c) }}</span>
        </li>
        <li v-if="!cupons.length" class="p-5 text-nevoa">Nenhum cupom.</li>
      </ul>
    </section>
    <Janela v-model="aberta" :titulo="editando ? 'Editar cupom da plataforma' : 'Criar cupom da plataforma'">
      <FormCupom :cupom="editando" :produtos="dados.produtos" da-plataforma :codigo-em-uso="codigoEmUso" @salvar="salvar" />
    </Janela>
  </div>
</template>
