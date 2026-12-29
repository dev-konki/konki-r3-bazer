<script setup lang="ts">
const props = defineProps<{ lojaId: string }>()
/** A licença decide se a loja está na vitrine: quem mostra isso precisa recarregar. */
const emit = defineEmits<{ mudou: [] }>()
const { avisar } = useAviso()
const api = useApi()
const caminho = `/admin/lojas/${props.lojaId}/licencas`
const [{ data: licencas, error, refresh }, { data: planos, error: erroPlanos, refresh: recarregarPlanos }, { data: faturas, refresh: recarregarFaturas }] = await Promise.all([
  useFetch<LicencaGerida[]>(`/api${caminho}`), useFetch<PlanoGerido[]>('/api/admin/planos'),
  useFetch<PaginaFaturas>('/api/admin/faturas', { query: { situacao: 'abertas', loja: props.lojaId } }),
])
/** Com ela aberta, a licença nasce do pagamento, e não daqui. */
const fatura = computed(() => faturas.value?.itens[0])
const ultima = computed(() => licencas.value?.[0])
const noAr = computed(() => ultima.value?.situacao === 'vigente' || ultima.value?.situacao === 'tolerancia')
const oferecidos = computed(() => planos.value?.filter(p => p.ativo || (noAr.value && p.id === ultima.value?.planoId)) ?? [])

const ocupado = ref(false)
async function enviar(rota: string, method: 'POST' | 'PATCH' | 'DELETE', aviso: string, body?: object) {
  ocupado.value = true
  const certo = await api(rota, { method, body }) !== undefined
  await Promise.all([refresh(), recarregarFaturas()])
  ocupado.value = false
  if (certo) avisar(aviso)
  emit('mudou')
  return certo
}

const contratando = ref(false)
const contrato = ref({ planoId: '', inicio: '' })
const escolhido = computed(() => oferecidos.value.find(p => p.id === contrato.value.planoId))
function abrirContrato() {
  contrato.value = { planoId: noAr.value ? ultima.value!.planoId : '', inicio: noAr.value ? '' : hojeNoBrasil() }
  contratando.value = true
}
async function contratar() {
  if (await enviar(caminho, 'POST', noAr.value ? 'Licença renovada' : 'Licença contratada', contrato.value)) contratando.value = false
}

const ajustando = ref(false)
const ajuste = ref({ fim: '', diasTolerancia: 0 })
function abrirAjuste(l: LicencaGerida) {
  ajuste.value = { fim: l.fim, diasTolerancia: l.diasTolerancia }
  ajustando.value = true
}
async function ajustar() {
  if (await enviar(`/admin/licencas/${ultima.value!.id}`, 'PATCH', 'Licença ajustada', ajuste.value)) ajustando.value = false
}
const nomes = { futura: 'Ainda não começou', encerrada: 'Encerrada' }
</script>

<template>
  <section class="cartao p-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2 class="text-xl">Licença</h2>
      <button v-if="licencas && planos && ultima?.situacao !== 'futura' && !fatura" class="btn btn-primary" :disabled="ocupado" @click="abrirContrato">{{ noAr ? 'Renovar sem fatura' : 'Contratar sem fatura' }}</button>
    </div>
    <p v-if="fatura" class="mt-3 flex flex-wrap items-center gap-3">Fatura nº {{ fatura.numero }}, de {{ formatarPreco(fatura.valorCentavos) }} <SeloFatura :fatura="fatura" /></p>
    <NuxtLink :to="{ path: '/admin/faturas', query: { loja: lojaId } }" class="inline-flex min-h-11 items-center link link-primary">{{ fatura ? 'Registrar pagamento ou ver as faturas' : 'Emitir ou ver as faturas' }}</NuxtLink>
    <Alerta tipo="erro" v-if="error || erroPlanos" role="alert" class="mt-3">Não deu para carregar as licenças. <button class="min-h-11 link link-primary" @click="refresh(); recarregarPlanos()">Tentar de novo</button></Alerta>
    <p v-else-if="!licencas?.length" class="mt-2 text-base-content/70">Nenhuma licença ainda. A loja vai para a vitrine quando a primeira começar.</p>
    <ul class="mt-2 divide-y divide-base-300">
      <li v-for="l in licencas" :key="l.id" class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 py-4">
        <div>
          <p class="font-medium">{{ l.plano }}, {{ precoPorPeriodo(l) }}</p>
          <p class="text-sm text-base-content/70">De {{ formatarData(l.inicio) }} a {{ formatarData(l.fim) }}, com {{ contar(l.diasTolerancia, 'dia', 'dias') }} de tolerância</p>
          <SeloLicenca v-if="l.situacao === 'vigente' || l.situacao === 'tolerancia'" :licenca="{ ...l, suspensa: false }" class="mt-2" />
          <p v-else class="mt-1 text-sm">{{ nomes[l.situacao] }}</p>
        </div>
        <div class="flex gap-2">
          <button v-if="l.ultima" class="btn" :disabled="ocupado" @click="abrirAjuste(l)">Ajustar</button>
          <button v-if="l.podeDesfazer" class="btn" :disabled="ocupado" @click="enviar(`/admin/licencas/${l.id}`, 'DELETE', 'Licença desfeita')">Desfazer</button>
        </div>
      </li>
    </ul>
    <Janela v-model="contratando" :titulo="noAr ? 'Renovar licença' : 'Contratar plano'">
      <form class="mt-4 grid gap-4" @submit.prevent="contratar">
        <label class="font-medium">Plano
          <select v-model="contrato.planoId" required class="select w-full mt-1">
            <option value="" disabled>Escolha</option>
            <option v-for="p in oferecidos" :key="p.id" :value="p.id">{{ p.nome }}, {{ precoPorPeriodo(p) }}</option>
          </select>
        </label>
        <label v-if="!noAr" class="font-medium">Início <input v-model="contrato.inicio" type="date" required class="input w-full mt-1"></label>
        <p v-else-if="ultima">Começa em {{ formatarData(diaSeguinte(ultima.fim)) }}, logo depois da atual.</p>
        <p v-if="escolhido" class="text-sm text-base-content/70">Vale por 1 {{ nomesPeriodos[escolhido.periodoMeses] }}, com até {{ contar(escolhido.limiteProdutos, 'produto publicado', 'produtos publicados') }}, {{ contar(escolhido.limiteUsuarios, 'usuário', 'usuários') }} além do dono, {{ escolhido.limitePromocoes ? contar(escolhido.limitePromocoes, 'promoção', 'promoções') : 'sem promoções' }}, {{ escolhido.limiteCupons ? contar(escolhido.limiteCupons, 'cupom', 'cupons') : 'sem cupons' }}, {{ escolhido.limiteCampanhas ? contar(escolhido.limiteCampanhas, 'campanha própria', 'campanhas próprias') : 'sem campanhas próprias' }}, {{ escolhido.limiteColecoes ? contar(escolhido.limiteColecoes, 'coleção', 'coleções') : 'sem coleções' }} e {{ escolhido.limiteBanners ? contar(escolhido.limiteBanners, 'banner', 'banners') : 'sem banners' }}. O preço fica garantido até o fim desta licença.</p>
        <button class="btn btn-primary justify-self-start" :disabled="ocupado">{{ noAr ? 'Renovar' : 'Contratar' }}</button>
      </form>
    </Janela>
    <Janela v-model="ajustando" titulo="Ajustar licença">
      <form class="mt-4 grid gap-4 sm:grid-cols-2" @submit.prevent="ajustar">
        <label class="font-medium">Último dia <input v-model="ajuste.fim" type="date" required :min="ultima?.inicio" class="input w-full mt-1"></label>
        <label class="font-medium">Dias de tolerância <input v-model.number="ajuste.diasTolerancia" type="number" min="0" max="30" required class="input w-full mt-1"></label>
        <p class="text-sm text-base-content/70 sm:col-span-2">Depois do último dia e da tolerância, a loja sai da vitrine. Nada é apagado.</p>
        <button class="btn btn-primary justify-self-start" :disabled="ocupado">Salvar</button>
      </form>
    </Janela>
  </section>
</template>
