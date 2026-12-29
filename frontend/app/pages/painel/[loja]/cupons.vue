<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Cupons' })
const { acesso, pode } = useAcesso()
const { avisar } = useAviso()
const api = useApi()
const loja = acesso.value!
const caminho = `/lojas/${loja.id}/cupons`
const { data, error, refresh } = await useFetch<CuponsDaLoja>(`/api${caminho}`)
const podeCriar = computed(() => pode('descontos.gerenciar'))

// Conferência no atendimento
const consulta = reactive({ codigo: '', valor: '', telefone: '' })
const conferido = ref<CupomConferido>()
const ocupado = ref(false)
// O resultado vale só para o que foi digitado.
watch(() => [consulta.codigo, consulta.valor, consulta.telefone], () => { if (conferido.value) conferido.value = { ...conferido.value, problema: conferido.value.problema || 'Confira de novo.' } })
const pedido = () => ({ codigo: consulta.codigo, valorCentavos: lerPreco(consulta.valor) || 0, telefone: consulta.telefone })
async function conferir() {
  ocupado.value = true
  conferido.value = await api<CupomConferido>(`${caminho}/conferir`, { method: 'POST', body: pedido() })
  ocupado.value = false
}
async function usar() {
  ocupado.value = true
  const r = await api<CupomConferido>(`${caminho}/usos`, { method: 'POST', body: pedido() })
  if (r) {
    conferido.value = undefined
    Object.assign(consulta, { codigo: '', valor: '', telefone: '' })
    avisar(`Uso do cupom ${r.codigo} registrado`)
  }
  await refresh()
  ocupado.value = false
}

// Cadastro
const aberta = ref(false)
const atual = ref<CupomGerido>()
function abrir(c?: CupomGerido) {
  atual.value = c
  aberta.value = true
}
async function salvo() {
  aberta.value = false
  avisar('Cupom salvo')
  await refresh()
}
async function enviar(resto: string, method: 'PUT' | 'PATCH' | 'DELETE', aviso: string, body?: object) {
  ocupado.value = true
  if (await api(`${caminho}/${resto}`, { method, body }) !== undefined) avisar(aviso)
  await refresh()
  ocupado.value = false
}
const excluindo = ref<CupomGerido>()
const confirmar = computed({ get: () => !!excluindo.value, set: (v) => { if (!v) excluindo.value = undefined } })
async function excluir() {
  const c = excluindo.value!
  excluindo.value = undefined
  await enviar(c.id, 'DELETE', 'Cupom excluído')
}
const responder = (c: CupomGerido, aceita: boolean) => enviar(`${c.id}/resposta`, 'PUT', aceita ? `A loja aceita o cupom ${c.codigo}` : `A loja não aceita o cupom ${c.codigo}`, { aceita })
const usos = (c: CupomGerido) => c.limiteUsos ? `${formatarNumero(c.usos)} de ${contar(c.limiteUsos, 'uso', 'usos')}` : contar(c.usos, 'uso', 'usos')
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-2xl sm:text-3xl">Cupons</h1>
      <button v-if="podeCriar && data?.limite" class="btn btn-primary" :disabled="data.emUso >= data.limite" @click="abrir()">Criar cupom</button>
    </div>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar os cupons. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <template v-else-if="data">
      <Alerta v-if="!data.limite" class="mt-6">
        {{ data.limite === null ? 'A loja está sem licença.' : 'O plano da loja não inclui cupons.' }}
        <template v-if="data.cupons.length"> Os que existem ficam guardados, mas não valem.</template> Para ter cupons, fale com a plataforma.
      </Alerta>
      <form v-else class="cartao mt-6 p-4 sm:p-5" @submit.prevent="conferir">
        <h2 class="text-xl">Conferir cupom</h2>
        <p class="text-sm text-base-content/70">Use quando alguém apresentar um código. Registrar o uso faz o limite valer.</p>
        <div class="mt-4 grid gap-4 sm:grid-cols-2">
          <label class="font-medium">Código <input v-model="consulta.codigo" required maxlength="30" autocomplete="off" autocapitalize="characters" class="input w-full mt-1 uppercase"></label>
          <label class="font-medium">Valor da compra em reais <input v-model="consulta.valor" required inputmode="decimal" maxlength="15" class="input w-full mt-1"></label>
          <label v-if="conferido?.pedeTelefone" class="font-medium">Telefone da pessoa <input v-model="consulta.telefone" type="tel" required autocomplete="off" maxlength="20" placeholder="(00) 90000-0000" class="input w-full mt-1"></label>
        </div>
        <div aria-live="polite">
          <div v-if="conferido" class="mt-4 space-y-1">
            <p v-if="conferido.problema" class="text-error">{{ conferido.problema }}</p>
            <p v-else class="text-lg font-semibold">Cobrar {{ formatarPreco(conferido.totalCentavos) }} <span class="font-normal">({{ descreverDesconto(conferido) }})</span></p>
            <p v-if="conferido.alcance !== 'loja'" class="break-words">Vale só para: {{ conferido.onde.join(', ') }}. Informe o valor desses produtos.</p>
            <p v-if="conferido.naoAceitam.length" class="break-words">Não aceitam cupons: {{ conferido.naoAceitam.join(', ') }}{{ conferido.naoAceitam.length === 20 ? ' e talvez outros' : '' }}.</p>
            <p v-if="!conferido.comPromocao">Não vale para produtos em promoção.</p>
          </div>
        </div>
        <div class="mt-4 flex flex-wrap gap-3">
          <button :class="conferido && !conferido.problema ? 'btn' : 'btn btn-primary'" :disabled="ocupado">Conferir</button>
          <button v-if="conferido && !conferido.problema" type="button" class="btn btn-primary" :disabled="ocupado" @click="usar">Registrar uso</button>
        </div>
      </form>

      <h2 class="mt-10 text-2xl">Da sua loja</h2>
      <MedidorUso v-if="data.limite" rotulo="Cupons no plano, sem contar os encerrados" :usado="data.emUso" :limite="data.limite" class="cartao mt-4 p-4 sm:p-5" />
      <ul class="mt-4 space-y-4">
        <li v-for="c in data.cupons" :key="c.id" class="cartao p-4 sm:p-5">
          <div class="flex items-start justify-between gap-4">
            <div class="min-w-0">
              <h3 class="text-xl break-words">{{ c.codigo }}</h3>
              <p>{{ descreverDesconto(c) }}</p>
              <p class="mt-1 text-sm break-words text-base-content/70">{{ condicoesCupom(c) }}</p>
              <p v-if="c.naoAceitam" class="text-sm text-base-content/70">{{ contar(c.naoAceitam, 'produto não aceita cupons e fica', 'produtos não aceitam cupons e ficam') }} de fora.</p>
            </div>
            <Interruptor v-if="podeCriar && c.situacao !== 'encerrado'" :model-value="c.ativa" :disabled="ocupado" :rotulo="`Cupom ${c.codigo} ligado`" @update:model-value="enviar(c.id, 'PATCH', $event ? 'Cupom ligado' : 'Cupom pausado', { ativa: $event })" />
          </div>
          <p class="mt-3">{{ situacoesDosDescontos[c.situacao] }}{{ c.situacao === 'agendado' ? `, começa em ${formatarData(c.inicio)}` : '' }} · {{ usos(c) }} · {{ c.publico ? 'Aparece na página da loja' : 'Só para quem tem o código' }}</p>
          <div v-if="podeCriar" class="mt-4 flex flex-wrap gap-3">
            <button class="btn" :disabled="ocupado" :aria-label="`Editar ${c.codigo}`" @click="abrir(c)">Editar</button>
            <button class="btn text-error" :disabled="ocupado" :aria-label="`Excluir ${c.codigo}`" @click="excluindo = c">Excluir</button>
          </div>
        </li>
      </ul>
      <p v-if="!data.cupons.length" class="cartao mt-4 p-5 text-base-content/70">Nenhum cupom próprio ainda.</p>

      <template v-if="data.limite">
        <h2 class="mt-10 text-2xl">Da plataforma</h2>
        <p class="mt-1 text-base-content/70">Valem nas lojas que aceitarem, e cada loja paga o desconto que der. Não ocupam o limite do plano, e os produtos que não aceitam cupons continuam de fora.</p>
        <ul class="mt-4 space-y-4">
          <li v-for="c in data.daPlataforma" :key="c.id" class="cartao flex flex-wrap items-center justify-between gap-4 p-4 sm:p-5">
            <div class="min-w-0">
              <h3 class="text-xl break-words">{{ c.codigo }}</h3>
              <p>{{ descreverDesconto(c) }}</p>
              <p class="mt-1 text-sm break-words text-base-content/70">{{ condicoesCupom(c) }}</p>
              <p class="mt-2">{{ situacoesDosDescontos[c.situacao] }}. {{ c.aceita ? `Sua loja aceita, com ${contar(c.usos, 'uso', 'usos')} aqui.` : c.aceita === null ? 'Sua loja ainda não respondeu.' : 'Sua loja não aceita.' }}</p>
            </div>
            <div v-if="podeCriar" class="flex flex-wrap gap-3">
              <button v-if="!c.aceita" class="btn btn-primary" :disabled="ocupado" :aria-label="`Aceitar ${c.codigo}`" @click="responder(c, true)">Aceitar na loja</button>
              <button v-if="c.aceita !== false" class="btn" :disabled="ocupado" :aria-label="`${c.aceita ? 'Deixar de aceitar' : 'Recusar'} ${c.codigo}`" @click="responder(c, false)">{{ c.aceita ? 'Deixar de aceitar' : 'Recusar' }}</button>
            </div>
          </li>
        </ul>
        <p v-if="!data.daPlataforma.length" class="cartao mt-4 p-5 text-base-content/70">Nenhum cupom da plataforma no momento.</p>
      </template>
    </template>

    <Janela v-model="aberta" :titulo="atual ? 'Editar cupom' : 'Criar cupom'">
      <FormCupom :loja-id="loja.id" :cupom="atual" @salvo="salvo" />
    </Janela>
    <Janela v-model="confirmar" titulo="Excluir cupom">
      <p class="mt-3">O cupom {{ excluindo?.codigo }} deixa de valer agora, e a contagem de usos dele se perde. Para guardá-la, prefira pausar.</p>
      <button class="btn btn-error mt-5" @click="excluir">Excluir</button>
    </Janela>
  </div>
</template>
