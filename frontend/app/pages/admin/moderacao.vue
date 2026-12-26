<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Moderação' })
const { dados, loja, produto } = useDados()
const { moderar, mudarSituacao, registrar, notificar } = useAcoes()
const { avisar } = useAviso()
const mostrar = ref<'abertas' | 'todas'>('abertas')
const denuncias = computed(() => dados.value.denuncias.filter(d => mostrar.value === 'todas' || d.situacao === 'aberta'))
const analise = computed(() => dados.value.produtos.filter(p => p.moderacao === 'pendente'))
const nome = (d: Denuncia) => d.tipo === 'loja' ? loja(d.alvoId)?.nome : produto(d.alvoId)?.nome
const lojaDe = (d: Denuncia) => loja(d.tipo === 'loja' ? d.alvoId : produto(d.alvoId)?.lojaId ?? '')
function resolver(d: Denuncia, acao: 'descartar' | 'avisar' | 'tirar') {
  d.situacao = acao === 'descartar' ? 'descartada' : 'procedente'
  registrar(acao === 'descartar' ? 'Descartou a denúncia' : 'Aceitou a denúncia', nome(d) ?? 'item removido', { lojaId: lojaDe(d)?.id })
  if (acao === 'avisar' && lojaDe(d)) {
    notificar(lojaDe(d)!.id, 'Revise uma informação', `${nome(d)}: ${d.motivo.toLowerCase()}. ${d.texto}`)
    avisar('Loja avisada')
  }
  if (acao === 'tirar') {
    const p = produto(d.alvoId)
    if (d.tipo === 'produto' && p) moderar(p, 'reprovado')
    if (d.tipo === 'loja' && lojaDe(d)) mudarSituacao(lojaDe(d)!, 'suspensa')
  }
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Moderação</h1>
    <div class="mt-6 flex items-center justify-between gap-4">
      <h2 class="text-xl">Denúncias</h2>
      <select v-model="mostrar" class="campo w-36!" aria-label="Mostrar denúncias"><option value="abertas">Abertas</option><option value="todas">Todas</option></select>
    </div>
    <ul class="mt-3 space-y-4">
      <li v-for="d in denuncias" :key="d.id" class="cartao p-5">
        <h3 class="text-lg">{{ d.motivo }}</h3>
        <p class="text-sm text-nevoa">{{ d.tipo === 'loja' ? 'Loja' : 'Produto' }} {{ nome(d) ?? 'já removido' }}<template v-if="d.tipo === 'produto' && lojaDe(d)">, {{ lojaDe(d)?.nome }}</template> · {{ d.quando }}</p>
        <p v-if="d.texto" class="mt-2">{{ d.texto }}</p>
        <div v-if="d.situacao === 'aberta'" class="mt-4 flex flex-wrap gap-3">
          <button v-if="nome(d)" class="botao" @click="resolver(d, 'avisar')">Pedir correção</button>
          <button v-if="nome(d)" class="botao-leve" @click="resolver(d, 'tirar')">{{ d.tipo === 'loja' ? 'Suspender loja' : 'Tirar da vitrine' }}</button>
          <button class="botao-leve" @click="resolver(d, 'descartar')">Descartar</button>
        </div>
        <p v-else class="mt-2 text-sm font-medium">{{ d.situacao === 'procedente' ? 'Aceita' : 'Descartada' }}</p>
      </li>
    </ul>
    <p v-if="!denuncias.length" class="cartao p-6 text-nevoa">Nenhuma denúncia aberta.</p>

    <h2 class="mt-10 text-xl">Produtos em análise</h2>
    <ul v-if="analise.length" class="cartao mt-3 divide-y divide-linha">
      <li v-for="p in analise" :key="p.id" class="flex flex-wrap items-center gap-4 p-4">
        <ProdutoFoto :produto="p" class="w-14 rounded" />
        <div class="min-w-40 flex-1"><p class="font-medium">{{ p.nome }}</p><p class="text-sm text-nevoa">{{ loja(p.lojaId)?.nome }}</p></div>
        <button class="botao" :aria-label="`Aprovar ${p.nome}`" @click="moderar(p, 'aprovado')">Aprovar</button>
        <button class="botao-leve" :aria-label="`Reprovar ${p.nome}`" @click="moderar(p, 'reprovado')">Reprovar</button>
      </li>
    </ul>
    <p v-else class="cartao mt-3 p-6 text-nevoa">Nada para analisar.</p>

    <h2 class="mt-10 text-xl">Avaliações</h2>
    <ul class="cartao mt-3 divide-y divide-linha">
      <li v-for="a in dados.avaliacoes" :key="a.id" class="flex items-center justify-between gap-4 px-5 py-3">
        <div><p>{{ a.texto }}</p><p class="text-sm text-nevoa">{{ a.autor }}, nota {{ a.nota }}, {{ loja(a.lojaId)?.nome }}</p></div>
        <Interruptor v-model="a.visivel" :rotulo="`Mostrar a avaliação de ${a.autor}`" />
      </li>
    </ul>
  </div>
</template>
