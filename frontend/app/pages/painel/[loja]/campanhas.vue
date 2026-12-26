<script setup lang="ts">
import { emDias } from '~/mocks/dados'

definePageMeta({ layout: 'painel' })
useHead({ title: 'Campanhas' })
const loja = useLojaDoPainel()
const { dados, produtosDaLoja, limite, emUso, semVaga, temRecurso, plano } = useDados()
const { registrar } = useAcoes()
const { avisar } = useAviso()

const publicados = computed(() => produtosDaLoja(loja.id).filter(p => p.publicado))
const daLoja = (c: Campanha) => produtosDaLoja(loja.id).filter(p => c.produtos.includes(p.id))
/** Os publicados, mais os já escolhidos que saíram da vitrine. */
const opcoes = (c?: Campanha) => produtosDaLoja(loja.id).filter(p => p.publicado || c?.produtos.includes(p.id))

// Campanhas da própria loja
const incluida = computed(() => temRecurso(loja, 'campanhas'))
const vazia = (): Campanha => ({ id: '', titulo: '', texto: '', inicio: emDias(0), fim: emDias(15), ativa: true, produtos: [] })
const form = ref(vazia())
const editando = ref(false)
const original = computed(() => loja.campanhas.find(c => c.id === form.value.id))
function editar(c?: Campanha) {
  form.value = c ? { ...c, produtos: [...c.produtos] } : vazia()
  editando.value = true
}
function salvar() {
  const atual = original.value
  if (semVaga(loja, 'campanhas', form.value, atual)) return avisar('Limite de campanhas do plano atingido')
  if (atual) Object.assign(atual, form.value)
  else loja.campanhas.push({ ...form.value, id: novoId(`${criarSlug(form.value.titulo) || 'campanha'}-`) })
  registrar(atual ? 'Editou a campanha da loja' : 'Criou a campanha da loja', form.value.titulo, { lojaId: loja.id })
  editando.value = false
  avisar('Campanha salva')
}
function excluir(c: Campanha) {
  loja.campanhas = loja.campanhas.filter(x => x.id !== c.id)
  registrar('Excluiu a campanha da loja', c.titulo, { lojaId: loja.id })
  avisar('Campanha excluída. Os produtos continuam no catálogo.')
}

// Campanhas do site
const abertas = computed(() => dados.value.campanhas.filter(c => ['No ar', 'Agendada'].includes(situacaoPeriodo(c))))
const indicando = ref(false)
const campanha = ref<CampanhaSite>()
const escolhidos = ref<string[]>([])
function abrir(c: CampanhaSite) {
  campanha.value = c
  escolhidos.value = daLoja(c).map(p => p.id)
  indicando.value = true
}
/** Troca só os produtos desta loja. Os das outras ficam como estão. */
function indicar(c: CampanhaSite, ids: string[]) {
  const antes = daLoja(c).map(p => p.id)
  c.produtos = [...c.produtos.filter(id => !antes.includes(id)), ...ids]
  registrar(ids.length ? 'Indicou produtos para a campanha' : 'Saiu da campanha', c.titulo, {
    lojaId: loja.id, de: contar(antes.length, 'produto', 'produtos'), para: contar(ids.length, 'produto', 'produtos'),
  })
  avisar(ids.length ? `${contar(ids.length, 'produto', 'produtos')} na campanha` : 'A loja não participa mais da campanha')
  indicando.value = false
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Campanhas</h1>
    <p v-if="!publicados.length" class="mt-6 rounded-md bg-etiqueta px-4 py-3">Publique pelo menos um produto para usar as campanhas.</p>

    <section class="mt-6">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <h2 class="text-2xl">Da sua loja</h2>
        <button v-if="incluida" class="botao" :disabled="!publicados.length || emUso(loja, 'campanhas') >= limite(loja, 'campanhas')" @click="editar()">Criar campanha</button>
      </div>
      <p class="mt-1 text-nevoa">Aparecem no topo da página da {{ loja.nome }} e têm link próprio para divulgar.</p>
      <p v-if="!incluida" class="cartao mt-4 p-5">Campanhas próprias não estão no plano {{ plano(loja.licenca.planoId)?.nome }}. As do site, abaixo, são livres.</p>
      <template v-else>
        <MedidorUso rotulo="Campanhas no plano, sem contar as encerradas" :usado="emUso(loja, 'campanhas')" :limite="limite(loja, 'campanhas')" class="cartao mt-4 p-5" />
        <ul class="mt-4 space-y-4">
          <li v-for="c in loja.campanhas" :key="c.id" class="cartao p-5">
            <div class="flex items-start justify-between gap-4">
              <div>
                <h3 class="text-xl">{{ c.titulo }}</h3>
                <p>{{ c.texto }}</p>
                <p class="mt-1 text-sm text-nevoa">{{ situacaoPeriodo(c) }} · {{ formatarData(c.inicio) }} a {{ formatarData(c.fim) }}</p>
              </div>
              <Interruptor v-model="c.ativa" :rotulo="`Campanha ${c.titulo} ativa`" />
            </div>
            <CampanhaProdutos v-if="daLoja(c).length" :produtos="daLoja(c)" />
            <p v-else class="mt-4">Sem produtos. Escolha pelo menos um para a campanha aparecer.</p>
            <div class="mt-4 flex flex-wrap gap-3">
              <button class="botao-leve" :aria-label="`Editar ${c.titulo}`" @click="editar(c)">Editar</button>
              <template v-if="situacaoPeriodo(c) === 'No ar'">
                <NuxtLink :to="`/campanhas/${c.id}`" class="botao-leve">Ver campanha</NuxtLink>
                <BotaoCompartilhar :titulo="`${c.titulo}, ${loja.nome}`" :caminho="`/campanhas/${c.id}`" />
              </template>
              <button class="botao-leve text-alerta" :aria-label="`Excluir ${c.titulo}`" @click="excluir(c)">Excluir</button>
            </div>
          </li>
        </ul>
        <p v-if="!loja.campanhas.length" class="cartao p-5 text-nevoa">Nenhuma campanha própria ainda.</p>
      </template>
    </section>

    <section class="mt-10">
      <h2 class="text-2xl">Do site</h2>
      <p class="mt-1 text-nevoa">Lançadas pela plataforma, com produtos de várias lojas. Participe das que quiser.</p>
      <ul class="mt-4 space-y-4">
        <li v-for="c in abertas" :key="c.id" class="cartao p-5">
          <h3 class="text-xl">{{ c.titulo }}</h3>
          <p>{{ c.texto }}</p>
          <p class="mt-1 text-sm text-nevoa">{{ situacaoPeriodo(c) }} · {{ formatarData(c.inicio) }} a {{ formatarData(c.fim) }} · {{ nomesEspacos[c.espaco] }} · até {{ contar(c.maximoPorLoja, 'produto', 'produtos') }} por loja</p>
          <CampanhaProdutos v-if="daLoja(c).length" :produtos="daLoja(c)" />
          <p v-else class="mt-4">Sua loja não participa.</p>
          <div class="mt-4 flex flex-wrap gap-3">
            <button v-if="daLoja(c).length" class="botao-leve" :aria-label="`Mudar produtos em ${c.titulo}`" @click="abrir(c)">Mudar produtos</button>
            <button v-else class="botao" :disabled="!publicados.length" :aria-label="`Indicar produtos para ${c.titulo}`" @click="abrir(c)">Indicar produtos</button>
            <NuxtLink v-if="situacaoPeriodo(c) === 'No ar'" :to="`/campanhas/${c.id}`" class="botao-leve">Ver campanha</NuxtLink>
            <button v-if="daLoja(c).length" class="botao-leve text-alerta" :aria-label="`Sair de ${c.titulo}`" @click="indicar(c, [])">Sair da campanha</button>
          </div>
        </li>
      </ul>
      <p v-if="!abertas.length" class="cartao p-5 text-nevoa">Nenhuma campanha aberta. Quando houver uma, você recebe um aviso.</p>
    </section>

    <Janela v-model="editando" :titulo="form.id ? 'Editar campanha da loja' : 'Criar campanha da loja'">
      <form class="mt-4 grid grid-cols-2 gap-4" @submit.prevent="salvar">
        <label class="col-span-2 font-medium">Título <input v-model="form.titulo" required maxlength="60" class="campo mt-1"></label>
        <label class="col-span-2 font-medium">Texto <input v-model="form.texto" maxlength="120" class="campo mt-1"></label>
        <label class="font-medium">Início <input v-model="form.inicio" type="date" required class="campo mt-1"></label>
        <label class="font-medium">Fim <input v-model="form.fim" type="date" required :min="form.inicio" class="campo mt-1"></label>
        <EscolherProdutos v-model="form.produtos" :produtos="opcoes(original)" class="col-span-2" />
        <button class="botao justify-self-start" :disabled="!form.produtos.length">Salvar</button>
      </form>
    </Janela>
    <Janela v-model="indicando" :titulo="campanha?.titulo ?? ''">
      <form v-if="campanha" class="mt-4 space-y-4" @submit.prevent="indicar(campanha, escolhidos)">
        <EscolherProdutos v-model="escolhidos" :produtos="opcoes(campanha)" :maximo="campanha.maximoPorLoja" />
        <p v-if="escolhidos.length > campanha.maximoPorLoja" class="text-alerta">O máximo mudou. Deixe até {{ contar(campanha.maximoPorLoja, 'produto', 'produtos') }}.</p>
        <button class="botao" :disabled="escolhidos.length > campanha.maximoPorLoja || (!escolhidos.length && !daLoja(campanha).length)">Salvar</button>
      </form>
    </Janela>
  </div>
</template>
