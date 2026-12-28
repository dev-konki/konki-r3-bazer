<script setup lang="ts">
useHead({ title: 'Termos de uso' })
const rota = useRoute()
const cliente = rota.query.como === 'cliente'
const como: TipoConta = cliente ? 'cliente' : 'lojista'
const pedido = String(rota.query.para ?? '')
// Só caminhos do próprio site.
const para = /^\/(?![/\\])/.test(pedido) ? pedido : cliente ? '/conta' : '/painel'

const { data, error } = await useFetch<{ aceitouTermos: boolean }>(cliente ? '/api/cliente' : '/api/eu')
if (error.value?.statusCode === 401) await irParaLogin(para, como)
else if (data.value?.aceitouTermos) await navigateTo(para)
const recusa = computed(() => error.value && ((error.value.data as { erro?: string } | undefined)?.erro ?? 'O sistema está fora do ar. Tente de novo em instantes.'))

const api = useApi(como)
const li = ref(false)
const ocupado = ref(false)
async function aceitar() {
  ocupado.value = true
  const deu = await api(cliente ? '/cliente/termos' : '/eu/termos', { method: 'PUT', body: { versao: VERSAO_DOS_TERMOS } }) !== undefined
  // Recarrega: a página seguinte lê de novo quem entrou e salva o favorito escolhido antes do login.
  if (deu) return navigateTo(para, { external: true })
  ocupado.value = false
}
</script>

<template>
  <div class="conteudo pt-12">
    <h1 class="text-3xl">Antes de continuar</h1>
    <p v-if="recusa" role="alert" class="cartao mt-6 max-w-2xl p-8">{{ recusa }}</p>
    <form v-else class="cartao mt-6 max-w-2xl p-6" @submit.prevent="aceitar">
      <p v-if="cliente">Para salvar favoritos, você precisa aceitar os termos de uso. Ver produtos e falar com as lojas não depende disso.</p>
      <p v-else>Para usar o painel, você precisa aceitar os termos de uso.</p>
      <p class="mt-3">Leia os <a href="/termos" target="_blank" class="text-anil underline underline-offset-4">termos de uso</a> e a <a href="/privacidade" target="_blank" class="text-anil underline underline-offset-4">política de privacidade</a>. Eles abrem em outra aba.</p>
      <label class="mt-5 flex min-h-11 items-start gap-3">
        <input v-model="li" type="checkbox" required class="mt-1 size-5 shrink-0 accent-anil">
        <span v-if="cliente">Tenho 18 anos ou mais, li e aceito os termos de uso.</span>
        <span v-else>Li e aceito os termos de uso. Se eu for dono de uma empresa na Konki, aceito também em nome dela.</span>
      </label>
      <button class="botao mt-5" :disabled="ocupado">Aceitar e continuar</button>
    </form>
    <form method="post" action="/auth/sair" class="mt-6"><button class="botao-leve">Sair sem aceitar</button></form>
    <p v-if="cliente && !recusa" class="mt-4 text-sm text-nevoa">Também dá para <NuxtLink to="/conta" class="text-anil underline underline-offset-4">excluir a conta</NuxtLink>.</p>
  </div>
</template>
