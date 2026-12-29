<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Campanhas' })
const { acesso, pode } = useAcesso()
const { avisar } = useAviso()
const api = useApi()
const loja = acesso.value!
const caminho = `/lojas/${loja.id}/campanhas`
const { data, error, refresh } = await useFetch<CampanhasDaLoja>(`/api${caminho}`, { immediate: pode('produtos.publicar') })

const ocupado = ref(false)
async function enviar(resto: string, method: 'PUT' | 'PATCH' | 'DELETE', aviso: string, body?: object) {
  ocupado.value = true
  const certo = await api(`${caminho}/${resto}`, { method, body }) !== undefined
  if (certo) avisar(aviso)
  await refresh()
  ocupado.value = false
  return certo
}

// Da loja
const aberta = ref(false)
const atual = ref<CampanhaGerida>()
function abrir(c?: CampanhaGerida) {
  atual.value = c
  aberta.value = true
}
async function salva() {
  aberta.value = false
  avisar('Campanha salva')
  await refresh()
}
const excluindo = ref<CampanhaGerida>()
const confirmar = computed({ get: () => !!excluindo.value, set: (v) => { if (!v) excluindo.value = undefined } })
async function excluir() {
  const c = excluindo.value!
  excluindo.value = undefined
  await enviar(c.id, 'DELETE', 'Campanha excluída')
}

// Do site
const indicando = ref(false)
const doSite = ref<CampanhaDoSite>()
const escolhidos = ref<Pick<ProdutoDoDesconto, 'id' | 'nome'>[]>([])
function indicar(c: CampanhaDoSite) {
  doSite.value = c
  escolhidos.value = c.escolhidos.map(({ id, nome }) => ({ id, nome }))
  indicando.value = true
}
async function salvarIndicados() {
  const n = escolhidos.value.length
  if (await enviar(`${doSite.value!.id}/produtos`, 'PUT', n ? `${contar(n, 'produto', 'produtos')} na campanha` : 'A loja não participa', { produtos: escolhidos.value.map(e => e.id) })) indicando.value = false
}
const naoParticipar = (c: CampanhaDoSite) => enviar(`${c.id}/produtos`, 'PUT', 'A loja não participa', { produtos: [] })
const passou = computed(() => !!doSite.value && escolhidos.value.length > doSite.value.maximoPorLoja)
const naVitrine = (c: CampanhaGerida) => c.escolhidos.some(p => p.publicado)
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Campanhas</h1>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar as campanhas. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <template v-else-if="data">
      <section class="mt-6">
        <div class="flex flex-wrap items-center justify-between gap-4">
          <h2 class="text-2xl">Da sua loja</h2>
          <button v-if="data.limite" class="btn btn-primary" :disabled="data.emUso >= data.limite" @click="abrir()">Criar campanha</button>
        </div>
        <p class="mt-1 text-base-content/70">Aparecem na página da loja e têm link próprio para divulgar.</p>
        <MedidorUso v-if="data.limite" rotulo="Campanhas no plano, sem contar as encerradas" :usado="data.emUso" :limite="data.limite" class="cartao mt-4 p-4 sm:p-5" />
        <Alerta v-else class="mt-4">
          {{ data.limite === null ? 'A loja está sem licença.' : 'O plano da loja não inclui campanhas próprias. As do site, abaixo, são livres.' }}
          <template v-if="data.campanhas.length"> As que existem ficam guardadas, mas não aparecem.</template>
        </Alerta>
        <ul class="mt-4 space-y-4">
          <li v-for="c in data.campanhas" :key="c.id" class="cartao p-4 sm:p-5">
            <div class="flex items-start justify-between gap-4">
              <div class="min-w-0">
                <h3 class="text-xl break-words">{{ c.titulo }}</h3>
                <p class="break-words">{{ c.texto }}</p>
                <p class="mt-1 text-sm text-base-content/70">{{ situacoesDosDescontos[c.situacao] }} · {{ formatarData(c.inicio) }} a {{ formatarData(c.fim) }}</p>
              </div>
              <Interruptor v-if="c.situacao !== 'encerrada'" :model-value="c.ativa" :disabled="ocupado" :rotulo="`Campanha ${c.titulo} ligada`" @update:model-value="enviar(c.id, 'PATCH', $event ? 'Campanha ligada' : 'Campanha pausada', { ativa: $event })" />
            </div>
            <ProdutosEscolhidos :produtos="c.escolhidos" class="mt-4" />
            <p v-if="!naVitrine(c)" class="mt-3">Nenhum destes produtos está na vitrine, então a campanha não aparece.</p>
            <div class="mt-4 flex flex-wrap gap-3">
              <button class="btn" :disabled="ocupado" :aria-label="`Editar ${c.titulo}`" @click="abrir(c)">Editar</button>
              <template v-if="data.limite && c.situacao === 'noAr'">
                <NuxtLink :to="`/lojas/${loja.slug}/campanhas/${c.slug}`" class="btn" :aria-label="`Ver ${c.titulo}`">Ver campanha</NuxtLink>
                <BotaoCompartilhar :titulo="`${c.titulo}, ${loja.nome}`" :caminho="`/lojas/${loja.slug}/campanhas/${c.slug}`" />
              </template>
              <button class="btn text-error" :disabled="ocupado" :aria-label="`Excluir ${c.titulo}`" @click="excluindo = c">Excluir</button>
            </div>
          </li>
        </ul>
        <p v-if="data.limite && !data.campanhas.length" class="cartao mt-4 p-5 text-base-content/70">Nenhuma campanha própria ainda.</p>
      </section>

      <section class="mt-10">
        <h2 class="text-2xl">Do site</h2>
        <p class="mt-1 text-base-content/70">Lançadas pela plataforma, com produtos de várias lojas. Participe das que quiser, sem ocupar o limite do plano.</p>
        <ul class="mt-4 space-y-4">
          <li v-for="c in data.doSite" :key="c.id" class="cartao p-4 sm:p-5">
            <h3 class="text-xl break-words">{{ c.titulo }}</h3>
            <p class="break-words">{{ c.texto }}</p>
            <p class="mt-1 text-sm text-base-content/70">{{ situacoesDosDescontos[c.situacao] }} · {{ formatarData(c.inicio) }} a {{ formatarData(c.fim) }} · {{ nomesEspacos[c.espaco] }} · até {{ contar(c.maximoPorLoja, 'produto', 'produtos') }} por loja</p>
            <ProdutosEscolhidos v-if="c.participa" :produtos="c.escolhidos" class="mt-4" />
            <p v-else class="mt-4">{{ c.participa === null ? 'Sua loja ainda não respondeu.' : 'Sua loja não participa.' }}</p>
            <div class="mt-4 flex flex-wrap gap-3">
              <button :class="c.participa ? 'btn' : 'btn btn-primary'" :disabled="ocupado" :aria-label="`${c.participa ? 'Mudar' : 'Indicar'} produtos em ${c.titulo}`" @click="indicar(c)">{{ c.participa ? 'Mudar produtos' : 'Indicar produtos' }}</button>
              <NuxtLink v-if="c.situacao === 'noAr'" :to="`/campanhas/${c.slug}`" class="btn" :aria-label="`Ver ${c.titulo}`">Ver campanha</NuxtLink>
              <button v-if="c.participa !== false" class="btn" :class="c.participa && 'text-error'" :disabled="ocupado" :aria-label="`${c.participa ? 'Sair de' : 'Não participar de'} ${c.titulo}`" @click="naoParticipar(c)">{{ c.participa ? 'Sair da campanha' : 'Não participar' }}</button>
            </div>
          </li>
        </ul>
        <p v-if="!data.doSite.length" class="cartao mt-4 p-5 text-base-content/70">Nenhuma campanha aberta. Quando houver uma, a loja recebe um aviso.</p>
      </section>
    </template>

    <Janela v-model="aberta" :titulo="atual ? 'Editar campanha da loja' : 'Criar campanha da loja'">
      <FormCampanha :loja-id="loja.id" :campanha="atual" @salva="salva" />
    </Janela>
    <Janela v-model="indicando" :titulo="doSite?.titulo ?? ''">
      <form v-if="doSite" class="mt-4 space-y-4" @submit.prevent="salvarIndicados">
        <EscolhaDeProdutos v-model="escolhidos" :origem="`${caminho}/produtos`" :maximo="doSite.maximoPorLoja" />
        <p v-if="passou" class="text-error">O máximo mudou. Deixe até {{ contar(doSite.maximoPorLoja, 'produto', 'produtos') }}.</p>
        <button class="btn btn-primary" :disabled="ocupado || passou || !escolhidos.length">Salvar</button>
      </form>
    </Janela>
    <Janela v-model="confirmar" titulo="Excluir campanha">
      <p class="mt-3">A campanha {{ excluindo?.titulo }} some da página da loja, e o link dela para de funcionar. Os produtos continuam no catálogo.</p>
      <button class="btn btn-error mt-5" @click="excluir">Excluir</button>
    </Janela>
  </div>
</template>
