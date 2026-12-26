<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Equipe' })
const { eu, acesso, pode } = useAcesso()
const { avisar } = useAviso()
const api = useApi()
const permissoes = Object.entries(nomesPermissoes) as [Permissao, string][]
const perfis = Object.keys(perfisEquipe)

const caminho = `/lojas/${acesso.value!.id}/equipe`
const { data: equipe, error, refresh } = await useFetch<Equipe>(`/api${caminho}`, { immediate: pode('equipe.gerenciar') })
const cheio = computed(() => !!equipe.value && equipe.value.membros.length >= equipe.value.limite)
/** Quem não é dono só mexe em quem tem no máximo as mesmas permissões, e nunca em si. */
const mexe = (m: Membro) => m.id !== eu.value?.id && m.permissoes.every(p => pode(p))

const ocupado = ref(false)
async function enviar(pedido: () => Promise<unknown>) {
  ocupado.value = true
  await pedido()
  // Também depois de uma recusa, para a tela voltar ao que está gravado.
  await refresh()
  ocupado.value = false
}
const mudar = (m: Membro, mudanca: Partial<Pick<Membro, 'cargo' | 'permissoes' | 'bloqueado'>>) =>
  enviar(() => api(`${caminho}/${m.id}`, { method: 'PATCH', body: mudanca }))
const mudarPerfil = (m: Membro, cargo: string) => mudar(m, { cargo, permissoes: perfisEquipe[cargo] })
const mudarPermissao = (m: Membro, p: Permissao, ligada: boolean) =>
  mudar(m, { permissoes: ligada ? [...m.permissoes, p] : m.permissoes.filter(x => x !== p) })
const remover = (m: Membro) => enviar(async () => {
  if (await api(`${caminho}/${m.id}`, { method: 'DELETE' }) !== undefined) avisar(`${m.nome} saiu da equipe`)
})

type Convidado = Membro & { conviteEnviado: boolean }
function avisarConvite(m: Convidado) {
  if (!m.convitePendente) avisar(`${m.nome} já tem conta e entrou na equipe`)
  else avisar(m.conviteEnviado ? `Convite enviado para ${m.email}` : 'O e-mail não saiu. Use "Reenviar convite" em instantes.')
}
const reenviar = (m: Membro) => enviar(async () => {
  const r = await api<Convidado>(`${caminho}/${m.id}/convite`, { method: 'POST' })
  if (r) avisarConvite(r)
})
const form = reactive({ nome: '', email: '', cargo: perfis[1]! })
const adicionar = () => enviar(async () => {
  const r = await api<Convidado>(caminho, { method: 'POST', body: { ...form, permissoes: perfisEquipe[form.cargo] } })
  if (!r) return
  avisarConvite(r)
  Object.assign(form, { nome: '', email: '' })
})
</script>

<template>
  <div>
    <h1 class="text-3xl">Equipe</h1>
    <p v-if="error" role="alert" class="cartao mt-6 p-8">Não deu para carregar a equipe. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <template v-if="equipe">
      <div class="cartao mt-6 p-5">
        <MedidorUso rotulo="Usuários da equipe" :usado="equipe.membros.length" :limite="equipe.limite" />
      </div>
      <ul class="mt-4 space-y-4">
        <li class="cartao p-5">
          <h2 class="text-lg">{{ equipe.dono }}</h2>
          <p class="text-sm text-nevoa">Dono, com acesso total a todas as lojas da empresa. Não conta no limite.</p>
        </li>
        <li v-for="m in equipe.membros" :key="m.id" class="cartao p-5">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div>
              <h2 class="text-lg">{{ m.nome }}</h2>
              <p class="text-sm text-nevoa">{{ m.cargo }} · {{ m.email }}<template v-if="m.convitePendente"> · convite pendente</template><strong v-if="m.bloqueado" class="text-alerta"> · bloqueado</strong></p>
            </div>
            <div v-if="mexe(m)" class="flex flex-wrap gap-2">
              <button v-if="m.convitePendente" class="botao-leve" :disabled="ocupado" :aria-label="`Reenviar convite para ${m.nome}`" @click="reenviar(m)">Reenviar convite</button>
              <button class="botao-leve" :disabled="ocupado" :aria-label="`${m.bloqueado ? 'Desbloquear' : 'Bloquear'} ${m.nome}`" @click="mudar(m, { bloqueado: !m.bloqueado })">{{ m.bloqueado ? 'Desbloquear' : 'Bloquear' }}</button>
              <button class="botao-leve text-alerta" :disabled="ocupado" :aria-label="`Remover ${m.nome}`" @click="remover(m)">Remover</button>
            </div>
          </div>
          <label class="mt-4 block max-w-xs text-sm font-medium">Perfil
            <select class="campo mt-1" :disabled="ocupado || !mexe(m)" :value="perfis.includes(m.cargo) ? m.cargo : ''" @change="mudarPerfil(m, ($event.target as HTMLSelectElement).value)">
              <option value="" disabled>{{ perfis.includes(m.cargo) ? 'Escolha' : `${m.cargo}, personalizado` }}</option>
              <option v-for="c in perfis" :key="c">{{ c }}</option>
            </select>
          </label>
          <div class="mt-4 grid gap-x-8 sm:grid-cols-2">
            <div v-for="[p, nome] in permissoes" :key="p" class="flex min-h-11 items-center justify-between gap-4">
              <span>{{ nome }}</span>
              <Interruptor :model-value="m.permissoes.includes(p)" :disabled="ocupado || !mexe(m) || !pode(p)" :rotulo="`${nome}: ${m.nome}`" @update:model-value="mudarPermissao(m, p, $event)" />
            </div>
          </div>
        </li>
      </ul>
      <form class="cartao mt-6 p-5" @submit.prevent="adicionar">
        <h2 class="text-lg">Convidar pessoa</h2>
        <p v-if="!equipe?.licenciada" class="mt-2">A loja está sem licença. Para convidar, fale com a plataforma.</p>
        <p v-else-if="cheio" class="mt-2">A equipe chegou ao limite do plano. Remova alguém ou mude de plano.</p>
        <template v-else>
          <div class="mt-3 grid gap-4 sm:grid-cols-3">
            <label class="font-medium">Nome <input v-model="form.nome" required class="campo mt-1"></label>
            <label class="font-medium">E-mail <input v-model="form.email" type="email" required class="campo mt-1"></label>
            <label class="font-medium">Perfil <select v-model="form.cargo" class="campo mt-1"><option v-for="c in perfis" :key="c">{{ c }}</option></select></label>
          </div>
          <button class="botao mt-4" :disabled="ocupado">Convidar</button>
        </template>
      </form>
    </template>
  </div>
</template>
