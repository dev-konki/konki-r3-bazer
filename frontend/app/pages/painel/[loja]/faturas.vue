<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Faturas' })
const { acesso, pode } = useAcesso()
const { data, error, refresh } = await useFetch<FaturasDaLoja>(`/api/lojas/${acesso.value!.id}/faturas`, { immediate: pode('loja.editar') })
const emAberto = computed(() => data.value?.faturas.find(f => f.situacao === 'aberta' || f.situacao === 'atrasada'))
const { avisar } = useAviso()
const api = useApi()
const abrindo = ref(false)
/** Verdadeiro depois que a loja abriu a página de pagamento, para esperar a confirmação. */
const esperando = ref(false)
const rotaDaFatura = computed(() => `/lojas/${acesso.value!.id}/faturas/${emAberto.value?.id}`)
async function pagar() {
  abrindo.value = true
  // A aba nasce no próprio clique: depois da resposta, o navegador a bloquearia.
  const aba = window.open('', '_blank')
  const r = await api<{ link: string }>(`${rotaDaFatura.value}/pagamento`, { method: 'POST' })
  abrindo.value = false
  if (!r) {
    aba?.close()
    return refresh()
  }
  esperando.value = true
  if (!aba) return navigateTo(r.link, { external: true })
  aba.opener = null
  aba.location.href = r.link
}
/** De volta a esta página, confere na hora. A confirmação também chega sozinha, com a página fechada. */
async function conferir() {
  if (document.visibilityState !== 'visible' || !emAberto.value || !esperando.value) return
  await perguntar()
}
async function perguntar() {
  await $fetch(`/api${rotaDaFatura.value}/conferencia`, { method: 'POST' }).catch(() => {})
  await refresh()
  if (emAberto.value) return
  esperando.value = false
  avisar('Pagamento confirmado')
}
let relogio: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  document.addEventListener('visibilitychange', conferir)
  relogio = setInterval(conferir, 15_000)
  // Quem fechou a página no meio do pagamento já a encontra em dia.
  if (data.value?.online && emAberto.value) void perguntar()
})
onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', conferir)
  clearInterval(relogio)
})
const outras = computed(() => data.value?.faturas.filter(f => f !== emAberto.value) ?? [])
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Faturas</h1>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar as faturas. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <template v-else-if="data">
      <section v-if="emAberto" class="cartao mt-6 p-4 sm:p-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 class="text-xl">Fatura nº {{ emAberto.numero }}</h2>
            <p class="mt-1 font-titulo text-3xl font-semibold">{{ formatarPreco(emAberto.valorCentavos) }}</p>
          </div>
          <SeloFatura :fatura="emAberto" />
        </div>
        <p class="mt-2">Plano {{ emAberto.plano }}, por 1 {{ nomesPeriodos[emAberto.periodoMeses] }}. Vencimento em {{ formatarData(emAberto.vencimento) }}.</p>
        <template v-if="data.online">
          <button class="btn btn-primary mt-5" :disabled="abrindo" @click="pagar">{{ abrindo ? 'Abrindo…' : 'Pagar online' }}</button>
          <p class="mt-2 text-sm text-base-content/70">Abre a página do {{ nomeDoGateway(data.online.gateway) }}, a empresa que recebe os pagamentos, onde você escolhe como pagar. A licença sai assim que o pagamento é confirmado. No boleto, pode levar até 3 dias úteis.</p>
          <Alerta v-if="data.online.testes" class="mt-3 text-sm">Ambiente de testes: nenhum pagamento é de verdade.</Alerta>
          <Alerta v-if="esperando" role="status" class="mt-3 text-sm">Esperando a confirmação do pagamento. Você pode fechar esta página: a licença sai do mesmo jeito.</Alerta>
        </template>
        <template v-if="data.comoPagar || !data.online">
          <h3 class="mt-5 text-lg">{{ data.online ? 'Outra forma de pagar' : 'Como pagar' }}</h3>
          <p class="mt-1 break-words whitespace-pre-line">{{ data.comoPagar || 'Fale com a plataforma para combinar o pagamento.' }}</p>
          <p class="mt-2 text-sm text-base-content/70">Neste caso, a plataforma confere o pagamento e renova a licença.</p>
        </template>
        <p class="mt-4 text-sm text-base-content/70">Pague sempre a partir desta página: não enviamos dados de pagamento por e-mail nem por mensagem.</p>
      </section>
      <p v-else class="cartao mt-6 p-5">Nada a pagar agora. A fatura da renovação aparece aqui antes do fim da licença, e o dono recebe um aviso.</p>
      <section v-if="outras.length" class="cartao mt-6 p-4 sm:p-5">
        <h2 class="text-xl">Anteriores</h2>
        <ul class="mt-2 divide-y divide-base-300">
          <li v-for="f in outras" :key="f.id" class="flex flex-wrap items-center justify-between gap-x-6 gap-y-1 py-3">
            <div>
              <p class="font-medium">Nº {{ f.numero }}, {{ formatarPreco(f.valorCentavos) }}</p>
              <p class="text-sm text-base-content/70">Plano {{ f.plano }}<template v-if="f.licencaInicio && f.licencaFim">, de {{ formatarData(f.licencaInicio) }} a {{ formatarData(f.licencaFim) }}</template></p>
            </div>
            <SeloFatura :fatura="f" />
          </li>
        </ul>
      </section>
    </template>
  </div>
</template>
