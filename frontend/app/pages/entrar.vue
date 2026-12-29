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
  <div class="conteudo max-w-4xl py-8 sm:py-14">
    <h1 class="text-2xl sm:text-center sm:text-4xl">Como você quer entrar?</h1>
    <Alerta v-if="erro" tipo="erro" role="alert" class="mt-4">{{ erro }}</Alerta>
    <p v-else-if="rota.query.conta === 'excluida'" role="status" class="mt-4 sm:text-center">A sua conta foi excluída.</p>
    <div class="mt-6 grid gap-4 sm:mt-10 sm:grid-cols-2 sm:gap-6">
      <!-- O card inteiro é o link. No celular, a imagem fica ao lado, para os dois caberem na tela. -->
      <a :href="enderecoLogin('cliente')" class="cartao flex overflow-hidden hover:border-base-content sm:flex-col">
        <IlustracaoCliente class="w-2/5 shrink-0 sm:aspect-5/4 sm:w-full" />
        <div class="flex flex-1 flex-col items-start p-4 sm:p-6">
          <h2 class="text-xl sm:text-2xl">Sou cliente</h2>
          <p class="mt-1 mb-4 text-sm text-base-content/70 sm:mb-6 sm:text-base">Salve favoritos e volte a eles quando quiser. Não tem conta? Crie na próxima tela.</p>
          <span class="btn btn-primary mt-auto w-full"><span>Entrar<span class="max-sm:sr-only"> como cliente</span></span></span>
        </div>
      </a>
      <a :href="enderecoLogin('lojista')" class="cartao flex overflow-hidden hover:border-base-content sm:flex-col">
        <IlustracaoLojista class="w-2/5 shrink-0 sm:aspect-5/4 sm:w-full" />
        <div class="flex flex-1 flex-col items-start p-4 sm:p-6">
          <h2 class="text-xl sm:text-2xl">Sou lojista</h2>
          <p class="mt-1 mb-4 text-sm text-base-content/70 sm:mb-6 sm:text-base">Cuide dos produtos e da página da sua loja. Use o e-mail do convite.</p>
          <span class="btn btn-primary mt-auto w-full"><span>Entrar<span class="max-sm:sr-only"> como lojista</span></span></span>
        </div>
      </a>
    </div>
    <p class="mt-6 text-sm text-base-content/70 sm:text-center">Para ver produtos e falar com as lojas, não precisa de conta. O cadastro de lojas é feito pela nossa equipe.</p>
    <p class="mt-2 text-sm text-base-content/70 sm:text-center">Veja os <NuxtLink to="/termos" class="link">termos de uso</NuxtLink> e a <NuxtLink to="/privacidade" class="link">política de privacidade</NuxtLink>.</p>
  </div>
</template>
