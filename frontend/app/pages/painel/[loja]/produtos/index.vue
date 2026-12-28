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
      <h1 class="text-3xl">Produtos</h1>
      <NuxtLink :to="`/painel/${loja.slug}/produtos/novo`" class="botao">Cadastrar produto</NuxtLink>
    </div>
    <template v-if="data">
      <div v-if="data.limite !== null" class="cartao mt-6 p-5">
        <MedidorUso rotulo="Produtos na vitrine" :usado="data.publicados" :limite="data.limite" />
        <p v-if="data.publicados >= data.limite" class="mt-3 text-sm">Você chegou ao limite do plano. Ainda dá para cadastrar rascunhos.</p>
      </div>
      <p v-else class="mt-6 rounded-md bg-etiqueta px-4 py-3">A loja está sem licença. Os produtos podem ser editados, mas não publicados.</p>
      <p v-if="data.vencendo && situacao !== 'vencendo'" class="mt-4 rounded-md bg-etiqueta px-4 py-3">
        {{ contar(data.vencendo, 'produto sai', 'produtos saem') }} da vitrine em até 7 dias.
        <button class="min-h-11 underline underline-offset-4" @click="situacao = 'vencendo'">Ver e renovar</button>
      </p>
    </template>
    <p v-if="revisao?.necessaria" class="mt-4 rounded-md bg-etiqueta px-4 py-3">
      Em {{ formatarData(revisao.inicio) }} começa o plano {{ revisao.plano }}, que aceita {{ contar(revisao.limite, 'produto', 'produtos') }} na vitrine.
      <NuxtLink :to="`/painel/${loja.slug}/produtos/revisao`" class="underline underline-offset-4">{{ revisao.escolheu ? 'Rever a escolha' : 'Escolher os que ficam' }}</NuxtLink>
    </p>
    <div class="mt-6 grid gap-3 sm:grid-cols-[1fr_14rem]">
      <input v-model="digitado" type="search" maxlength="100" class="campo" placeholder="Nome, marca ou referência" aria-label="Buscar produtos da loja">
      <select v-model="situacao" class="campo" aria-label="Mostrar">
        <option value="">Todos</option>
        <option value="publicados">Na vitrine</option>
        <option value="vencendo">Saem em até 7 dias</option>
        <option value="encerrados">Prazo encerrado</option>
        <option value="rascunhos">Rascunhos</option>
        <option value="retirados">Retirados pela moderação</option>
        <option value="indisponiveis">Indisponíveis</option>
      </select>
    </div>

    <p v-if="error" role="alert" class="cartao mt-4 p-8">Não deu para carregar os produtos. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <template v-else-if="data?.produtos.length">
      <div class="mt-4 flex min-h-12 flex-wrap items-center gap-x-4 gap-y-2">
        <label v-if="pode('produtos.publicar')" class="flex min-h-11 items-center gap-3 pl-4"><input v-model="tudo" type="checkbox" class="size-4 accent-anil"> {{ escolhidos.length ? contar(escolhidos.length, 'selecionado', 'selecionados') : 'Selecionar todos' }}</label>
        <template v-if="escolhidos.length">
          <button class="botao-leve" :disabled="ocupado" @click="naVitrine('publicar', escolhidos.map(p => p.id))">Publicar ou renovar</button>
          <button class="botao-leve" :disabled="ocupado" @click="naVitrine('tirar', escolhidos.map(p => p.id))">Tirar da vitrine</button>
        </template>
        <p v-else class="text-sm text-nevoa">{{ contar(data.total, 'produto', 'produtos') }}</p>
      </div>
      <ul class="cartao mt-2 divide-y divide-linha" :aria-busy="status === 'pending'">
        <li v-for="p in data.produtos" :key="p.id" class="flex flex-wrap items-center gap-x-4 gap-y-1 p-4">
          <input v-if="pode('produtos.publicar')" v-model="marcados" type="checkbox" :value="p.id" class="size-4 shrink-0 accent-anil" :aria-label="`Selecionar ${p.nome}`">
          <img v-if="p.foto" :src="urlImagem(p.foto, 400)" alt="" loading="lazy" class="aspect-4/5 w-14 rounded bg-linha object-cover">
          <span v-else class="grid aspect-4/5 w-14 place-items-center rounded bg-parede text-center text-xs text-nevoa">Sem foto</span>
          <div class="min-w-0 flex-1 basis-36">
            <NuxtLink :to="`/painel/${loja.slug}/produtos/${p.id}`" class="font-medium break-words underline underline-offset-4">{{ p.nome }}</NuxtLink>
            <p class="text-sm break-words text-nevoa">{{ [p.referencia, p.subcategoria, p.precoCentavos === null ? 'Sem preço' : formatarPreco(p.precoCentavos)].filter(Boolean).join(' · ') }}</p>
            <p class="text-sm"><span :class="(p.podeRenovar || p.retirado) && 'font-semibold text-alerta'">{{ situacaoNaVitrine(p) }}</span><template v-if="!p.disponivel">, indisponível</template></p>
          </div>
          <template v-if="pode('produtos.publicar')">
            <NuxtLink v-if="p.retirado" :to="`/painel/${loja.slug}/moderacao`" class="flex min-h-11 items-center text-sm text-anil underline underline-offset-4">Ver o motivo</NuxtLink>
            <button v-else-if="!p.publicado || p.podeRenovar" class="min-h-11 text-sm text-anil underline underline-offset-4" :disabled="ocupado" :aria-label="`${p.podeRenovar ? 'Renovar' : 'Publicar'} ${p.nome}`" @click="naVitrine('publicar', [p.id])">{{ p.podeRenovar ? 'Renovar' : 'Publicar' }}</button>
            <button v-if="p.publicado" class="min-h-11 text-sm text-anil underline underline-offset-4" :disabled="ocupado" :aria-label="`Tirar ${p.nome} da vitrine`" @click="naVitrine('tirar', [p.id])">Tirar da vitrine</button>
          </template>
          <button v-if="!p.publicado || pode('produtos.publicar')" class="min-h-11 text-sm text-alerta underline underline-offset-4" :aria-label="`Excluir ${p.nome}`" @click="excluindo = p">Excluir</button>
        </li>
      </ul>
      <nav v-if="paginas > 1" aria-label="Páginas" class="mt-4 flex flex-wrap items-center gap-4">
        <button class="botao-leve disabled:opacity-40" :disabled="pagina <= 1" @click="pagina--">Anterior</button>
        <span>Página {{ pagina }} de {{ paginas }}</span>
        <button class="botao-leve disabled:opacity-40" :disabled="pagina >= paginas" @click="pagina++">Próxima</button>
      </nav>
    </template>
    <p v-else class="cartao mt-4 p-8 text-nevoa">{{ filtrando ? 'Nenhum produto encontrado.' : 'Nenhum produto ainda. Cadastre o primeiro.' }}</p>

    <Janela v-model="confirmar" :titulo="`Excluir ${excluindo?.nome}?`">
      <p class="mt-3">O produto e as fotos são apagados de vez.</p>
      <div class="mt-5 flex gap-3">
        <button class="botao bg-alerta hover:bg-alerta" :disabled="ocupado" @click="excluir">Excluir</button>
        <button class="botao-leve" @click="confirmar = false">Cancelar</button>
      </div>
    </Janela>
  </div>
</template>
