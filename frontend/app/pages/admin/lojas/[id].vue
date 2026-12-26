<script setup lang="ts">
definePageMeta({ layout: 'painel' })
const { avisar } = useAviso()
const api = useApi()
const caminho = `/admin/lojas/${(useRoute().params as Record<string, string>).id}`
const { data, error, refresh } = await useFetch<LojaGerida>(`/api${caminho}`)
if (!data.value) {
  const achou = error.value?.statusCode !== 404
  throw createError({ statusCode: achou ? 502 : 404, message: achou ? 'Não deu para carregar a loja' : 'Loja não encontrada', fatal: true })
}
const loja = computed(() => data.value!)
const empresa = computed(() => loja.value.empresa)
useHead({ title: () => loja.value.nome })

const ocupado = ref(false)
async function enviar<T>(rota: string, method: 'POST' | 'PUT' | 'PATCH', body?: object) {
  ocupado.value = true
  const r = await api<T>(rota, { method, body })
  await refresh()
  ocupado.value = false
  return r
}
async function ativar(ativa: boolean) {
  if (await enviar(caminho, 'PATCH', { ativa }) !== undefined) avisar(ativa ? 'Loja ativada' : 'Loja desativada. Nada foi apagado.')
}
async function reenviar() {
  const r = await enviar<DonoConvidado>(`/admin/empresas/${empresa.value.id}/convite`, 'POST')
  if (r) avisar(textoConvite(r))
}

const aberta = ref(false)
const novo = ref({ nome: '', email: '' })
function abrir() {
  novo.value = { nome: '', email: '' }
  aberta.value = true
}
async function trocar() {
  const r = await enviar<DonoConvidado>(`/admin/empresas/${empresa.value.id}/dono`, 'PUT', novo.value)
  if (!r) return
  aberta.value = false
  avisar(`Dono trocado. ${textoConvite(r)}`)
}
</script>

<template>
  <div>
    <NuxtLink to="/admin/lojas" class="text-anil underline underline-offset-4">Voltar às lojas</NuxtLink>
    <h1 class="mt-3 text-3xl">{{ loja.nome }}</h1>
    <section class="cartao mt-6 p-5">
      <p class="font-medium">{{ situacaoLoja(loja) }}</p>
      <p class="mt-1 text-sm text-nevoa">Desativar tira a loja da vitrine. O dono continua com acesso ao painel, e nada é apagado.</p>
      <button class="mt-4" :class="loja.ativa ? 'botao-leve' : 'botao'" :disabled="ocupado" @click="ativar(!loja.ativa)">{{ loja.ativa ? 'Desativar loja' : 'Ativar loja' }}</button>
    </section>
    <LojaLicencas :loja-id="loja.id" class="mt-6" @mudou="refresh()" />
    <section class="cartao mt-6 p-5">
      <h2 class="text-xl">Empresa e dono</h2>
      <dl class="mt-3 grid gap-4 sm:grid-cols-2">
        <div><dt class="text-sm text-nevoa">Empresa</dt><dd>{{ empresa.nome }}</dd></div>
        <div>
          <dt class="text-sm text-nevoa">Dono</dt>
          <dd>{{ empresa.dono.nome }}<span class="block text-sm break-all text-nevoa">{{ empresa.dono.email }}</span></dd>
        </div>
      </dl>
      <p v-if="empresa.dono.convitePendente" class="mt-4 text-sm font-medium text-alerta">Ainda não entrou.</p>
      <div class="mt-4 flex flex-wrap gap-3">
        <button v-if="empresa.dono.convitePendente" class="botao-leve" :disabled="ocupado" @click="reenviar">Reenviar convite</button>
        <button class="botao-leve" :disabled="ocupado" @click="abrir">Trocar dono</button>
      </div>
    </section>
    <section class="cartao mt-6 p-5">
      <h2 class="text-xl">Dados da loja</h2>
      <dl class="mt-3 grid gap-4 sm:grid-cols-2">
        <div><dt class="text-sm text-nevoa">Endereço da página</dt><dd class="break-all">/lojas/{{ loja.slug }}</dd></div>
        <div><dt class="text-sm text-nevoa">WhatsApp</dt><dd class="tabular-nums">+{{ loja.whatsapp }}</dd></div>
        <div><dt class="text-sm text-nevoa">Endereço</dt><dd>{{ loja.endereco || 'Não informado' }}</dd></div>
        <div><dt class="text-sm text-nevoa">Cidade</dt><dd>{{ loja.cidade }}, {{ loja.uf }}</dd></div>
      </dl>
    </section>
    <Janela v-model="aberta" titulo="Trocar dono">
      <form class="mt-4 grid gap-4" @submit.prevent="trocar">
        <p class="rounded-md bg-etiqueta px-4 py-3 text-sm">A troca vale para todas as lojas de {{ empresa.nome }}. {{ empresa.dono.nome }} perde o acesso de dono na hora.</p>
        <label class="font-medium">Nome <input v-model="novo.nome" required maxlength="100" class="campo mt-1"></label>
        <label class="font-medium">E-mail <input v-model="novo.email" type="email" required maxlength="200" class="campo mt-1"></label>
        <button class="botao justify-self-start" :disabled="ocupado">Trocar dono</button>
      </form>
    </Janela>
  </div>
</template>
