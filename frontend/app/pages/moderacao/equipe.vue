<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Equipe de moderação' })
const { avisar } = useAviso()
const api = useApi()
const caminho = '/admin/moderadores'
const { data, error, refresh } = await useFetch<Moderador[]>(`/api${caminho}`)

const ocupado = ref(false)
async function enviar(pedido: () => Promise<unknown>) {
  ocupado.value = true
  await pedido()
  await Promise.all([refresh(), atualizarContagens()])
  ocupado.value = false
}
type Convidado = Pick<Moderador, 'nome' | 'email' | 'convitePendente'> & { conviteEnviado: boolean }
function avisarConvite(m: Convidado) {
  if (!m.convitePendente) avisar(`${m.nome} já tem conta e entrou na moderação`)
  else avisar(m.conviteEnviado ? `Convite enviado para ${m.email}` : 'O e-mail não saiu. Use "Reenviar convite" em instantes.')
}
const form = reactive({ nome: '', email: '' })
const adicionar = () => enviar(async () => {
  const r = await api<Convidado>(caminho, { method: 'POST', body: form })
  if (!r) return
  avisarConvite(r)
  Object.assign(form, { nome: '', email: '' })
})
const reenviar = (m: Moderador) => enviar(async () => {
  const r = await api<Convidado>(`${caminho}/${m.id}/convite`, { method: 'POST' })
  if (r) avisarConvite(r)
})
const saindo = ref<Moderador>()
const confirmar = computed({ get: () => !!saindo.value, set: (v) => { if (!v) saindo.value = undefined } })
const remover = () => enviar(async () => {
  const { id, nome } = saindo.value!
  if (await api(`${caminho}/${id}`, { method: 'DELETE' }) !== undefined) avisar(`${nome} saiu da moderação`)
  saindo.value = undefined
})
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Equipe de moderação</h1>
    <p class="mt-2 text-base-content/70">Quem modera trata denúncias e confere produtos, sem acesso à administração. Quem administra a plataforma também modera.</p>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar a equipe. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <ul class="cartao mt-6 divide-y divide-base-300">
      <li v-for="m in data" :key="m.id" class="flex flex-wrap items-center justify-between gap-x-6 gap-y-2 px-5 py-4">
        <div class="min-w-0 flex-1 basis-60">
          <p class="font-medium break-words">{{ m.nome }}<span v-if="m.admin" class="font-normal text-base-content/70"> · administração</span><span v-if="m.convitePendente" class="font-normal text-base-content/70"> · convite pendente</span></p>
          <p class="text-sm break-words text-base-content/70">{{ m.email }}</p>
          <p class="text-sm">{{ contar(m.abertos, 'caso aberto', 'casos abertos') }}<strong v-if="m.atrasados" class="text-error">, {{ contar(m.atrasados, 'atrasado', 'atrasados') }}</strong> · {{ contar(m.encerrados, 'decisão', 'decisões') }} em 30 dias</p>
        </div>
        <div v-if="!m.admin" class="flex flex-wrap gap-4">
          <button v-if="m.convitePendente" class="min-h-11 text-sm link link-primary" :disabled="ocupado" :aria-label="`Reenviar convite para ${m.nome}`" @click="reenviar(m)">Reenviar convite</button>
          <button class="min-h-11 text-sm link link-error" :disabled="ocupado" :aria-label="`Remover ${m.nome}`" @click="saindo = m">Remover</button>
        </div>
      </li>
    </ul>
    <form class="cartao mt-6 p-4 sm:p-5" @submit.prevent="adicionar">
      <h2 class="text-lg">Convidar pessoa</h2>
      <div class="mt-3 grid gap-4 sm:grid-cols-2">
        <label class="font-medium">Nome <input v-model="form.nome" required maxlength="100" class="input w-full mt-1"></label>
        <label class="font-medium">E-mail <input v-model="form.email" type="email" required maxlength="200" class="input w-full mt-1"></label>
      </div>
      <button class="btn btn-primary mt-4" :disabled="ocupado">Convidar</button>
    </form>
    <Janela v-model="confirmar" :titulo="`Remover ${saindo?.nome} da moderação?`">
      <p class="mt-3">O acesso acaba na hora. {{ saindo?.abertos ? `${contar(saindo.abertos, 'caso volta', 'casos voltam')} para a fila. ` : '' }}O que a pessoa já decidiu continua valendo, e a conta dela não é apagada.</p>
      <div class="mt-5 flex gap-3">
        <button class="btn btn-error" :disabled="ocupado" @click="remover">Remover</button>
        <button class="btn" @click="confirmar = false">Cancelar</button>
      </div>
    </Janela>
  </div>
</template>
