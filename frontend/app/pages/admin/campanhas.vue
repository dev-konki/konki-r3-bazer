<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Campanhas' })
const { avisar } = useAviso()
const api = useApi()
const { data, error, refresh } = await useFetch<CampanhasNaPlataforma>('/api/admin/campanhas')
type DoSite = CampanhasNaPlataforma['doSite'][number]
const noEspaco = (e: EspacoDoSite) => data.value?.doSite.filter(c => c.espaco === e) ?? []
const quantos = (c: DoSite) => c.lojas.reduce((n, l) => n + l.produtos.length, 0)

const aberta = ref(false)
const atual = ref<DoSite>()
function abrir(c?: DoSite) {
  atual.value = c
  aberta.value = true
}
async function salva() {
  aberta.value = false
  avisar(atual.value ? 'Campanha salva' : 'Campanha criada. As lojas serão avisadas.')
  await refresh()
}
const ocupado = ref(false)
async function enviar(c: DoSite, method: 'PATCH' | 'DELETE', aviso: string, body?: object) {
  ocupado.value = true
  if (await api(`/admin/campanhas/${c.id}`, { method, body }) !== undefined) avisar(aviso)
  await refresh()
  ocupado.value = false
}
const excluindo = ref<DoSite>()
const confirmar = computed({ get: () => !!excluindo.value, set: (v) => { if (!v) excluindo.value = undefined } })
async function excluir() {
  const c = excluindo.value!
  excluindo.value = undefined
  await enviar(c, 'DELETE', 'Campanha excluída')
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4"><h1 class="text-2xl sm:text-3xl">Campanhas</h1><button v-if="data" class="btn btn-primary" @click="abrir()">Criar campanha</button></div>
    <p class="mt-1 text-base-content/70">Você cria as campanhas do site. Cada loja decide se participa e com quais produtos.</p>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar as campanhas. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <template v-else-if="data">
      <section v-for="(nome, e) in nomesEspacos" :key="e" class="mt-8">
        <h2 class="text-xl">{{ nome }}</h2>
        <ul class="cartao mt-3 divide-y divide-base-300">
          <li v-for="c in noEspaco(e)" :key="c.id" class="p-5">
            <div class="flex items-start justify-between gap-4">
              <div class="min-w-0">
                <h3 class="text-lg break-words">{{ c.titulo }}</h3>
                <p class="break-words">{{ c.texto }}</p>
                <p class="mt-1 text-sm text-base-content/70">{{ situacoesDosDescontos[c.situacao] }} · {{ formatarData(c.inicio) }} a {{ formatarData(c.fim) }} · até {{ contar(c.maximoPorLoja, 'produto', 'produtos') }} por loja</p>
              </div>
              <Interruptor v-if="c.situacao !== 'encerrada'" :model-value="c.ativa" :disabled="ocupado" :rotulo="`Campanha ${c.titulo} ligada`" @update:model-value="enviar(c, 'PATCH', $event ? 'Campanha ligada' : 'Campanha pausada', { ativa: $event })" />
            </div>
            <details v-if="c.lojas.length" class="text-sm">
              <summary class="flex min-h-11 w-fit cursor-pointer items-center link link-primary">{{ contar(c.lojas.length, 'loja', 'lojas') }}, {{ contar(quantos(c), 'produto', 'produtos') }}</summary>
              <ul class="space-y-1 pb-2"><li v-for="(l, i) in c.lojas" :key="i" class="break-words"><span class="font-medium">{{ l.nome }}:</span> {{ l.produtos.join(', ') }}</li></ul>
            </details>
            <p v-else class="mt-2 text-sm">Nenhuma loja participa ainda. Até lá, não aparece para o cliente.</p>
            <div class="mt-3 flex flex-wrap gap-3">
              <button class="btn" :disabled="ocupado" :aria-label="`Editar ${c.titulo}`" @click="abrir(c)">Editar</button>
              <NuxtLink v-if="c.situacao === 'noAr'" :to="`/campanhas/${c.slug}`" class="btn" :aria-label="`Ver ${c.titulo}`">Ver campanha</NuxtLink>
              <button class="btn text-error" :disabled="ocupado" :aria-label="`Excluir ${c.titulo}`" @click="excluindo = c">Excluir</button>
            </div>
          </li>
          <li v-if="!noEspaco(e).length" class="p-5 text-base-content/70">Espaço livre.</li>
        </ul>
      </section>
      <section class="mt-8">
        <h2 class="text-xl">Campanhas das lojas</h2>
        <p class="mt-1 text-sm text-base-content/70">Aparecem só na página de cada loja. Sem as encerradas.<template v-if="data.dasLojas.length === 200"> Mostrando as 200 que acabam antes.</template></p>
        <ul class="cartao mt-3 divide-y divide-base-300">
          <li v-for="(c, i) in data.dasLojas" :key="i" class="flex flex-wrap items-center justify-between gap-x-5 gap-y-1 p-5">
            <div class="min-w-0"><p class="font-medium break-words">{{ c.titulo }}</p><p class="text-sm break-words text-base-content/70">{{ c.loja }} · {{ formatarData(c.inicio) }} a {{ formatarData(c.fim) }} · {{ contar(c.produtos, 'produto', 'produtos') }}</p></div>
            <span class="text-sm">{{ situacoesDosDescontos[c.situacao] }}</span>
          </li>
          <li v-if="!data.dasLojas.length" class="p-5 text-base-content/70">Nenhuma campanha.</li>
        </ul>
      </section>
    </template>
    <Janela v-model="aberta" :titulo="atual ? 'Editar campanha do site' : 'Criar campanha do site'">
      <FormCampanha :campanha="atual" @salva="salva" />
    </Janela>
    <Janela v-model="confirmar" titulo="Excluir campanha">
      <p class="mt-3">A campanha {{ excluindo?.titulo }} some do site, com as indicações das lojas, e o link dela para de funcionar. Para guardá-la, prefira pausar.</p>
      <button class="btn btn-error mt-5" @click="excluir">Excluir</button>
    </Janela>
  </div>
</template>
