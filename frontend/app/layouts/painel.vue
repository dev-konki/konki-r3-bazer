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
const ehAtual = (i: Pick<Secao, 'para' | 'exata'>) => rota.path.replace(/\/$/, '') === i.para || !i.exata && rota.path.startsWith(`${i.para}/`)
const atual = computed(() => grupos.value.flatMap(g => g.itens).find(ehAtual))

const semPermissao = computed(() => !!atual.value && !pode(atual.value.permissao))
const semRecurso = computed(() => !!loja.value && !!atual.value?.recurso && !ficticios!.temRecurso(loja.value, atual.value.recurso))
function contador(i: Secao) {
  if (i.para === '/moderacao') return casos.value.fila + casos.value.encaminhados
  if (i.para.startsWith('/moderacao/')) return casos.value[i.para.split('/')[2] as keyof ContagensModeracao]
  if (i.para === '/admin/suporte') return ficticios?.dados.value.chamados.filter(c => c.situacao === 'aberto').length
  if (area.value === 'painel' && i.para.endsWith('/avisos')) return avisos.value.length
  return 0
}

/** No celular: o que mais se usa em cada área. O resto fica no menu. */
const atalhos = computed(() => {
  const nomes = { painel: ['Início', 'Produtos', 'Avisos'], admin: ['Início', 'Lojas', 'Faturas', 'Moderação'], moderacao: ['Fila', 'Meus casos', 'Conferir produtos'] }[area.value]
  return visiveis.value.flatMap(g => g.itens).filter(i => nomes.includes(i.nome)).sort((a, b) => nomes.indexOf(a.nome) - nomes.indexOf(b.nome))
})
const nomeCurto = (nome: string) => ({ 'Meus casos': 'Meus', 'Conferir produtos': 'Conferir' })[nome] ?? nome
const cadastro = computed(() => area.value === 'painel' && acesso.value && pode('produtos.editar') ? `/painel/${acesso.value.slug}/produtos/novo` : '')

const atalho = 'flex min-h-11 items-center link lg:min-h-9'
const menu = ref(false)
/** Na tela larga o menu está sempre à vista: aberto ali, deixaria a página inerte. */
function fecharNaLarga(e: MediaQueryListEvent) { if (e.matches) menu.value = false }
const fecharNoEsc = (e: KeyboardEvent) => { if (e.key === 'Escape') menu.value = false }
let larga: MediaQueryList | undefined
onMounted(() => {
  larga = matchMedia('(min-width: 64rem)')
  larga.addEventListener('change', fecharNaLarga)
  addEventListener('keydown', fecharNoEsc)
})
onBeforeUnmount(() => {
  larga?.removeEventListener('change', fecharNaLarga)
  removeEventListener('keydown', fecharNoEsc)
})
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
  <div class="drawer min-h-dvh bg-base-200 lg:drawer-open">
    <input id="menu-aberto" v-model="menu" type="checkbox" class="drawer-toggle" tabindex="-1" aria-hidden="true">
    <div class="drawer-content" :inert="menu">
      <header class="navbar sticky top-0 z-20 min-h-14 gap-3 border-b border-base-300 bg-base-100 px-4 py-1 lg:hidden">
        <div class="min-w-0 flex-1">
          <p class="truncate font-titulo text-lg leading-tight font-bold">{{ acesso?.nome ?? 'Konki' }}</p>
          <p class="truncate text-xs text-base-content/70">{{ nomesDasAreas[area] }}</p>
        </div>
        <NuxtLink :to="acesso ? `/lojas/${acesso.slug}` : '/'" class="btn btn-ghost btn-circle -mr-2" :aria-label="acesso ? 'Ver a loja no site' : 'Ver o site'"><Icone nome="olho" class="size-6" /></NuxtLink>
      </header>
      <main class="px-4 pt-6 pb-24 sm:px-8 lg:py-8">
        <div class="mx-auto max-w-5xl">
          <Alerta v-if="loja && loja.situacao !== 'ativa'" class="mb-6">Loja {{ nomesSituacaoLoja[loja.situacao].toLowerCase() }}. A página não aparece para os clientes.</Alerta>
          <div v-if="semPermissao" class="cartao p-8">
            <h1 class="text-2xl">Sem acesso a {{ atual?.nome }}</h1>
            <p class="mt-2 text-base-content/70">Você não tem a permissão "{{ nomesPermissoes[atual!.permissao!] }}". O dono pode liberar em Equipe.</p>
          </div>
          <div v-else-if="semRecurso && loja" class="cartao p-8">
            <h1 class="text-2xl">{{ atual?.nome }} não está no plano {{ ficticios?.plano(loja.licenca.planoId)?.nome }}</h1>
            <p class="mt-2 text-base-content/70">Compare os planos e peça a mudança. Nada do que você já cadastrou se perde.</p>
            <NuxtLink v-if="pode('loja.editar')" :to="`/painel/${loja.id}/plano`" class="btn btn-primary mt-5">Ver planos</NuxtLink>
          </div>
          <!-- A página bloqueada continua montada, só que oculta: sem ela, o Nuxt não conclui a próxima navegação. -->
          <div v-show="!semPermissao && !semRecurso"><slot /></div>
        </div>
      </main>
      <nav v-if="grupos.length" aria-label="Atalhos" class="dock z-30 border-base-300 lg:hidden">
        <template v-for="(i, n) in atalhos" :key="i.para">
          <!-- O cadastro fica no meio, onde o polegar alcança. -->
          <NuxtLink v-if="cadastro && n === atalhos.length - 1" :to="cadastro" class="after:hidden" aria-label="Cadastrar produto"><span class="grid size-11 place-items-center rounded-full bg-neutral text-neutral-content"><Icone nome="mais" class="size-6" /></span></NuxtLink>
          <NuxtLink :to="i.para" :aria-current="ehAtual(i) ? 'page' : undefined">
            <span class="indicator"><span v-if="contador(i)" class="badge indicator-item badge-accent badge-xs font-semibold tabular-nums">{{ contador(i) }}</span><Icone :nome="i.icone" /></span>
            <span class="dock-label">{{ nomeCurto(i.nome) }}</span>
          </NuxtLink>
        </template>
        <button type="button" aria-label="Abrir o menu" :aria-expanded="menu" aria-controls="menu-painel" @click="menu = true"><Icone nome="menu" /><span class="dock-label">Menu</span></button>
      </nav>
    </div>
    <div class="drawer-side z-40">
      <label for="menu-aberto" aria-hidden="true" class="drawer-overlay" />
      <aside id="menu-painel" class="min-h-full w-72 max-w-[85vw] border-r border-base-300 bg-base-100 pb-6 lg:w-60">
        <div class="flex items-start justify-between gap-4 p-4 lg:px-5 lg:pt-5">
          <div>
            <NuxtLink :to="`/${area}`" class="font-titulo text-2xl font-bold tracking-tight">Konki</NuxtLink>
            <p class="text-sm text-base-content/70">{{ nomesDasAreas[area] }}</p>
          </div>
          <button type="button" class="btn btn-ghost btn-circle -mr-2 lg:hidden" aria-label="Fechar o menu" @click="menu = false"><Icone nome="fechar" /></button>
        </div>
        <label v-if="acesso" class="block px-4 text-sm font-medium lg:px-5">Loja
          <select class="select mt-1 w-full" :value="acesso.slug" @change="trocar">
            <option v-for="l in eu?.lojas" :key="l.id" :value="l.slug">{{ l.nome }}</option>
          </select>
        </label>
        <nav aria-label="Painel">
          <ul class="menu w-full text-base">
            <li v-for="g in visiveis" :key="g.nome" class="mt-2">
              <p v-if="g.nome" class="menu-title font-medium">{{ g.nome }}</p>
              <NuxtLink
                v-for="i in g.itens" :key="i.para" :to="i.para" :aria-current="ehAtual(i) ? 'page' : undefined"
                class="flex min-h-11 items-center gap-3 lg:min-h-10" :class="ehAtual(i) && 'bg-neutral font-medium text-neutral-content'"
              ><Icone :nome="i.icone" /><span class="flex-1">{{ i.nome }}</span>
                <span v-if="contador(i)" class="badge badge-accent badge-sm font-semibold tabular-nums">{{ contador(i) }}</span>
              </NuxtLink>
            </li>
          </ul>
        </nav>
        <div class="mt-4 border-t border-base-300 px-5 pt-4">
          <p class="font-medium">{{ eu?.nome }}</p>
          <p class="truncate text-sm text-base-content/70">{{ eu?.email }}</p>
          <NuxtLink v-if="area !== 'painel' && eu?.lojas.length" to="/painel" :class="atalho">Minhas lojas</NuxtLink>
          <NuxtLink v-if="area !== 'admin' && eu?.adminPlataforma" to="/admin" :class="atalho">Administração</NuxtLink>
          <NuxtLink v-if="area === 'painel' && modera" to="/moderacao" :class="atalho">Moderação</NuxtLink>
          <a v-if="area === 'painel' && plataforma?.emailAtendimento" :href="`mailto:${plataforma.emailAtendimento}`" :class="atalho">Falar com a plataforma</a>
          <a v-else-if="area === 'painel' && plataforma?.telefone" :href="linkTelefone(plataforma.telefone)" :class="atalho">Falar com a plataforma</a>
          <NuxtLink to="/" :class="atalho">Ver o site</NuxtLink>
          <form method="post" action="/auth/sair"><button :class="atalho">Sair</button></form>
        </div>
      </aside>
    </div>
  </div>
</template>
