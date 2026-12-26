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
const paginas = computed(() => Math.max(1, Math.ceil((data.value?.total ?? 0) / (data.value?.porPagina ?? 1))))
const filtrando = computed(() => busca.value !== '' || situacao.value !== '')

type Item = PaginaProdutos['produtos'][number]
const excluindo = ref<Item>()
const confirmar = computed({ get: () => !!excluindo.value, set: (v) => { if (!v) excluindo.value = undefined } })
const ocupado = ref(false)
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
    <div class="mt-6 grid gap-3 sm:grid-cols-[1fr_14rem]">
      <input v-model="digitado" type="search" maxlength="100" class="campo" placeholder="Nome, marca ou referência" aria-label="Buscar produtos da loja">
      <select v-model="situacao" class="campo" aria-label="Mostrar">
        <option value="">Todos</option>
        <option value="publicados">Publicados</option>
        <option value="rascunhos">Rascunhos</option>
        <option value="indisponiveis">Indisponíveis</option>
      </select>
    </div>

    <p v-if="error" role="alert" class="cartao mt-4 p-8">Não deu para carregar os produtos. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <template v-else-if="data?.produtos.length">
      <p class="mt-4 text-sm text-nevoa" role="status">{{ contar(data.total, 'produto', 'produtos') }}</p>
      <ul class="cartao mt-2 divide-y divide-linha" :aria-busy="status === 'pending'">
        <li v-for="p in data.produtos" :key="p.id" class="flex flex-wrap items-center gap-x-4 gap-y-1 p-4">
          <img v-if="p.foto" :src="urlImagem(p.foto, 400)" alt="" loading="lazy" class="aspect-4/5 w-14 rounded bg-linha object-cover">
          <span v-else class="grid aspect-4/5 w-14 place-items-center rounded bg-parede text-center text-xs text-nevoa">Sem foto</span>
          <div class="min-w-0 flex-1 basis-40">
            <NuxtLink :to="`/painel/${loja.slug}/produtos/${p.id}`" class="font-medium break-words underline underline-offset-4">{{ p.nome }}</NuxtLink>
            <p class="text-sm break-words text-nevoa">{{ [p.referencia, p.subcategoria, p.precoCentavos === null ? 'Sem preço' : formatarPreco(p.precoCentavos)].filter(Boolean).join(' · ') }}</p>
            <p class="text-sm">{{ p.publicado ? 'Publicado' : 'Rascunho' }}<template v-if="!p.disponivel">, indisponível</template></p>
          </div>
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
