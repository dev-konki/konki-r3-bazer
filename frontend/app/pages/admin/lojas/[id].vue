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
async function enviar<T>(rota: string, method: 'POST' | 'PUT' | 'PATCH' | 'DELETE', body?: object) {
  ocupado.value = true
  const r = await api<T>(rota, { method, body })
  if (method !== 'DELETE') await refresh()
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
const novo = ref({ nome: '', email: '', excluirAntigo: false })
function abrir() {
  novo.value = { nome: '', email: '', excluirAntigo: false }
  aberta.value = true
}
async function trocar() {
  const antigo = empresa.value.dono.nome
  const r = await enviar<DonoConvidado & { antigoExcluido: boolean }>(`/admin/empresas/${empresa.value.id}/dono`, 'PUT', novo.value)
  if (!r) return
  aberta.value = false
  const conta = !novo.value.excluirAntigo ? '' : r.antigoExcluido ? ` A conta de ${antigo} foi excluída.` : ` A conta de ${antigo} continua, porque tem outra loja.`
  avisar(`Dono trocado.${conta} ${textoConvite(r)}`)
}

const excluindo = ref(false)
const digitado = ref('')
/** Todas as lojas da empresa saem junto, e não só a desta página. */
const lojas = ref<LojaGerida[]>([])
async function abrirExclusao() {
  ocupado.value = true
  const todas = await api<LojaGerida[]>('/admin/lojas')
  ocupado.value = false
  if (!todas) return
  lojas.value = todas.filter(l => l.empresa.id === empresa.value.id)
  digitado.value = ''
  excluindo.value = true
}
const confere = computed(() => digitado.value.trim() === empresa.value.nome)
async function excluir() {
  const { id, nome } = empresa.value
  const r = await enviar<{ pessoas: number }>(`/admin/empresas/${id}`, 'DELETE')
  if (!r) return
  await navigateTo('/admin/lojas')
  avisar(`${nome} foi excluída, com ${contar(r.pessoas, 'conta', 'contas')}.`)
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
        <a :href="`/api/admin/empresas/${empresa.id}/copia`" download class="botao-leve">Baixar cópia dos dados</a>
        <button class="min-h-11 px-2 text-alerta underline underline-offset-4" :disabled="ocupado" @click="abrirExclusao">Excluir empresa</button>
      </div>
    </section>
    <section class="cartao mt-6 p-5">
      <h2 class="text-xl">Dados da loja</h2>
      <dl class="mt-3 grid gap-4 sm:grid-cols-2">
        <div><dt class="text-sm text-nevoa">Endereço da página</dt><dd class="break-all">/lojas/{{ loja.slug }}</dd></div>
        <div><dt class="text-sm text-nevoa">WhatsApp</dt><dd class="tabular-nums">+{{ loja.whatsapp }}</dd></div>
        <div><dt class="text-sm text-nevoa">Endereço</dt><dd>{{ loja.endereco || 'Não informado' }}</dd></div>
      </dl>
      <NuxtLink :to="{ path: '/admin/auditoria', query: { loja: loja.id } }" class="mt-3 inline-flex min-h-11 items-center text-anil underline underline-offset-4">Ver o que mudou na loja</NuxtLink>
    </section>
    <Janela v-model="aberta" titulo="Trocar dono">
      <form class="mt-4 grid gap-4" @submit.prevent="trocar">
        <p class="rounded-md bg-etiqueta px-4 py-3 text-sm">A troca vale para todas as lojas de {{ empresa.nome }}. {{ empresa.dono.nome }} perde o acesso de dono na hora.</p>
        <label class="font-medium">Nome <input v-model="novo.nome" required maxlength="100" class="campo mt-1"></label>
        <label class="font-medium">E-mail <input v-model="novo.email" type="email" required maxlength="200" class="campo mt-1"></label>
        <label class="flex items-start gap-3">
          <input v-model="novo.excluirAntigo" type="checkbox" class="mt-1 size-5 shrink-0 accent-anil">
          <span>Excluir também a conta de {{ empresa.dono.nome }}<span class="block text-sm text-nevoa">Use quando a pessoa pedir para sair da plataforma. A conta só é excluída se ela não tiver outra empresa nem loja.</span></span>
        </label>
        <button class="botao justify-self-start" :disabled="ocupado">Trocar dono</button>
      </form>
    </Janela>
    <Janela v-model="excluindo" :titulo="`Excluir ${empresa.nome}?`">
      <form class="mt-3 grid gap-4" @submit.prevent="excluir">
        <p>Isto apaga de vez, e não dá para desfazer:</p>
        <ul class="list-disc space-y-1 pl-5">
          <li>{{ contar(lojas.length, 'loja', 'lojas') }}: {{ lojas.map(l => l.nome).join(', ') }}</li>
          <li>os produtos, as fotos, as licenças, as faturas e o histórico de alterações</li>
          <li>a conta de {{ empresa.dono.nome }} e as da equipe, menos de quem tem outra empresa ou loja</li>
        </ul>
        <p v-if="lojas.some(l => l.licenciada)" class="rounded-md bg-etiqueta px-4 py-3 text-sm">Há licença em vigor. Ela termina agora, e uma devolução precisa ser combinada por fora.</p>
        <p class="text-sm text-nevoa"><a :href="`/api/admin/empresas/${empresa.id}/copia`" download class="text-anil underline underline-offset-4">Baixe uma cópia dos dados</a> antes, para entregar à empresa e guardar as licenças e as faturas. Para a empresa continuar com outra pessoa, use "Trocar dono".</p>
        <label class="font-medium">Digite <strong>{{ empresa.nome }}</strong> para confirmar <input v-model="digitado" required autocomplete="off" class="campo mt-1"></label>
        <div class="flex flex-wrap gap-3">
          <button class="botao bg-alerta hover:bg-alerta" :disabled="ocupado || !confere">Excluir a empresa</button>
          <button type="button" class="botao-leve" @click="excluindo = false">Cancelar</button>
        </div>
      </form>
    </Janela>
  </div>
</template>
