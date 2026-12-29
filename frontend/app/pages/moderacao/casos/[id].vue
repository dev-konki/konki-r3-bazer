<script setup lang="ts">
definePageMeta({ layout: 'painel' })
const { avisar } = useAviso()
const { eu } = useAcesso()
const api = useApi()
const caminho = `/moderacao/casos/${encodeURIComponent(String((useRoute().params as Record<string, string>).id))}`
const { data, error, refresh } = await useFetch<CasoDaModeracao>(`/api${caminho}`)
if (!data.value) {
  const { statusCode, data: corpo } = error.value ?? {}
  throw createError({ statusCode: statusCode === 404 || statusCode === 422 ? statusCode : 502, fatal: true,
    message: statusCode === 404 ? 'Caso não encontrado' : (corpo as { erro?: string } | undefined)?.erro ?? 'Não deu para carregar o caso' })
}
const caso = computed(() => data.value!)
const produto = computed(() => caso.value.dadosDoProduto)
const loja = computed(() => caso.value.dadosDaLoja)
useHead({ title: () => `Caso nº ${caso.value.numero}` })

interface Passo { nome: string, explica: string, texto?: string, opcional?: boolean, perigo?: boolean, feito: string }
/** Em ordem de uso. A API diz quais cabem agora. */
const passos = computed<Record<AcaoModeracao, Passo>>(() => {
  const fora = produto.value?.retirado
  const resposta = caso.value.lojaSabe ? 'Resposta para a loja' : 'Anotação para a equipe'
  return {
    assumir: { nome: 'Assumir o caso', explica: '', feito: 'O caso está com você' },
    pedir_correcao: { nome: 'Pedir correção', explica: 'A loja recebe um aviso e tem 5 dias úteis para responder. Enquanto isso, nada sai do ar.', texto: 'O que a loja precisa corrigir', feito: 'Pedido enviado à loja' },
    retirar: { nome: fora ? 'Manter fora da vitrine' : 'Tirar da vitrine', perigo: !fora, texto: 'Motivo, para a loja',
      explica: 'O produto some para os clientes, e a loja não consegue publicá-lo de novo. Ela recebe o motivo e pode contestar uma vez.', feito: 'Caso encerrado, com o produto fora da vitrine' },
    desativar_loja: { nome: 'Tirar a loja do ar', perigo: true, texto: 'Motivo, para a loja',
      explica: 'A loja e todos os produtos dela somem para os clientes. Nada é apagado. Fora os casos urgentes, peça antes uma correção: os termos prometem 5 dias.', feito: 'Caso encerrado, com a loja fora do ar' },
    sem_problema: { nome: fora ? 'Liberar o produto' : 'Encerrar sem problema', texto: resposta, opcional: true,
      explica: fora ? 'A loja volta a poder publicar o produto.' : 'Nada muda para a loja nem para os clientes.', feito: fora ? 'Produto liberado' : 'Caso encerrado' },
    corrigido: { nome: 'Encerrar como corrigido', texto: resposta, opcional: true, explica: fora ? 'A loja volta a poder publicar o produto.' : 'A loja resolveu o problema.', feito: 'Caso encerrado' },
    encaminhar: { nome: 'Encaminhar à administração', explica: 'Só quem administra a plataforma poderá decidir. É o caminho para tirar uma loja do ar.', texto: 'O que precisa ser decidido', feito: 'Caso encaminhado' },
    passar: { nome: 'Passar para outra pessoa', explica: '', feito: 'Caso passado' },
    devolver: { nome: 'Devolver à fila', explica: '', feito: 'O caso voltou para a fila' },
    reabrir: { nome: 'Reabrir', explica: 'O caso volta com você. O que foi decidido continua valendo até a nova decisão.', texto: 'Por que reabrir', feito: 'Caso reaberto, com você' },
    anotar: { nome: 'Anotar', explica: 'Só a equipe de moderação lê.', texto: 'Anotação', feito: 'Anotação guardada' },
  }
})
const decisoes: AcaoModeracao[] = ['assumir', 'pedir_correcao', 'retirar', 'desativar_loja', 'sem_problema', 'corrigido', 'reabrir']
const cabem = (quais: AcaoModeracao[]) => quais.filter(a => caso.value.acoes.includes(a))
const principais = computed(() => cabem(decisoes))
const outras = computed(() => cabem(['anotar', 'passar', 'devolver', 'encaminhar']))

const ocupado = ref(false)
const acao = ref<AcaoModeracao>()
const aberta = computed({ get: () => !!acao.value, set: (v) => { if (!v) acao.value = undefined } })
const passo = computed(() => acao.value && passos.value[acao.value])
const form = reactive({ texto: '', para: '' })
const colegas = ref<ColegaModeracao[]>([])
async function agir(a: AcaoModeracao) {
  ocupado.value = true
  const { feito } = passos.value[a]
  if (await api(`${caminho}/acoes`, { method: 'POST', body: { acao: a, ...form } }) !== undefined) {
    avisar(feito)
    acao.value = undefined
  }
  // Também depois de uma recusa: outra pessoa pode ter mexido no caso.
  await Promise.all([refresh(), atualizarContagens()])
  ocupado.value = false
}
async function escolher(a: AcaoModeracao) {
  Object.assign(form, { texto: '', para: '' })
  if (a === 'passar') {
    const lista = await api<ColegaModeracao[]>(`${caminho}/colegas`)
    if (!lista) return
    colegas.value = lista
  }
  if (a === 'passar' || passos.value[a].texto) acao.value = a
  else await agir(a)
}
</script>

<template>
  <div>
    <p class="text-base-content/70">Caso nº {{ caso.numero }} · aberto em {{ formatarData(caso.abertoEm) }}</p>
    <h1 class="mt-1 text-2xl sm:text-3xl break-words">{{ caso.produto || caso.loja }}</h1>
    <p class="mt-2">{{ motivosModeracao[caso.motivo] }} · {{ situacaoDoCaso(caso) }}</p>
    <p v-if="caso.situacao !== 'encerrado'" class="mt-1" :class="caso.atrasado && 'font-semibold text-error'"><strong v-if="caso.urgente" class="text-error">Urgente. </strong>{{ prazoDoCaso(caso) }}</p>
    <Alerta v-if="caso.contestado && caso.situacao !== 'encerrado'" class="mt-4">A loja contestou a decisão. Se puder, deixe a nova análise com quem não decidiu da primeira vez.</Alerta>
    <Alerta v-if="caso.encaminhado && !eu?.adminPlataforma" class="mt-4">Este caso está com a administração.</Alerta>

    <section v-if="principais.length || outras.length" class="cartao mt-6 p-4 sm:p-5">
      <h2 class="text-lg">O que fazer</h2>
      <div v-if="principais.length" class="mt-3 flex flex-wrap gap-3">
        <button v-for="(a, i) in principais" :key="a" :class="['btn', passos[a].perigo ? 'btn-error btn-outline' : !i && 'btn-primary']" :disabled="ocupado" @click="escolher(a)">{{ passos[a].nome }}</button>
      </div>
      <div class="mt-2 flex flex-wrap gap-x-5">
        <button v-for="a in outras" :key="a" class="min-h-11 text-sm link link-primary" :disabled="ocupado" @click="escolher(a)">{{ passos[a].nome }}</button>
      </div>
    </section>

    <section class="cartao mt-6 p-4 sm:p-5">
      <h2 class="text-lg">{{ caso.alvo === 'loja' ? 'A loja' : 'O produto' }}</h2>
      <template v-if="produto">
        <Alerta v-if="produto.mudouEm" class="mt-2">A loja mudou o produto em {{ formatarMomento(produto.mudouEm) }}, depois de o caso ser aberto. Quem denunciou pode ter visto outra coisa.</Alerta>
        <ul v-if="produto.fotos.length" class="mt-3 flex flex-wrap gap-3">
          <li v-for="(f, i) in produto.fotos" :key="f"><a :href="urlImagem(f, 1600)" target="_blank" rel="noopener"><img :src="urlImagem(f, 400)" :alt="`Foto ${i + 1} de ${produto.nome}, ampliar`" class="aspect-4/5 w-28 rounded bg-base-300 object-cover"></a></li>
        </ul>
        <p class="mt-3 break-words">{{ [produto.nome, produto.marca, produto.precoCentavos === null ? 'Sem preço' : formatarPreco(produto.precoCentavos)].filter(Boolean).join(' · ') }}</p>
        <p v-if="produto.descricao" class="mt-2 max-w-prose break-words whitespace-pre-line">{{ produto.descricao }}</p>
        <p class="mt-2 text-sm" :class="produto.retirado ? 'font-semibold text-error' : 'text-base-content/70'">{{ produto.retirado ? 'Fora da vitrine pela moderação' : produto.naVitrine ? 'Está na vitrine' : 'Não está na vitrine' }}</p>
        <a v-if="produto.naVitrine && loja.ativa" :href="`/lojas/${loja.slug}/${produto.slug}`" target="_blank" rel="noopener" class="flex min-h-11 w-fit items-center link link-primary">Ver o produto no site</a>
      </template>
      <p v-else-if="caso.alvo === 'produto'" class="mt-2">A loja excluiu este produto. Se foi por causa do problema, encerre como corrigido.</p>
      <template v-else>
        <img v-if="loja.logo" :src="urlImagem(loja.logo, 400)" :alt="`Logotipo da ${caso.loja}`" class="mt-3 max-h-24 rounded">
        <p v-if="loja.descricao" class="mt-3 max-w-prose break-words whitespace-pre-line">{{ loja.descricao }}</p>
      </template>
      <div class="mt-4 border-t border-base-300 pt-3">
        <p class="font-medium">{{ caso.loja }}<span v-if="!loja.ativa" class="text-error"> · fora do ar</span></p>
        <p class="text-sm text-base-content/70">{{ loja.procedentes ? `${contar(loja.procedentes, 'caso anterior', 'casos anteriores')} em que precisou mudar algo` : 'Nenhum caso anterior em que precisou mudar algo' }}</p>
        <div class="flex flex-wrap gap-x-5">
          <a v-if="loja.ativa" :href="`/lojas/${loja.slug}`" target="_blank" rel="noopener" class="flex min-h-11 items-center text-sm link link-primary">Ver a loja no site</a>
          <NuxtLink v-if="eu?.adminPlataforma" :to="`/admin/lojas/${loja.id}`" class="flex min-h-11 items-center text-sm link link-primary">{{ loja.ativa ? 'Abrir na administração' : 'Abrir na administração, onde dá para reativar' }}</NuxtLink>
        </div>
      </div>
    </section>

    <section v-if="caso.denuncias.length" class="cartao mt-6 p-4 sm:p-5">
      <h2 class="text-lg">{{ contar(caso.quantasDenuncias, 'denúncia', 'denúncias') }}</h2>
      <ul class="mt-1 divide-y divide-base-300">
        <li v-for="(d, i) in caso.denuncias" :key="i" class="py-3">
          <p class="font-medium">{{ motivosModeracao[d.motivo] }}</p>
          <p v-if="d.texto" class="mt-1 break-words whitespace-pre-line">{{ d.texto }}</p>
          <p class="text-sm text-base-content/70">{{ formatarMomento(d.quando) }}</p>
        </li>
      </ul>
    </section>

    <section class="cartao mt-6 p-4 sm:p-5">
      <h2 class="text-lg">Histórico</h2>
      <ol v-if="caso.eventos.length" class="mt-1 divide-y divide-base-300">
        <li v-for="(e, i) in caso.eventos" :key="i" class="py-3">
          <p>{{ descreverEvento(e) }}<span v-if="e.paraLoja" class="text-sm text-base-content/70"> · a loja vê</span></p>
          <p v-if="e.texto" class="mt-1 break-words whitespace-pre-line">{{ e.texto }}</p>
          <p class="text-sm text-base-content/70">{{ formatarMomento(e.quando) }}</p>
        </li>
      </ol>
      <p v-else class="mt-2 text-base-content/70">Ninguém mexeu neste caso ainda.</p>
    </section>

    <section v-if="caso.outros.length" class="mt-8">
      <h2 class="text-xl">Outros casos desta loja</h2>
      <ul class="mt-3 space-y-3"><CartaoCaso v-for="c in caso.outros" :key="c.id" :caso="c" /></ul>
    </section>

    <Janela v-model="aberta" :titulo="passo?.nome ?? ''">
      <form v-if="acao && passo" class="mt-3 space-y-4" @submit.prevent="agir(acao)">
        <p v-if="passo.explica">{{ passo.explica }}</p>
        <template v-if="acao === 'passar'">
          <label v-if="colegas.length" class="block font-medium">Para quem
            <select v-model="form.para" required class="select w-full mt-1"><option value="" disabled>Escolha</option><option v-for="c in colegas" :key="c.id" :value="c.id">{{ c.nome }}{{ c.admin ? ', administração' : '' }}</option></select>
          </label>
          <p v-else>Não há mais ninguém que possa receber este caso.</p>
        </template>
        <label v-else class="block font-medium">{{ passo.texto }}{{ passo.opcional ? ' (opcional)' : '' }}
          <textarea v-model="form.texto" maxlength="1000" rows="4" :required="!passo.opcional" class="textarea w-full mt-1" />
        </label>
        <div class="flex flex-wrap gap-3">
          <button class="btn" :class="passo.perigo ? 'btn-error' : 'btn-primary'" :disabled="ocupado || acao === 'passar' && !colegas.length">{{ passo.nome }}</button>
          <button type="button" class="btn" @click="aberta = false">Cancelar</button>
        </div>
      </form>
    </Janela>
  </div>
</template>
