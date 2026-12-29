<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Promoções e cupons' })
const { avisar } = useAviso()
const api = useApi()
const [{ data: cupons, error, refresh }, { data: dasLojas, error: semLojas, refresh: recarregar }] = await Promise.all([
  useFetch<CupomDaPlataforma[]>('/api/admin/cupons'), useFetch<DescontosDasLojas>('/api/admin/descontos'),
])
const listas = computed(() => dasLojas.value && [
  { titulo: 'Promoções das lojas', itens: dasLojas.value.promocoes, vazia: 'Nenhuma promoção.' },
  { titulo: 'Cupons das lojas', itens: dasLojas.value.cupons, vazia: 'Nenhum cupom.' },
])

const aberta = ref(false)
const atual = ref<CupomDaPlataforma>()
function abrir(c?: CupomDaPlataforma) {
  atual.value = c
  aberta.value = true
}
async function salvo() {
  aberta.value = false
  avisar(atual.value ? 'Cupom salvo' : 'Cupom criado. As lojas com cupons no plano serão avisadas.')
  await refresh()
}
const ocupado = ref(false)
async function enviar(c: CupomDaPlataforma, method: 'PATCH' | 'DELETE', aviso: string, body?: object) {
  ocupado.value = true
  if (await api(`/admin/cupons/${c.id}`, { method, body }) !== undefined) avisar(aviso)
  await refresh()
  ocupado.value = false
}
const excluindo = ref<CupomDaPlataforma>()
const confirmar = computed({ get: () => !!excluindo.value, set: (v) => { if (!v) excluindo.value = undefined } })
async function excluir() {
  const c = excluindo.value!
  excluindo.value = undefined
  await enviar(c, 'DELETE', 'Cupom excluído')
}
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Promoções e cupons</h1>
    <section class="mt-8">
      <div class="flex flex-wrap items-center justify-between gap-4"><h2 class="text-xl">Cupons da plataforma</h2><button v-if="cupons" class="btn btn-primary" @click="abrir()">Criar cupom</button></div>
      <p class="mt-1 text-sm text-base-content/70">Cada loja com cupons no plano decide se aceita, e paga o desconto que der. O limite de usos soma todas as lojas.</p>
      <Alerta tipo="erro" v-if="error" role="alert" class="mt-3">Não deu para carregar os cupons. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
      <ul v-else class="mt-3 space-y-4">
        <li v-for="c in cupons" :key="c.id" class="cartao p-4 sm:p-5">
          <div class="flex items-start justify-between gap-4">
            <div class="min-w-0">
              <h3 class="text-xl break-words">{{ c.codigo }}</h3>
              <p>{{ descreverDesconto(c) }}</p>
              <p class="mt-1 text-sm break-words text-base-content/70">{{ condicoesCupom(c) }}</p>
            </div>
            <Interruptor v-if="c.situacao !== 'encerrado'" :model-value="c.ativa" :disabled="ocupado" :rotulo="`Cupom ${c.codigo} ligado`" @update:model-value="enviar(c, 'PATCH', $event ? 'Cupom ligado' : 'Cupom pausado', { ativa: $event })" />
          </div>
          <p class="mt-3">{{ situacoesDosDescontos[c.situacao] }}{{ c.situacao === 'agendado' ? `, começa em ${formatarData(c.inicio)}` : '' }} · {{ c.limiteUsos ? `${formatarNumero(c.usos)} de ${contar(c.limiteUsos, 'uso', 'usos')}` : contar(c.usos, 'uso', 'usos') }}</p>
          <p class="mt-1 text-sm break-words">{{ c.lojas.length ? `Lojas que aceitam: ${c.lojas.map(l => `${l.nome} (${contar(l.usos, 'uso', 'usos')})`).join(', ')}` : 'Nenhuma loja aceitou ainda.' }}</p>
          <div class="mt-4 flex flex-wrap gap-3">
            <button class="btn" :disabled="ocupado" :aria-label="`Editar ${c.codigo}`" @click="abrir(c)">Editar</button>
            <button class="btn text-error" :disabled="ocupado" :aria-label="`Excluir ${c.codigo}`" @click="excluindo = c">Excluir</button>
          </div>
        </li>
        <li v-if="!cupons?.length" class="cartao p-4 sm:p-5 text-base-content/70">Nenhum cupom da plataforma.</li>
      </ul>
    </section>
    <Alerta tipo="erro" v-if="semLojas" role="alert" class="mt-8">Não deu para carregar os descontos das lojas. <button class="min-h-11 link link-primary" @click="recarregar()">Tentar de novo</button></Alerta>
    <section v-for="l in listas" :key="l.titulo" class="mt-8">
      <h2 class="text-xl">{{ l.titulo }}</h2>
      <p class="mt-1 text-sm text-base-content/70">Sem os encerrados. A quantidade é limitada pelo plano.<template v-if="l.itens.length === 200"> Mostrando os 200 que acabam antes.</template></p>
      <ul class="cartao mt-3 divide-y divide-base-300">
        <li v-for="(d, i) in l.itens" :key="i" class="flex flex-wrap items-center justify-between gap-x-5 gap-y-1 p-5">
          <div class="min-w-0"><p class="font-medium break-words">{{ d.nome }}</p><p class="text-sm break-words text-base-content/70">{{ [d.loja, descreverDesconto(d), descreverAlcance(d), `${formatarData(d.inicio)} a ${formatarData(d.fim)}`].join(' · ') }}</p></div>
          <span class="text-sm">{{ situacoesDosDescontos[d.situacao] }}</span>
        </li>
        <li v-if="!l.itens.length" class="p-5 text-base-content/70">{{ l.vazia }}</li>
      </ul>
    </section>
    <Janela v-model="aberta" :titulo="atual ? 'Editar cupom da plataforma' : 'Criar cupom da plataforma'">
      <FormCupom :cupom="atual" :lojas-que-aceitam="atual?.lojas.length" @salvo="salvo" />
    </Janela>
    <Janela v-model="confirmar" titulo="Excluir cupom">
      <p class="mt-3">O cupom {{ excluindo?.codigo }} deixa de valer agora em todas as lojas, e a contagem de usos dele se perde. Para guardá-la, prefira pausar.</p>
      <button class="btn btn-error mt-5" @click="excluir">Excluir</button>
    </Janela>
  </div>
</template>
