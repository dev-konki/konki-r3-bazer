<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Usuários' })
const { dados, uso, empresa } = useDados()
const { registrar } = useAcoes()
const { avisar } = useAviso()
const abas = { equipes: 'Donos e equipes', administradores: 'Administradores', consumidores: 'Consumidores' }
const aba = ref<keyof typeof abas>('equipes')
const busca = ref('')
const lojaId = ref('')
const acha = (...t: string[]) => semAcento(t.join(' ')).includes(semAcento(busca.value.trim()))
const donos = computed(() => dados.value.empresas.filter(e => acha(e.dono, e.email) && (!lojaId.value || dados.value.lojas.find(l => l.id === lojaId.value)?.empresaId === e.id)))
const membros = computed(() => dados.value.lojas.filter(l => !lojaId.value || l.id === lojaId.value).flatMap(l => l.equipe.map(m => ({ m, l }))).filter(({ m }) => acha(m.nome, m.email)))
const administradores = computed(() => dados.value.administradores.filter(a => acha(a.nome, a.email)))
const consumidores = computed(() => dados.value.consumidores.filter(c => acha(c.nome, c.email)))

function bloquear(u: { nome: string, bloqueado: boolean }, loja?: string) {
  u.bloqueado = !u.bloqueado
  registrar(u.bloqueado ? 'Bloqueou o usuário' : 'Desbloqueou o usuário', u.nome, { lojaId: loja })
  avisar(`${u.nome} ${u.bloqueado ? 'sem acesso' : 'com acesso liberado'}`)
}
function redefinir(nome: string, loja?: string) {
  registrar('Redefiniu o acesso', nome, { lojaId: loja })
  dados.value.sessoes = dados.value.sessoes.filter(s => s.usuario !== nome)
  avisar(`Sessões de ${nome} encerradas. Aqui enviaríamos o link de nova senha.`)
}
const aberta = ref(false)
const perfis = computed(() => aba.value === 'administradores' ? ['Administrador', 'Moderação', 'Suporte'] : Object.keys(perfisEquipe))
interface Edicao { alvo?: Membro | Administrador, nome: string, email: string, perfil: string, lojaId: string }
const form = ref<Edicao>({ nome: '', email: '', perfil: '', lojaId: '' })
function abrir(alvo?: Membro | Administrador, loja = '') {
  const perfil = alvo ? ('papel' in alvo ? alvo.papel : alvo.cargo) : perfis.value[1]!
  form.value = { alvo, nome: alvo?.nome ?? '', email: alvo?.email ?? '', perfil, lojaId: loja || dados.value.lojas[0]!.id }
  aberta.value = true
}
function salvar() {
  const { alvo, nome, email, perfil } = form.value
  const loja = dados.value.lojas.find(l => l.id === form.value.lojaId)!
  const ehAdmin = aba.value === 'administradores'
  if (alvo) {
    Object.assign(alvo, { nome, email })
    if ('papel' in alvo) alvo.papel = perfil as Administrador['papel']
    else if (alvo.cargo !== perfil) Object.assign(alvo, { cargo: perfil, permissoes: [...perfisEquipe[perfil]!] })
  }
  else if (ehAdmin) dados.value.administradores.push({ id: novoId('ad'), nome, email, papel: perfil as Administrador['papel'], bloqueado: false })
  else {
    if (uso(loja).usuarios >= uso(loja).limiteUsuarios) return avisar(`A equipe da ${loja.nome} está no limite do plano.`)
    loja.equipe.push({ id: novoId('m'), nome, email, cargo: perfil, permissoes: [...perfisEquipe[perfil]!], bloqueado: false, convitePendente: true })
  }
  registrar(alvo ? 'Editou o usuário' : 'Criou o usuário', nome, ehAdmin ? {} : { lojaId: loja.id })
  aberta.value = false
  avisar('Usuário salvo')
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4"><h1 class="text-3xl">Usuários</h1><button v-if="aba !== 'consumidores'" class="botao" @click="abrir()">Criar usuário</button></div>
    <div class="mt-6 flex flex-wrap gap-2" role="group" aria-label="Tipo de usuário">
      <button v-for="(nome, a) in abas" :key="a" :aria-pressed="aba === a" class="min-h-11 rounded-md border px-4" :class="aba === a ? 'border-tinta bg-tinta text-white' : 'border-linha bg-white hover:border-tinta'" @click="aba = a">{{ nome }}</button>
    </div>
    <div class="mt-4 grid gap-3 sm:grid-cols-[1fr_14rem]">
      <input v-model="busca" type="search" class="campo" placeholder="Nome ou e-mail" aria-label="Buscar usuários">
      <select v-if="aba === 'equipes'" v-model="lojaId" class="campo" aria-label="Loja"><option value="">Todas as lojas</option><option v-for="l in dados.lojas" :key="l.id" :value="l.id">{{ l.nome }}</option></select>
    </div>
    <ul class="cartao mt-4 divide-y divide-linha">
      <template v-if="aba === 'equipes'">
        <LinhaUsuario v-for="e in donos" :key="e.id" :nome="e.dono" :detalhe="`Dono, ${e.nome} · ${e.email}`" @redefinir="redefinir(e.dono)" />
        <LinhaUsuario v-for="{ m, l } in membros" :key="m.id" :nome="m.nome" :detalhe="`${m.cargo}, ${l.nome} · ${m.email}`" :bloqueado="m.bloqueado" editavel @editar="abrir(m, l.id)" @bloquear="bloquear(m, l.id)" @redefinir="redefinir(m.nome, l.id)" />
      </template>
      <template v-else-if="aba === 'administradores'">
        <LinhaUsuario v-for="(a, i) in administradores" :key="a.id" :nome="a.nome" :detalhe="`${a.papel} · ${a.email}`" :bloqueado="i ? a.bloqueado : undefined" editavel @editar="abrir(a)" @bloquear="bloquear(a)" @redefinir="redefinir(a.nome)" />
      </template>
      <template v-else>
        <LinhaUsuario v-for="c in consumidores" :key="c.id" :nome="c.nome" :detalhe="[c.cidade, c.email].filter(Boolean).join(' · ')" :bloqueado="c.bloqueado" @bloquear="bloquear(c)" @redefinir="redefinir(c.nome)" />
      </template>
    </ul>
    <Janela v-model="aberta" :titulo="form.alvo ? 'Editar usuário' : 'Criar usuário'">
      <form class="mt-4 space-y-4" @submit.prevent="salvar">
        <label class="block font-medium">Nome <input v-model="form.nome" required class="campo mt-1"></label>
        <label class="block font-medium">E-mail <input v-model="form.email" type="email" required class="campo mt-1"></label>
        <label v-if="aba === 'equipes' && !form.alvo" class="block font-medium">Loja <select v-model="form.lojaId" class="campo mt-1"><option v-for="l in dados.lojas" :key="l.id" :value="l.id">{{ l.nome }}, {{ empresa(l.empresaId)?.nome }}</option></select></label>
        <label class="block font-medium">Perfil <select v-model="form.perfil" class="campo mt-1"><option v-if="!perfis.includes(form.perfil)">{{ form.perfil }}</option><option v-for="p in perfis" :key="p">{{ p }}</option></select></label>
        <button class="botao">Salvar</button>
      </form>
    </Janela>
  </div>
</template>
