<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Banners' })
const loja = useLojaDoPainel()
const { produtosDaLoja } = useDados()
const { avisar } = useAviso()
const form = reactive({ titulo: '', texto: '' })
const produtos = computed(() => produtosDaLoja(loja.id).filter(p => p.publicado))
function criar() {
  loja.banners.push({ id: novoId('b'), ...form, ativo: true })
  Object.assign(form, { titulo: '', texto: '' })
  avisar('Banner no ar')
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Banners e lançamentos</h1>
    <p class="mt-1 text-nevoa">Aparecem no topo da página da loja.</p>
    <ul class="mt-6 space-y-4">
      <li v-for="b in loja.banners" :key="b.id" class="cartao p-5">
        <div class="flex items-center gap-4">
          <div class="flex-1 rounded-lg bg-etiqueta px-5 py-4" :class="!b.ativo && 'opacity-50'"><p class="font-titulo text-xl font-semibold">{{ b.titulo }}</p><p>{{ b.texto }}</p></div>
          <Interruptor v-model="b.ativo" :rotulo="`Mostrar o banner ${b.titulo}`" />
        </div>
        <button class="mt-2 min-h-11 text-sm text-alerta underline underline-offset-4" @click="loja.banners = loja.banners.filter(x => x.id !== b.id)">Excluir</button>
      </li>
    </ul>
    <form class="cartao mt-4 space-y-4 p-5" @submit.prevent="criar">
      <h2 class="text-xl">Novo banner</h2>
      <label class="block font-medium">Título <input v-model="form.titulo" required maxlength="60" class="campo mt-1"></label>
      <label class="block font-medium">Texto <input v-model="form.texto" maxlength="120" class="campo mt-1"></label>
      <button class="botao">Criar banner</button>
    </form>
    <section class="cartao mt-6 p-5">
      <h2 class="text-xl">Lançamentos</h2>
      <p class="text-sm text-nevoa">O produto ganha o aviso "Lançamento" em toda a plataforma.</p>
      <ul class="mt-2 divide-y divide-linha">
        <li v-for="p in produtos" :key="p.id" class="flex min-h-12 items-center justify-between gap-4">{{ p.nome }}<Interruptor v-model="p.lancamento" :rotulo="`Marcar ${p.nome} como lançamento`" /></li>
      </ul>
    </section>
  </div>
</template>
