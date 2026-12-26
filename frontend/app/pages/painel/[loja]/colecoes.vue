<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Coleções' })
const loja = useLojaDoPainel()
const { produtosDaLoja, limite } = useDados()
const { registrar } = useAcoes()
const { avisar } = useAviso()
const cheio = computed(() => loja.colecoes.length >= limite(loja, 'colecoes'))
const vazia = () => ({ id: '', nome: '', descricao: '', produtos: [] as string[], publica: true })
const form = ref<Colecao>(vazia())
const aberta = ref(false)
function abrir(c?: Colecao) {
  form.value = c ? { ...c, produtos: [...c.produtos] } : vazia()
  aberta.value = true
}
function salvar() {
  const atual = loja.colecoes.find(c => c.id === form.value.id)
  if (atual) Object.assign(atual, form.value)
  else loja.colecoes.push({ ...form.value, id: `${criarSlug(form.value.nome) || 'colecao'}-${loja.colecoes.length + 1}` })
  registrar(atual ? 'Editou a coleção' : 'Criou a coleção', form.value.nome, { lojaId: loja.id })
  aberta.value = false
  avisar('Coleção salva')
}
function excluir(c: Colecao) {
  loja.colecoes = loja.colecoes.filter(x => x.id !== c.id)
  registrar('Excluiu a coleção', c.nome, { lojaId: loja.id })
  avisar('Coleção excluída. Os produtos continuam no catálogo.')
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Coleções</h1>
      <button class="botao" :disabled="cheio" @click="abrir()">Criar coleção</button>
    </div>
    <p class="mt-1 text-nevoa">Grupos de produtos com link próprio, para uma estação ou promoção.</p>
    <MedidorUso rotulo="Coleções" :usado="loja.colecoes.length" :limite="limite(loja, 'colecoes')" class="cartao mt-6 p-5" />
    <ul class="mt-4 space-y-4">
      <li v-for="c in loja.colecoes" :key="c.id" class="cartao p-5">
        <div class="flex items-start justify-between gap-4">
          <div><h2 class="text-xl">{{ c.nome }}</h2><p>{{ c.descricao }}</p><p class="mt-1 text-sm text-nevoa">{{ contar(c.produtos.length, 'produto', 'produtos') }}</p></div>
          <Interruptor v-model="c.publica" :rotulo="`Mostrar ${c.nome} na página da loja`" />
        </div>
        <div class="mt-4 flex flex-wrap gap-3">
          <button class="botao-leve" @click="abrir(c)">Editar</button>
          <NuxtLink v-if="c.publica" :to="{ path: `/lojas/${loja.slug}`, query: { colecao: c.id } }" class="botao-leve">Ver na loja</NuxtLink>
          <button class="botao-leve text-alerta" @click="excluir(c)">Excluir</button>
        </div>
      </li>
    </ul>
    <p v-if="!loja.colecoes.length" class="cartao mt-4 p-8 text-nevoa">Nenhuma coleção ainda.</p>
    <Janela v-model="aberta" :titulo="form.id ? 'Editar coleção' : 'Criar coleção'">
      <form class="mt-4 space-y-4" @submit.prevent="salvar">
        <label class="block font-medium">Nome <input v-model="form.nome" required class="campo mt-1"></label>
        <label class="block font-medium">Descrição <input v-model="form.descricao" class="campo mt-1"></label>
        <EscolherProdutos v-model="form.produtos" :produtos="produtosDaLoja(loja.id)" />
        <button class="botao">Salvar</button>
      </form>
    </Janela>
  </div>
</template>
