<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Coleções' })
const { acesso, pode } = useAcesso()
const { avisar } = useAviso()
const api = useApi()
const loja = acesso.value!
const caminho = `/lojas/${loja.id}/colecoes`
const { data, error, refresh } = await useFetch<ColecoesDaLoja>(`/api${caminho}`, { immediate: pode('produtos.editar') })

const aberta = ref(false)
const atual = ref<ColecaoGerida>()
function abrir(c?: ColecaoGerida) {
  atual.value = c
  aberta.value = true
}
async function salva() {
  aberta.value = false
  avisar('Coleção salva')
  await refresh()
}
const ocupado = ref(false)
async function enviar(c: ColecaoGerida, method: 'PATCH' | 'DELETE', aviso: string, body?: object) {
  ocupado.value = true
  if (await api(`${caminho}/${c.id}`, { method, body }) !== undefined) avisar(aviso)
  await refresh()
  ocupado.value = false
}
const excluindo = ref<ColecaoGerida>()
const confirmar = computed({ get: () => !!excluindo.value, set: (v) => { if (!v) excluindo.value = undefined } })
async function excluir() {
  const c = excluindo.value!
  excluindo.value = undefined
  await enviar(c, 'DELETE', 'Coleção excluída')
}
const naVitrine = (c: ColecaoGerida) => c.escolhidos.some(p => p.publicado)
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Coleções</h1>
      <button v-if="data?.limite" class="botao" :disabled="data.colecoes.length >= data.limite" @click="abrir()">Criar coleção</button>
    </div>
    <p class="mt-1 text-nevoa">Grupos de produtos sem prazo, com link próprio. Aparecem na página da loja, e a mais nova pode aparecer no início do site.</p>
    <p v-if="error" role="alert" class="cartao mt-6 p-8">Não deu para carregar as coleções. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <template v-else-if="data">
      <MedidorUso v-if="data.limite" rotulo="Coleções no plano, contando as escondidas" :usado="data.colecoes.length" :limite="data.limite" class="cartao mt-6 p-5" />
      <p v-else class="mt-6 rounded-md bg-etiqueta px-4 py-3">
        {{ data.limite === null ? 'A loja está sem licença.' : 'O plano da loja não inclui coleções.' }}
        <template v-if="data.colecoes.length"> As que existem ficam guardadas, mas não aparecem.</template> Para ter coleções, fale com a plataforma.
      </p>
      <ul class="mt-4 space-y-4">
        <li v-for="c in data.colecoes" :key="c.id" class="cartao p-5">
          <div class="flex items-start justify-between gap-4">
            <div class="min-w-0">
              <h2 class="text-xl break-words">{{ c.nome }}</h2>
              <p class="break-words">{{ c.descricao }}</p>
              <p class="mt-1 text-sm text-nevoa">{{ c.publica ? 'Aparece na loja' : 'Escondida' }} · {{ contar(c.escolhidos.length, 'produto', 'produtos') }}</p>
            </div>
            <Interruptor :model-value="c.publica" :disabled="ocupado" :rotulo="`Mostrar ${c.nome} na loja`" @update:model-value="enviar(c, 'PATCH', $event ? 'Coleção à mostra' : 'Coleção escondida', { publica: $event })" />
          </div>
          <ProdutosEscolhidos :produtos="c.escolhidos" class="mt-4" />
          <p v-if="!naVitrine(c)" class="mt-3">Nenhum produto dela está na vitrine, então a coleção não aparece.</p>
          <div class="mt-4 flex flex-wrap gap-3">
            <button class="botao-leve" :disabled="ocupado" :aria-label="`Editar ${c.nome}`" @click="abrir(c)">Editar</button>
            <template v-if="data.limite && c.publica">
              <NuxtLink :to="`/lojas/${loja.slug}/colecoes/${c.slug}`" class="botao-leve" :aria-label="`Ver ${c.nome}`">Ver coleção</NuxtLink>
              <BotaoCompartilhar :titulo="`${c.nome}, ${loja.nome}`" :caminho="`/lojas/${loja.slug}/colecoes/${c.slug}`" />
            </template>
            <button class="botao-leve text-alerta" :disabled="ocupado" :aria-label="`Excluir ${c.nome}`" @click="excluindo = c">Excluir</button>
          </div>
        </li>
      </ul>
      <p v-if="data.limite && !data.colecoes.length" class="cartao mt-4 p-8 text-nevoa">Nenhuma coleção ainda.</p>
    </template>
    <Janela v-model="aberta" :titulo="atual ? 'Editar coleção' : 'Criar coleção'">
      <FormColecao :loja-id="loja.id" :colecao="atual" @salva="salva" />
    </Janela>
    <Janela v-model="confirmar" titulo="Excluir coleção">
      <p class="mt-3">A coleção {{ excluindo?.nome }} some da página da loja, e o link dela para de funcionar. Os produtos continuam no catálogo.</p>
      <button class="botao mt-5" @click="excluir">Excluir</button>
    </Janela>
  </div>
</template>
