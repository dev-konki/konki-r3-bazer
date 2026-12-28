<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Promoções' })
const { acesso, pode } = useAcesso()
const { avisar } = useAviso()
const api = useApi()
const caminho = `/lojas/${acesso.value!.id}/promocoes`
const { data, error, refresh } = await useFetch<PromocoesDaLoja>(`/api${caminho}`, { immediate: pode('descontos.gerenciar') })
const situacoes = { noAr: 'No ar', agendada: 'Agendada', pausada: 'Pausada', encerrada: 'Encerrada' }

const aberta = ref(false)
const atual = ref<PromocaoGerida>()
function abrir(r?: PromocaoGerida) {
  atual.value = r
  aberta.value = true
}
async function salva() {
  aberta.value = false
  avisar('Promoção salva')
  await refresh()
}

const ocupado = ref(false)
async function enviar(r: PromocaoGerida, method: 'PATCH' | 'DELETE', aviso: string, body?: object) {
  ocupado.value = true
  if (await api(`${caminho}/${r.id}`, { method, body }) !== undefined) avisar(aviso)
  await refresh()
  ocupado.value = false
}
const excluindo = ref<PromocaoGerida>()
const confirmar = computed({ get: () => !!excluindo.value, set: (v) => { if (!v) excluindo.value = undefined } })
async function excluir() {
  const r = excluindo.value!
  excluindo.value = undefined
  await enviar(r, 'DELETE', 'Promoção excluída')
}
/** Quem ficou de fora e por quê. */
const deFora = (r: PromocaoGerida) => [
  r.naoAceitam && `${contar(r.naoAceitam, 'não aceita', 'não aceitam')} promoções`,
  r.semPreco && `${contar(r.semPreco, 'está', 'estão')} sem preço ou com preço menor que o desconto`,
].filter(Boolean).join(', e ')
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Promoções</h1>
      <button v-if="data?.limite" class="botao" :disabled="data.emUso >= data.limite" @click="abrir()">Criar promoção</button>
    </div>
    <p class="mt-1 text-nevoa">O preço muda na vitrine durante o período e volta sozinho no fim. Se duas valerem para o mesmo produto, fica o menor preço.</p>
    <p v-if="error" role="alert" class="cartao mt-6 p-8">Não deu para carregar as promoções. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <template v-else-if="data">
      <MedidorUso v-if="data.limite" rotulo="Promoções no plano, sem contar as encerradas" :usado="data.emUso" :limite="data.limite" class="cartao mt-6 p-5" />
      <p v-else class="mt-6 rounded-md bg-etiqueta px-4 py-3">
        {{ data.limite === null ? 'A loja está sem licença.' : 'O plano da loja não inclui promoções.' }}
        <template v-if="data.promocoes.length"> As que existem ficam guardadas, mas não mudam os preços.</template> Para ter promoções, fale com a plataforma.
      </p>
      <ul class="mt-4 space-y-4">
        <li v-for="r in data.promocoes" :key="r.id" class="cartao p-5">
          <div class="flex items-start justify-between gap-4">
            <div class="min-w-0">
              <h2 class="text-xl break-words">{{ r.nome }}</h2>
              <p>{{ descreverDesconto(r) }} · {{ r.alcance === 'loja' ? 'Loja toda' : r.alcance === 'produtos' ? 'Produtos específicos' : r.onde.join(', ') || 'As categorias escolhidas não existem mais' }}</p>
              <p class="mt-1 text-sm text-nevoa">{{ situacoes[r.situacao] }} · {{ formatarData(r.inicio) }} a {{ formatarData(r.fim) }}</p>
            </div>
            <Interruptor v-if="r.situacao !== 'encerrada'" :model-value="r.ativa" :disabled="ocupado" :rotulo="`Promoção ${r.nome} ligada`" @update:model-value="enviar(r, 'PATCH', $event ? 'Promoção ligada' : 'Promoção pausada', { ativa: $event })" />
          </div>
          <ul v-if="r.alcance === 'produtos'" class="mt-4 max-h-72 divide-y divide-linha overflow-y-auto border-y border-linha">
            <li v-for="p in r.escolhidos" :key="p.id" class="flex flex-wrap justify-between gap-x-4 py-2">
              <span class="min-w-0 break-words">{{ p.nome }}<span v-if="!p.publicado" class="text-sm text-nevoa"> (fora da vitrine)</span></span>
              <span v-if="p.precoNaPromocao !== null" class="tabular-nums"><s class="text-nevoa">{{ formatarPreco(p.precoCentavos!) }}</s> {{ formatarPreco(p.precoNaPromocao) }}</span>
              <span v-else class="text-sm text-nevoa">Fica de fora</span>
            </li>
          </ul>
          <p class="mt-3 text-sm text-nevoa">{{ contar(r.entram, 'produto entra', 'produtos entram') }}, contando os que estão fora da vitrine.<template v-if="deFora(r)"> Ficam de fora: {{ deFora(r) }}.</template></p>
          <div class="mt-4 flex flex-wrap gap-3">
            <button class="botao-leve" :disabled="ocupado" :aria-label="`Editar ${r.nome}`" @click="abrir(r)">Editar</button>
            <button class="botao-leve text-alerta" :disabled="ocupado" :aria-label="`Excluir ${r.nome}`" @click="excluindo = r">Excluir</button>
          </div>
        </li>
      </ul>
      <p v-if="data.limite && !data.promocoes.length" class="cartao mt-4 p-8 text-nevoa">Nenhuma promoção ainda.</p>
    </template>
    <Janela v-model="aberta" :titulo="atual ? 'Editar promoção' : 'Criar promoção'">
      <FormPromocao :caminho="caminho" :promocao="atual" @salva="salva" />
    </Janela>
    <Janela v-model="confirmar" titulo="Excluir promoção">
      <p class="mt-3">A promoção {{ excluindo?.nome }} some do painel{{ excluindo?.situacao === 'noAr' ? ', e os preços voltam ao normal agora' : '' }}.</p>
      <button class="botao mt-5" @click="excluir">Excluir</button>
    </Janela>
  </div>
</template>
