<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Estatísticas' })
const { acesso, pode } = useAcesso()
const loja = acesso.value!
const dias = ref(30)
const { data, error, status, refresh } = await useFetch<EstatisticasDaLoja>(`/api/lojas/${loja.id}/estatisticas`, { query: { dias }, immediate: pode('relatorios.ver') })
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Estatísticas</h1>
    <p class="mt-1 text-base-content/70">Quantas vezes as páginas foram abertas e os contatos, tocados. A mesma pessoa pode contar mais de uma vez. Quem entrou como lojista não conta.</p>
    <AcessosNoPeriodo
      v-model:dias="dias" :dados="data" :erro="!!error" :carregando="status === 'pending'"
      vazio="Ainda não há visitas contadas. A contagem começa quando alguém abrir a página da loja ou de um produto." @tentar="refresh()"
    >
      <template v-if="data">
        <ListaBarras titulo="Produtos mais vistos" :itens="contados(data.produtos.visita)" />
        <ListaBarras titulo="Mais toques no WhatsApp" :itens="contados(data.produtos.whatsapp)" />
        <ListaBarras titulo="Mais toques em outros contatos" :itens="contados(data.produtos.contato)" />
        <ListaBarras titulo="Mais compartilhados" :itens="contados(data.produtos.compartilhamento)" />
        <ListaBarras v-if="data.cupons.length" titulo="Cupons mais usados" :itens="contados(data.cupons)" />
      </template>
    </AcessosNoPeriodo>
  </div>
</template>
