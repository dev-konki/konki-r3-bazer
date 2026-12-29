<script setup lang="ts">
useHead({ title: 'Entrar' })
const rota = useRoute()
const erros: Record<string, string> = {
  bloqueada: 'Esta conta está bloqueada. Fale com a plataforma.',
  outra: 'Esta conta não é de cliente. Para cuidar de uma loja, entre como lojista.',
}
const erro = computed(() => rota.query.erro ? erros[String(rota.query.erro)] ?? 'O login não foi concluído ou demorou demais. Tente de novo.' : '')
</script>

<template>
  <div class="conteudo pt-12">
    <h1 class="text-4xl font-bold">Como você quer entrar?</h1>
    <p v-if="erro" role="alert" class="mt-4 max-w-md text-error">{{ erro }}</p>
    <p v-else-if="rota.query.conta === 'excluida'" role="status" class="mt-4 max-w-md">A sua conta foi excluída.</p>
    <div class="mt-8 grid max-w-3xl gap-6 sm:grid-cols-2">
      <section class="cartao flex flex-col items-start p-6">
        <h2 class="text-2xl">Cliente</h2>
        <p class="mt-2 mb-6 text-base-content/70">Para ver e buscar, não precisa de conta. Se quiser criar a sua, é na próxima tela.</p>
        <a :href="enderecoLogin('cliente')" class="btn btn-primary mt-auto">Entrar como cliente</a>
      </section>
      <section class="cartao flex flex-col items-start p-6">
        <h2 class="text-2xl">Lojista</h2>
        <p class="mt-2 mb-6 text-base-content/70">Para cuidar da sua loja. Use o e-mail do convite. O cadastro de lojas é feito pela nossa equipe.</p>
        <a :href="enderecoLogin('lojista')" class="btn btn-primary mt-auto">Entrar como lojista</a>
      </section>
    </div>
    <p class="mt-6 max-w-3xl text-sm text-base-content/70">Veja os <NuxtLink to="/termos" class="link link-primary">termos de uso</NuxtLink> e a <NuxtLink to="/privacidade" class="link link-primary">política de privacidade</NuxtLink>.</p>
  </div>
</template>
