<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Equipe' })
const loja = useLojaDoPainel()
const { dados, uso } = useDados()
const { avisar } = useAviso()
const { registrar } = useAcoes()
const dono = computed(() => dados.value.empresas.find(e => e.id === loja.empresaId))
const cheio = computed(() => uso(loja).usuarios >= uso(loja).limiteUsuarios)
const permissoes = Object.entries(nomesPermissoes) as [Permissao, string][]

function mudar(m: Membro, p: Permissao, ligada: boolean) {
  registrar(`${ligada ? 'Liberou' : 'Retirou'}: ${nomesPermissoes[p]}`, m.nome, { lojaId: loja.id })
  m.permissoes = ligada ? [...m.permissoes, p] : m.permissoes.filter(x => x !== p)
}
function mudarPerfil(m: Membro, cargo: string) {
  registrar('Mudou o perfil', m.nome, { lojaId: loja.id, de: m.cargo, para: cargo })
  m.cargo = cargo
  m.permissoes = [...perfisEquipe[cargo]!]
}
function remover(m: Membro) {
  loja.equipe = loja.equipe.filter(x => x.id !== m.id)
  registrar('Removeu da equipe', m.nome, { lojaId: loja.id })
}
const perfis = Object.keys(perfisEquipe)
const form = reactive({ nome: '', email: '', cargo: perfis[1]! })
function adicionar() {
  if (cheio.value) return
  loja.equipe.push({ id: novoId('m'), ...form, permissoes: [...perfisEquipe[form.cargo]!], bloqueado: false, convitePendente: true })
  registrar('Convidou para a equipe', form.nome, { lojaId: loja.id })
  avisar(`Convite para ${form.nome} criado. No protótipo nenhum e-mail é enviado.`)
  Object.assign(form, { nome: '', email: '' })
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Equipe</h1>
    <div class="cartao mt-6 p-5">
      <MedidorUso rotulo="Usuários da equipe" :usado="uso(loja).usuarios" :limite="uso(loja).limiteUsuarios" />
    </div>
    <ul class="mt-4 space-y-4">
      <li class="cartao p-5">
        <h2 class="text-lg">{{ dono?.dono }}</h2>
        <p class="text-sm text-nevoa">Dono, com acesso total a todas as lojas da empresa. Não conta no limite.</p>
      </li>
      <li v-for="m in loja.equipe" :key="m.id" class="cartao p-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 class="text-lg">{{ m.nome }}</h2>
            <p class="text-sm text-nevoa">{{ m.cargo }} · {{ m.email }}<template v-if="m.convitePendente"> · convite pendente</template><strong v-if="m.bloqueado" class="text-alerta"> · bloqueado pela plataforma</strong></p>
          </div>
          <button class="botao-leve" :aria-label="`Remover ${m.nome}`" @click="remover(m)">Remover</button>
        </div>
        <label class="mt-4 block max-w-xs text-sm font-medium">Perfil
          <select class="campo mt-1" :value="perfis.includes(m.cargo) ? m.cargo : ''" @change="mudarPerfil(m, ($event.target as HTMLSelectElement).value)">
            <option value="" disabled>{{ perfis.includes(m.cargo) ? 'Escolha' : `${m.cargo}, personalizado` }}</option>
            <option v-for="c in perfis" :key="c">{{ c }}</option>
          </select>
        </label>
        <div class="mt-4 grid gap-x-8 sm:grid-cols-2">
          <div v-for="[p, nome] in permissoes" :key="p" class="flex min-h-11 items-center justify-between gap-4">
            <span>{{ nome }}</span>
            <Interruptor :model-value="m.permissoes.includes(p)" :rotulo="`${nome}: ${m.nome}`" @update:model-value="mudar(m, p, $event)" />
          </div>
        </div>
      </li>
    </ul>
    <form class="cartao mt-6 p-5" @submit.prevent="adicionar">
      <h2 class="text-lg">Convidar pessoa</h2>
      <p v-if="cheio" class="mt-2">A equipe chegou ao limite do plano. Remova alguém ou mude de plano.</p>
      <template v-else>
        <div class="mt-3 grid gap-4 sm:grid-cols-3">
          <label class="font-medium">Nome <input v-model="form.nome" required class="campo mt-1"></label>
          <label class="font-medium">E-mail <input v-model="form.email" type="email" required class="campo mt-1"></label>
          <label class="font-medium">Perfil <select v-model="form.cargo" class="campo mt-1"><option v-for="c in perfis" :key="c">{{ c }}</option></select></label>
        </div>
        <button class="botao mt-4">Convidar</button>
      </template>
    </form>
  </div>
</template>
