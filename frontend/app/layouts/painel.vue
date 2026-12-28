<script setup lang="ts">
const rota = useRoute()
const plataforma = usePlataforma()
/** As lojas fictícias, para as partes que ainda são protótipo. */
const ficticios = __PROTOTIPO__ ? useDados() : null
const { eu, acesso, secoesDe, pode } = useAcesso()
const { data: avisos, refresh: atualizarAvisos } = useAvisosDaLoja()

const area = computed(() => (/^\/(admin|moderacao)(\/|$)/.exec(rota.path)?.[1] ?? 'painel') as 'admin' | 'moderacao' | 'painel')
const nomesDasAreas = { admin: 'Administração', moderacao: 'Moderação', painel: 'Painel do lojista' }
const modera = computed(() => !!eu.value && (eu.value.moderador || eu.value.adminPlataforma))
const { data: casos, refresh: atualizarCasos } = useContagensModeracao(() => modera.value && area.value !== 'painel')
const loja = computed(() => ficticios?.loja(String((rota.params as Record<string, string>).loja ?? '')))
const grupos = computed(() => {
  if (area.value === 'moderacao') return secoesDaModeracao(!!eu.value?.adminPlataforma)
  if (area.value === 'admin') return secoesDoAdmin.map(g => ({ ...g, itens: g.itens.filter(i => i.pronta || __PROTOTIPO__) })).filter(g => g.itens.length)
  return acesso.value ? secoesDaLoja(acesso.value.slug) : []
})
const visiveis = computed(() => acesso.value && area.value === 'painel' ? secoesDe(acesso.value.slug) : grupos.value)
const ehAtual = (para: string) => rota.path === para || rota.path.startsWith(`${para}/`)
const atual = computed(() => grupos.value.flatMap(g => g.itens).find(i => ehAtual(i.para)))

const semPermissao = computed(() => !!atual.value && !pode(atual.value.permissao))
const semRecurso = computed(() => !!loja.value && !!atual.value?.recurso && !ficticios!.temRecurso(loja.value, atual.value.recurso))
function contador(i: Secao) {
  if (i.para === '/moderacao') return casos.value.fila + casos.value.encaminhados
  if (i.para.startsWith('/moderacao/')) return casos.value[i.para.split('/')[2] as keyof ContagensModeracao]
  if (i.para === '/admin/suporte') return ficticios?.dados.value.chamados.filter(c => c.situacao === 'aberto').length
  if (area.value === 'painel' && i.para.endsWith('/avisos')) return avisos.value.length
  return 0
}

const atalho = 'flex min-h-11 items-center underline underline-offset-4 md:min-h-9'
const menu = ref(false)
watch(() => rota.path, () => {
  menu.value = false
  // A pessoa pode ter acabado de resolver algum.
  if (acesso.value) atualizarAvisos()
  else atualizarCasos()
})
function trocar(e: Event) {
  const slug = (e.target as HTMLSelectElement).value
  const itens = secoesDe(slug).flatMap(g => g.itens)
  // Na outra loja, a pessoa pode não ter a mesma parte do painel.
  const igual = itens.find(i => i.para === `/painel/${slug}/${rota.path.split('/')[3]}`)
  return navigateTo((igual ?? itens[0])?.para ?? '/painel')
}
</script>

<template>
  <div class="md:grid md:min-h-dvh md:grid-cols-[15rem_1fr]">
    <aside class="border-b border-linha bg-white md:border-r md:border-b-0">
      <div class="flex items-center justify-between gap-4 p-4 md:px-5 md:pt-5">
        <div>
          <NuxtLink :to="`/${area}`" class="font-titulo text-2xl font-bold tracking-tight">Konki</NuxtLink>
          <p class="text-sm text-nevoa">{{ nomesDasAreas[area] }}</p>
        </div>
        <button v-if="grupos.length" type="button" class="botao-leve md:hidden" :aria-expanded="menu" aria-controls="menu-painel" @click="menu = !menu">
          {{ menu ? 'Fechar' : atual?.nome ?? 'Menu' }}
        </button>
      </div>
      <div id="menu-painel" class="px-4 pb-5 md:block md:px-3" :class="!menu && 'hidden'">
        <div v-if="acesso" class="space-y-3 md:px-2">
          <label class="block text-sm font-medium">Loja
            <select class="campo mt-1" :value="acesso.slug" @change="trocar">
              <option v-for="l in eu?.lojas" :key="l.id" :value="l.slug">{{ l.nome }}</option>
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
          <NuxtLink v-if="area !== 'painel' && eu?.lojas.length" to="/painel" :class="atalho">Minhas lojas</NuxtLink>
          <NuxtLink v-if="area !== 'admin' && eu?.adminPlataforma" to="/admin" :class="atalho">Administração</NuxtLink>
          <NuxtLink v-if="area === 'painel' && modera" to="/moderacao" :class="atalho">Moderação</NuxtLink>
          <a v-if="area === 'painel' && plataforma?.emailAtendimento" :href="`mailto:${plataforma.emailAtendimento}`" :class="atalho">Falar com a plataforma</a>
          <a v-else-if="area === 'painel' && plataforma?.telefone" :href="linkTelefone(plataforma.telefone)" :class="atalho">Falar com a plataforma</a>
          <NuxtLink to="/" :class="atalho">Ver o site</NuxtLink>
          <form method="post" action="/auth/sair"><button :class="atalho">Sair</button></form>
        </div>
      </div>
    </aside>
    <main class="min-w-0 px-4 py-8 sm:px-8">
      <div class="mx-auto max-w-4xl">
        <p v-if="loja && loja.situacao !== 'ativa'" class="mb-6 rounded-md bg-etiqueta px-4 py-3">Loja {{ nomesSituacaoLoja[loja.situacao].toLowerCase() }}. A página não aparece para os clientes.</p>
        <div v-if="semPermissao" class="cartao p-8">
          <h1 class="text-2xl">Sem acesso a {{ atual?.nome }}</h1>
          <p class="mt-2 text-nevoa">Você não tem a permissão "{{ nomesPermissoes[atual!.permissao!] }}". O dono pode liberar em Equipe.</p>
        </div>
        <div v-else-if="semRecurso && loja" class="cartao p-8">
          <h1 class="text-2xl">{{ atual?.nome }} não está no plano {{ ficticios?.plano(loja.licenca.planoId)?.nome }}</h1>
          <p class="mt-2 text-nevoa">Compare os planos e peça a mudança. Nada do que você já cadastrou se perde.</p>
          <NuxtLink v-if="pode('loja.editar')" :to="`/painel/${loja.id}/plano`" class="botao mt-5">Ver planos</NuxtLink>
        </div>
        <!-- A página bloqueada continua montada, só que oculta: sem ela, o Nuxt não conclui a próxima navegação. -->
        <div v-show="!semPermissao && !semRecurso"><slot /></div>
      </div>
    </main>
  </div>
</template>
