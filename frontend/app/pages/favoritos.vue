<script setup lang="ts">
useHead({ title: 'Favoritos' })
const conta = useConta()
const { quantos } = useFavoritos()
const { data, error, refresh } = await useFetch<Favoritos>('/api/cliente/favoritos', { immediate: !!conta.value })
// Bloqueada ou excluída: a API diz qual.
const recusa = computed(() => error.value?.statusCode === 403 ? (error.value.data as { erro?: string })?.erro ?? 'Esta conta não tem acesso.' : '')
// Tirar um coração, aqui, tira o item da lista.
watch(quantos, () => { if (conta.value) refresh() })
const vazia = computed(() => !data.value?.produtos.length && !data.value?.lojas.length)
const dentro = computed(() => data.value?.produtos.filter(p => p.naVitrine) ?? [])
const fora = computed(() => data.value?.produtos.filter(p => !p.naVitrine) ?? [])
const lojas = computed(() => data.value?.lojas.filter(l => l.naVitrine) ?? [])
const lojasFora = computed(() => data.value?.lojas.filter(l => !l.naVitrine) ?? [])
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl">Favoritos</h1>
    <div v-if="!conta" class="cartao mt-6 p-8">
      <h2 class="text-xl">Entre para guardar os seus favoritos</h2>
      <p class="mt-1 text-base-content/70">Eles ficam na sua conta e aparecem em qualquer aparelho.</p>
      <a :href="enderecoLogin('cliente', '/favoritos')" class="btn btn-primary mt-5">Entrar como cliente</a>
    </div>
    <p v-else-if="recusa" role="alert" class="cartao mt-6 p-8">{{ recusa }} <NuxtLink to="/conta" class="link link-primary">Ir para a minha conta</NuxtLink></p>
    <Alerta tipo="erro" v-else-if="error" role="alert" class="mt-6">Não deu para carregar os favoritos. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <div v-else-if="vazia" class="cartao mt-6 p-8">
      <h2 class="text-xl">Nada salvo ainda</h2>
      <p class="mt-1 text-base-content/70">Toque no coração de um produto ou de uma loja para guardar aqui.</p>
      <NuxtLink to="/buscar" class="btn btn-primary mt-5">Ver produtos</NuxtLink>
    </div>
    <template v-else>
      <section v-if="dentro.length" class="mt-6">
        <h2 class="text-2xl">Produtos</h2>
        <div class="mt-4 grid grid-cols-2 gap-x-4 gap-y-8 lg:grid-cols-4">
          <CartaoVitrine v-for="p in dentro" :key="`${p.loja}/${p.slug}`" :produto="p" mostrar-loja />
        </div>
      </section>
      <section v-if="lojas.length" class="mt-12">
        <h2 class="text-2xl">Lojas</h2>
        <div class="mt-4 grid gap-4 md:grid-cols-2"><CartaoLoja v-for="l in lojas" :key="l.slug" :loja="l" titulo="h3" /></div>
      </section>
      <section v-if="fora.length || lojasFora.length" class="mt-12">
        <h2 class="text-2xl">Fora da vitrine</h2>
        <p class="mt-1 text-base-content/70">Podem voltar. Se a loja estiver aberta, pergunte a ela.</p>
        <ul class="cartao mt-4 divide-y divide-base-300">
          <li v-for="p in fora" :key="`${p.loja}/${p.slug}`" class="flex items-center justify-between gap-4 px-5 py-3">
            <div class="min-w-0">
              <p class="font-medium break-words">{{ p.nome }}</p>
              <NuxtLink v-if="p.lojaNaVitrine" :to="`/lojas/${p.loja}`" class="flex min-h-11 w-fit items-center link link-primary">Ver {{ p.nomeLoja }}</NuxtLink>
              <p v-else class="text-sm text-base-content/70">{{ p.nomeLoja }}</p>
            </div>
            <BotaoFavorito tipo="produtos" :chave="`${p.loja}/${p.slug}`" :nome="p.nome" />
          </li>
          <li v-for="l in lojasFora" :key="l.slug" class="flex items-center justify-between gap-4 px-5 py-3">
            <div class="min-w-0"><p class="font-medium break-words">{{ l.nome }}</p><p class="text-sm text-base-content/70">Loja</p></div>
            <BotaoFavorito tipo="lojas" :chave="l.slug" :nome="l.nome" />
          </li>
        </ul>
      </section>
    </template>
  </div>
</template>
