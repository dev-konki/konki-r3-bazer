<script setup lang="ts">
const plataforma = usePlataforma()
const conta = useConta()
const { quantos } = useFavoritos()
const contatos = computed(() => {
  const { emailAtendimento: email = '', telefone = '' } = plataforma.value ?? {}
  return [{ texto: email, link: `mailto:${email}` }, { texto: telefone, link: linkTelefone(telefone) }].filter(c => c.texto)
})
const empresa = computed(() => {
  const p = plataforma.value
  return p ? [p.razaoSocial, p.cnpj && `CNPJ ${formatarCnpj(p.cnpj)}`, p.endereco].filter(Boolean).join(' · ') : ''
})
const rota = useRoute()
/** Em uma página com botão preso embaixo, a barra sairia por cima dele. */
const comBarra = computed(() => !rota.meta.semBarra)
const minhaConta = computed(() => conta.value ? { nome: 'Minha conta', curto: 'Conta', para: '/conta' } : { nome: 'Entrar', curto: 'Entrar', para: '/entrar' })
const atalhos = computed((): { nome: string, para: string, icone: NomeIcone, quantos?: number }[] => [
  { nome: 'Início', para: '/', icone: 'inicio' },
  { nome: 'Produtos', para: '/buscar', icone: 'roupa' },
  { nome: 'Lojas', para: '/lojas', icone: 'loja' },
  { nome: 'Favoritos', para: '/favoritos', icone: 'coracao', quantos: quantos.value },
  { nome: minhaConta.value.curto, para: minhaConta.value.para, icone: 'pessoa' },
])
/** Sem as categorias, se a API falhar, o resto do menu continua. */
const { data: filtros } = useFiltrosDaVitrine()
const categorias = computed((): CategoriaDoMenu[] => [...new Map((filtros.value?.secoes ?? []).map(s => [s.categoria, s.nomeCategoria]))]
  .map(([slug, nome]) => ({ slug, nome, subs: filtros.value!.secoes.filter(s => s.categoria === slug) })))
const naCategoria = (slug: string) => rota.path === '/buscar' && rota.query.categoria === slug
const busca = computed(() => rota.path === '/buscar' && typeof rota.query.q === 'string' ? rota.query.q : '')
/** No celular, as categorias aparecem só onde a pessoa está escolhendo aonde ir. */
const comCategorias = computed(() => ['/', '/buscar', '/lojas', '/campanhas'].includes(rota.path))
const ehAtual = (para: string) => rota.path === para || para !== '/' && rota.path.startsWith(`${para}/`)
/** No celular, vêm antes das categorias e em cor cheia, para aparecerem sem rolar a faixa. */
const destaques = computed(() => [
  { nome: 'Campanhas', para: '/campanhas', icone: 'campanha', cor: 'bg-neutral text-neutral-content', atual: ehAtual('/campanhas') },
  { nome: 'Promoções', para: '/buscar?promocao=1', icone: 'porcento', cor: 'bg-error text-error-content', atual: rota.path === '/buscar' && rota.query.promocao === '1' },
] as const)
const rodape = [
  { nome: 'Navegue', itens: [['Produtos', '/buscar'], ['Lojas', '/lojas'], ['Campanhas', '/campanhas'], ['Promoções', '/buscar?promocao=1']] },
  { nome: 'Institucional', itens: [['Sou lojista', '/painel'], ['Termos de uso', '/termos'], ['Privacidade', '/privacidade']] },
] as const
</script>

<template>
  <div class="flex min-h-dvh flex-col">
    <div class="bg-neutral text-sm text-neutral-content">
      <div class="mx-auto flex min-h-9 w-full max-w-[120rem] items-center justify-center px-4 sm:px-6 gap-4 md:justify-between">
        <p>Combine a compra direto com a loja</p>
        <NuxtLink to="/painel" class="link link-hover max-md:hidden">Sou lojista</NuxtLink>
      </div>
    </div>
    <header class="sticky top-0 z-30 border-b border-base-300 bg-base-100">
      <!-- Tudo em uma faixa só. Vai além da largura do conteúdo para o menu e a busca caberem lado a lado. -->
      <div class="mx-auto flex min-h-16 w-full max-w-[120rem] items-center gap-3 px-4 sm:px-6 lg:gap-4 xl:gap-8">
        <MenuCelular :categorias="categorias" class="shrink-0 lg:hidden" />
        <NuxtLink to="/" class="flex min-h-11 shrink-0 items-center font-titulo text-2xl font-bold tracking-tight md:text-3xl">Konki</NuxtLink>
        <MenuAmplo :categorias="categorias" class="min-w-0 max-lg:hidden" />
        <CampoBusca :inicial="busca" dica="O que você procura?" class="min-w-0 flex-1 lg:ml-auto lg:min-w-48 lg:max-w-2xl" />
        <nav aria-label="Sua conta" class="-mr-2 flex shrink-0 max-md:hidden">
          <NuxtLink :to="minhaConta.para" class="btn btn-ghost btn-circle" :aria-label="minhaConta.nome" :title="minhaConta.nome" :aria-current="ehAtual(minhaConta.para) ? 'page' : undefined"><Icone nome="pessoa" class="size-6" /></NuxtLink>
          <NuxtLink to="/favoritos" class="btn btn-ghost btn-circle" :aria-label="quantos ? `Favoritos: ${quantos}` : 'Favoritos'" title="Favoritos" :aria-current="ehAtual('/favoritos') ? 'page' : undefined">
            <span class="indicator"><span v-if="quantos" class="badge indicator-item badge-neutral badge-xs">{{ quantos }}</span><Icone nome="coracao" class="size-6" /></span>
          </NuxtLink>
        </nav>
      </div>
    </header>
    <nav v-if="comCategorias" aria-label="Categorias" class="border-b border-base-300 lg:hidden">
      <ul class="flex items-center overflow-x-auto px-2 [scrollbar-width:none]">
        <li v-for="d in destaques" :key="d.nome" class="mr-2 shrink-0 py-1 first:ml-2"><NuxtLink :to="d.para" class="flex min-h-11 items-center gap-1.5 rounded-full px-3 text-sm font-semibold underline-offset-4 hover:underline" :class="[d.cor, d.atual && 'underline']" :aria-current="d.atual ? 'page' : undefined"><Icone :nome="d.icone" class="size-4" /> {{ d.nome }}</NuxtLink></li>
        <li v-for="c in categorias" :key="c.slug" class="shrink-0">
          <NuxtLink :to="{ path: '/buscar', query: { categoria: c.slug } }" class="flex min-h-11 items-center border-b-2 px-3 text-sm font-medium" :class="naCategoria(c.slug) ? 'border-base-content' : 'border-transparent'" :aria-current="naCategoria(c.slug) ? 'page' : undefined">{{ c.nome }}</NuxtLink>
        </li>
      </ul>
    </nav>
    <main class="flex-1"><slot /></main>
    <footer class="mt-12 bg-base-200 text-sm max-md:pb-20 sm:mt-16">
      <div class="conteudo grid gap-8 py-10 sm:grid-cols-2 md:grid-cols-[2fr_1fr_1fr]">
        <div class="min-w-0">
          <p class="font-titulo text-2xl font-bold tracking-tight">Konki</p>
          <p class="mt-2 max-w-sm">A Konki mostra os produtos. A compra é combinada direto com a loja.</p>
          <p v-if="contatos.length" class="mt-2">Fale conosco: <template v-for="(c, i) in contatos" :key="c.link">{{ i ? ' ou ' : '' }}<a :href="c.link" class="link inline-block py-2 break-all">{{ c.texto }}</a></template></p>
        </div>
        <nav v-for="g in rodape" :key="g.nome" :aria-label="g.nome">
          <p class="font-semibold">{{ g.nome }}</p>
          <NuxtLink v-for="[nome, para] in g.itens" :key="para" :to="para" class="link link-hover flex min-h-11 w-fit items-center md:min-h-9">{{ nome }}</NuxtLink>
        </nav>
      </div>
      <p v-if="empresa" class="conteudo border-t border-base-300 py-4 text-base-content/70">{{ empresa }}</p>
    </footer>
    <nav v-if="comBarra" aria-label="Atalhos" class="dock z-30 border-base-300 md:hidden">
      <NuxtLink v-for="i in atalhos" :key="i.para" :to="i.para" :class="ehAtual(i.para) && 'text-primary'" :aria-current="ehAtual(i.para) ? 'page' : undefined">
        <span class="indicator">
          <span v-if="i.quantos" class="badge indicator-item badge-neutral badge-xs">{{ i.quantos }}</span>
          <Icone :nome="i.icone" />
        </span>
        <span class="dock-label">{{ i.nome }}</span>
      </NuxtLink>
    </nav>
  </div>
</template>
