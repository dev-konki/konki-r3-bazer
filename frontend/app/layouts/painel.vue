<script setup lang="ts">
const rota = useRoute()
const { dados, loja: acharLoja, temRecurso, plano } = useDados()
const { eu, minhasLojas, pode, naoLidas, avisosDaLoja } = useAcesso()

const admin = computed(() => rota.path.startsWith('/admin'))
const loja = computed(() => acharLoja(String((rota.params as Record<string, string>).loja ?? '')))
const grupos = computed(() => {
  if (admin.value) return secoesDoAdmin
  return loja.value ? secoesDaLoja(loja.value.id) : []
})
const visiveis = computed(() => grupos.value
  .map(g => ({ ...g, itens: g.itens.filter(i => pode(i.permissao)) }))
  .filter(g => g.itens.length))
const ehAtual = (para: string) => para === '/admin' ? rota.path === para : rota.path === para || rota.path.startsWith(`${para}/`)
const atual = computed(() => grupos.value.flatMap(g => g.itens).find(i => ehAtual(i.para)))

const semPermissao = computed(() => !!atual.value && !pode(atual.value.permissao))
const semRecurso = computed(() => !!loja.value && !!atual.value?.recurso && !temRecurso(loja.value, atual.value.recurso))
function contador(i: Secao) {
  if (i.para === '/admin/moderacao') return dados.value.denuncias.filter(d => d.situacao === 'aberta').length
  if (i.para === '/admin/suporte') return dados.value.chamados.filter(c => c.situacao === 'aberto').length
  if (i.para === '/admin/lojas') return dados.value.lojas.filter(l => l.situacao === 'pendente').length
  if (loja.value && i.para.endsWith('/avisos')) return naoLidas(loja.value.id) + avisosDaLoja(loja.value).length
  return 0
}

const atalho = 'flex min-h-11 items-center underline underline-offset-4 md:min-h-9'
const menu = ref(false)
watch(() => rota.path, () => { menu.value = false })
function trocar(e: Event) {
  const secao = rota.path.split('/')[3] ?? 'produtos'
  return navigateTo(`/painel/${(e.target as HTMLSelectElement).value}/${secao}`)
}
</script>

<template>
  <div class="md:grid md:min-h-dvh md:grid-cols-[15rem_1fr]">
    <aside class="border-b border-linha bg-white md:border-r md:border-b-0">
      <div class="flex items-center justify-between gap-4 p-4 md:px-5 md:pt-5">
        <div>
          <NuxtLink :to="admin ? '/admin' : '/painel'" class="font-titulo text-2xl font-bold tracking-tight">{{ dados.configuracoes.nome }}</NuxtLink>
          <p class="text-sm text-nevoa">{{ admin ? 'Administração' : 'Painel do lojista' }}</p>
        </div>
        <button v-if="grupos.length" type="button" class="botao-leve md:hidden" :aria-expanded="menu" aria-controls="menu-painel" @click="menu = !menu">
          {{ menu ? 'Fechar' : atual?.nome ?? 'Menu' }}
        </button>
      </div>
      <div id="menu-painel" class="px-4 pb-5 md:block md:px-3" :class="!menu && 'hidden'">
        <div v-if="loja" class="space-y-3 md:px-2">
          <label class="block text-sm font-medium">Loja
            <select class="campo mt-1" :value="loja.id" @change="trocar">
              <option v-for="l in minhasLojas" :key="l.id" :value="l.id">{{ l.nome }}</option>
            </select>
          </label>
        </div>
        <nav aria-label="Painel">
          <div v-for="g in visiveis" :key="g.nome" class="mt-4">
            <p class="px-3 text-sm text-nevoa">{{ g.nome }}</p>
            <NuxtLink
              v-for="i in g.itens" :key="i.para" :to="i.para" :aria-current="ehAtual(i.para) ? 'page' : undefined"
              class="flex min-h-11 items-center justify-between gap-2 rounded-md px-3 md:min-h-9"
              :class="ehAtual(i.para) ? 'bg-parede font-semibold text-anil' : 'hover:bg-parede'"
            >{{ i.nome }}
              <span v-if="contador(i)" class="rounded-full bg-etiqueta px-2 text-sm font-semibold text-tinta tabular-nums">{{ contador(i) }}</span>
            </NuxtLink>
          </div>
        </nav>
        <div class="mt-6 border-t border-linha px-3 pt-4">
          <p class="font-medium">{{ eu?.nome }}</p>
          <p class="truncate text-sm text-nevoa">{{ eu?.email }}</p>
          <NuxtLink v-if="admin && eu?.lojas.length" to="/painel" :class="atalho">Minhas lojas</NuxtLink>
          <NuxtLink v-if="!admin && eu?.adminPlataforma" to="/admin" :class="atalho">Administração</NuxtLink>
          <NuxtLink to="/" :class="atalho">Ver o site</NuxtLink>
          <form method="post" action="/auth/sair"><button :class="atalho">Sair</button></form>
        </div>
      </div>
    </aside>
    <main class="min-w-0 px-4 py-8 sm:px-8">
      <div class="mx-auto max-w-4xl">
        <p v-if="loja && loja.situacao !== 'ativa'" class="mb-6 rounded-md bg-etiqueta px-4 py-3">Loja {{ nomesSituacaoLoja[loja.situacao].toLowerCase() }}. A página não aparece para os consumidores.</p>
        <div v-if="semPermissao" class="cartao p-8">
          <h1 class="text-2xl">Sem acesso a {{ atual?.nome }}</h1>
          <p class="mt-2 text-nevoa">Você não tem a permissão "{{ nomesPermissoes[atual!.permissao!] }}". O dono pode liberar em Equipe.</p>
        </div>
        <div v-else-if="semRecurso && loja" class="cartao p-8">
          <h1 class="text-2xl">{{ atual?.nome }} não está no plano {{ plano(loja.licenca.planoId)?.nome }}</h1>
          <p class="mt-2 text-nevoa">Compare os planos e peça a mudança. Nada do que você já cadastrou se perde.</p>
          <NuxtLink v-if="pode('loja.editar')" :to="`/painel/${loja.id}/plano`" class="botao mt-5">Ver planos</NuxtLink>
        </div>
        <!-- A página bloqueada continua montada, só que oculta: sem ela, o Nuxt não conclui a próxima navegação. -->
        <div v-show="!semPermissao && !semRecurso"><slot /></div>
      </div>
    </main>
  </div>
</template>
