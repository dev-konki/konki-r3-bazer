<script setup lang="ts">
const rota = useRoute()
const { dados, lojasVisiveis, produtosDaCampanha, temRecurso } = useDados()
/** Preenchida quando a campanha é de uma loja só. */
const loja = computed(() => lojasVisiveis.value.find(l => temRecurso(l, 'campanhas') && l.campanhas.some(c => c.id === rota.params.id)))
const campanha = computed(() => (loja.value?.campanhas ?? dados.value.campanhas).find(c => c.id === rota.params.id && situacaoPeriodo(c) === 'No ar'))
if (!campanha.value) throw createError({ statusCode: 404, message: 'Campanha não encontrada', fatal: true })
useSeoMeta({ title: () => campanha.value?.titulo, description: () => campanha.value?.texto })
const produtos = computed(() => campanha.value ? produtosDaCampanha(campanha.value) : [])
</script>

<template>
  <div v-if="campanha" class="conteudo pt-8">
    <NuxtLink v-if="loja" :to="`/lojas/${loja.slug}`" class="mb-2 flex min-h-11 w-fit items-center text-anil underline underline-offset-4">{{ loja.nome }}</NuxtLink>
    <h1 class="text-4xl font-bold">{{ campanha.titulo }}</h1>
    <p class="mt-2 max-w-prose text-lg">{{ campanha.texto }}</p>
    <p class="mt-1 text-sm text-nevoa">Até {{ formatarData(campanha.fim) }}</p>
    <BotaoCompartilhar :titulo="campanha.titulo" :caminho="rota.path" class="mt-4" />
    <GradeProdutos v-if="produtos.length" :produtos="produtos" :esconder-loja="!!loja" class="mt-8" />
    <p v-else class="cartao mt-8 p-8 text-nevoa">Ainda não há peças nesta campanha.</p>
  </div>
</template>
