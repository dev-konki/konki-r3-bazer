<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Produtos' })
const { acesso, pode } = useAcesso()
const { avisar } = useAviso()
const api = useApi()
const loja = acesso.value!
const caminho = `/lojas/${loja.id}/produtos`

const digitado = ref('')
const busca = ref('')
const situacao = ref('')
const pagina = ref(1)
let espera: ReturnType<typeof setTimeout> | undefined
watch(digitado, (v) => {
  clearTimeout(espera)
  espera = setTimeout(() => { busca.value = v.trim() }, 300)
})
onBeforeUnmount(() => clearTimeout(espera))
watch([busca, situacao], () => { pagina.value = 1 }, { flush: 'sync' })
const { data, error, status, refresh } = await useFetch<PaginaProdutos>(`/api${caminho}`, {
  query: { busca, situacao, pagina }, immediate: pode('produtos.editar'),
})
const { data: revisao } = await useFetch<RevisaoVitrine>(`/api/lojas/${loja.id}/vitrine/revisao`, { immediate: pode('produtos.publicar') })
const situacoes = { '': 'Todos', 'publicados': 'Na vitrine', 'vencendo': 'Saem em até 7 dias', 'encerrados': 'Prazo encerrado', 'rascunhos': 'Rascunhos', 'indisponiveis': 'Indisponíveis', 'retirados': 'Retirados pela moderação' }
const ocupado = ref(false)
const paginas = computed(() => Math.max(1, Math.ceil((data.value?.total ?? 0) / (data.value?.porPagina ?? 1))))
const filtrando = computed(() => busca.value !== '' || situacao.value !== '')

const marcados = ref<string[]>([])
const escolhidos = computed(() => data.value?.produtos.filter(p => marcados.value.includes(p.id)) ?? [])
const tudo = computed({
  get: () => escolhidos.value.length > 0 && escolhidos.value.length === data.value?.produtos.length,
  set: (v) => { marcados.value = v ? data.value!.produtos.map(p => p.id) : [] },
})
async function naVitrine(acao: 'publicar' | 'tirar', ids: string[]) {
  ocupado.value = true
  const r = await api<ResultadoPublicacao & { tirados: number }>(`/lojas/${loja.id}/vitrine/${acao}`, { method: 'POST', body: { ids } })
  if (r) {
    avisar(acao === 'publicar' ? resumoPublicacao(r) : `${contar(r.tirados, 'produto saiu', 'produtos saíram')} da vitrine`)
    marcados.value = []
  }
  await refresh()
  // Num filtro como "Saem em até 7 dias", a última página pode ter ficado vazia.
  if (!data.value?.produtos.length && pagina.value > 1) pagina.value = paginas.value
  ocupado.value = false
}

type Item = PaginaProdutos['produtos'][number]
const excluindo = ref<Item>()
const confirmar = computed({ get: () => !!excluindo.value, set: (v) => { if (!v) excluindo.value = undefined } })
async function excluir() {
  ocupado.value = true
  if (await api(`${caminho}/${excluindo.value!.id}`, { method: 'DELETE' }) !== undefined) avisar('Produto excluído')
  excluindo.value = undefined
  // O último da página leva junto a página.
  if (data.value?.produtos.length === 1 && pagina.value > 1) pagina.value--
  else await refresh()
  ocupado.value = false
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-2xl sm:text-3xl">Produtos</h1>
      <NuxtLink :to="`/painel/${loja.slug}/produtos/novo`" class="btn btn-primary max-lg:hidden">Cadastrar produto</NuxtLink>
    </div>
    <template v-if="data">
      <div v-if="data.limite !== null" class="cartao mt-6 p-4 sm:p-5">
        <MedidorUso rotulo="Produtos na vitrine" :usado="data.publicados" :limite="data.limite" />
        <p v-if="data.publicados >= data.limite" class="mt-3 text-sm">Você chegou ao limite do plano. Ainda dá para cadastrar rascunhos.</p>
      </div>
      <Alerta v-else class="mt-6">A loja está sem licença. Os produtos podem ser editados, mas não publicados.</Alerta>
      <Alerta v-if="data.vencendo && situacao !== 'vencendo'" class="mt-4">
        {{ contar(data.vencendo, 'produto sai', 'produtos saem') }} da vitrine em até 7 dias.
        <button class="min-h-11 link" @click="situacao = 'vencendo'">Ver e renovar</button>
      </Alerta>
    </template>
    <Alerta v-if="revisao?.necessaria" class="mt-4">
      Em {{ formatarData(revisao.inicio) }} começa o plano {{ revisao.plano }}, que aceita {{ contar(revisao.limite, 'produto', 'produtos') }} na vitrine.
      <NuxtLink :to="`/painel/${loja.slug}/produtos/revisao`" class="link">{{ revisao.escolheu ? 'Rever a escolha' : 'Escolher os que ficam' }}</NuxtLink>
    </Alerta>
    <input v-model="digitado" type="search" maxlength="100" class="input mt-6 w-full" placeholder="Nome, marca ou referência" aria-label="Buscar produtos da loja">
    <Abas v-model="situacao" rotulo="Mostrar" :opcoes="situacoes" class="mt-3" />

    <Alerta tipo="erro" v-if="error" role="alert" class="mt-4">Não deu para carregar os produtos. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <template v-else-if="data?.produtos.length">
      <div class="mt-2 flex min-h-12 items-center justify-between gap-4 text-sm">
        <label v-if="pode('produtos.publicar')" class="flex min-h-11 items-center gap-3 pl-4"><input v-model="tudo" type="checkbox" class="checkbox checkbox-primary checkbox-sm"> Selecionar todos</label>
        <p class="ml-auto text-base-content/70">{{ contar(data.total, 'produto', 'produtos') }}</p>
      </div>
      <ul class="cartao divide-y divide-base-300" :aria-busy="status === 'pending'">
        <li v-for="p in data.produtos" :key="p.id" class="flex items-center gap-3 py-3 pr-2 pl-4 sm:gap-4">
          <label v-if="pode('produtos.publicar')" class="-my-3 -ml-4 grid min-h-20 w-12 shrink-0 place-items-center"><input v-model="marcados" type="checkbox" :value="p.id" class="checkbox checkbox-primary checkbox-sm" :aria-label="`Selecionar ${p.nome}`"></label>
          <NuxtLink :to="`/painel/${loja.slug}/produtos/${p.id}`" class="group flex min-w-0 flex-1 items-center gap-3 sm:gap-4" :class="pode('produtos.publicar') && '-ml-3'">
            <img v-if="p.foto" :src="urlImagem(p.foto, 400)" alt="" loading="lazy" class="aspect-4/5 w-14 shrink-0 rounded bg-base-300 object-cover sm:w-16">
            <span v-else class="grid aspect-4/5 w-14 shrink-0 place-items-center rounded bg-base-200 text-center text-xs text-base-content/70 sm:w-16">Sem foto</span>
            <span class="min-w-0">
              <span class="line-clamp-2 font-medium break-words group-hover:underline">{{ p.nome }}</span>
              <span class="block truncate text-sm text-base-content/70">{{ [p.precoCentavos === null ? 'Sem preço' : formatarPreco(p.precoCentavos), p.subcategoria, p.referencia].filter(Boolean).join(' · ') }}</span>
              <span class="mt-1 flex items-center gap-2 text-sm"><span class="status shrink-0" :class="p.retirado ? 'status-error' : p.podeRenovar ? 'status-warning' : p.publicado ? 'status-success' : 'status-neutral opacity-40'" aria-hidden="true" /> <span :class="(p.podeRenovar || p.retirado) && 'font-semibold'">{{ situacaoNaVitrine(p) }}{{ p.disponivel ? '' : ', indisponível' }}</span></span>
            </span>
          </NuxtLink>
          <button v-if="pode('produtos.publicar') && !p.retirado && (!p.publicado || p.podeRenovar)" class="btn max-sm:hidden" :disabled="ocupado" :aria-label="`${p.podeRenovar ? 'Renovar' : 'Publicar'} ${p.nome}`" @click="naVitrine('publicar', [p.id])">{{ p.podeRenovar ? 'Renovar' : 'Publicar' }}</button>
          <MenuAcoes :rotulo="`Ações de ${p.nome}`">
            <li><NuxtLink :to="`/painel/${loja.slug}/produtos/${p.id}`">Editar</NuxtLink></li>
            <template v-if="pode('produtos.publicar')">
              <li v-if="p.retirado"><NuxtLink :to="`/painel/${loja.slug}/moderacao`">Ver o motivo da retirada</NuxtLink></li>
              <li v-else-if="!p.publicado || p.podeRenovar" class="sm:hidden"><button :disabled="ocupado" @click="naVitrine('publicar', [p.id])">{{ p.podeRenovar ? 'Renovar' : 'Publicar' }}</button></li>
              <li v-if="p.publicado"><button :disabled="ocupado" @click="naVitrine('tirar', [p.id])">Tirar da vitrine</button></li>
            </template>
            <li v-if="!p.publicado || pode('produtos.publicar')"><button class="text-error" @click="excluindo = p">Excluir</button></li>
          </MenuAcoes>
        </li>
      </ul>
      <BarraAcoes v-if="escolhidos.length" class="flex-wrap items-center">
        <p class="font-medium max-sm:basis-full! sm:mr-auto" role="status">{{ contar(escolhidos.length, 'selecionado', 'selecionados') }}</p>
        <button class="btn" :disabled="ocupado" @click="naVitrine('tirar', escolhidos.map(p => p.id))">Tirar da vitrine</button>
        <button class="btn btn-primary" :disabled="ocupado" @click="naVitrine('publicar', escolhidos.map(p => p.id))">Publicar ou renovar</button>
      </BarraAcoes>
      <nav v-if="paginas > 1" aria-label="Páginas" class="mt-4 flex flex-wrap items-center gap-4">
        <button class="btn" :disabled="pagina <= 1" @click="pagina--">Anterior</button>
        <span>Página {{ pagina }} de {{ paginas }}</span>
        <button class="btn" :disabled="pagina >= paginas" @click="pagina++">Próxima</button>
      </nav>
    </template>
    <p v-else class="cartao mt-4 p-5 sm:p-8 text-base-content/70">{{ filtrando ? 'Nenhum produto encontrado.' : 'Nenhum produto ainda. Cadastre o primeiro.' }}</p>

    <Janela v-model="confirmar" :titulo="`Excluir ${excluindo?.nome}?`">
      <p class="mt-3">O produto e as fotos são apagados de vez.</p>
      <div class="mt-5 flex gap-3">
        <button class="btn btn-error" :disabled="ocupado" @click="excluir">Excluir</button>
        <button class="btn" @click="confirmar = false">Cancelar</button>
      </div>
    </Janela>
  </div>
</template>
