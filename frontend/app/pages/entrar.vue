<script setup lang="ts">
useHead({ title: 'Entrar' })
const rota = useRoute()
/** A conta de cliente ainda não serve para nada fora do protótipo. */
const comCliente = __PROTOTIPO__
</script>

<template>
  <div class="conteudo pt-12">
    <h1 class="text-4xl font-bold">{{ comCliente ? 'Como você quer entrar?' : 'Entrar' }}</h1>
    <p v-if="rota.query.erro" role="alert" class="mt-4 max-w-md text-alerta">O login não foi concluído ou demorou demais. Tente de novo.</p>
    <div class="mt-8 grid max-w-3xl gap-6 sm:grid-cols-2">
      <section v-if="comCliente" class="cartao flex flex-col items-start p-6">
        <h2 class="text-2xl">Cliente</h2>
        <p class="mt-2 mb-6 text-nevoa">Para avaliar lojas e guardar suas buscas. Se ainda não tem conta, crie na próxima tela.</p>
        <a :href="enderecoLogin('cliente')" class="botao mt-auto">Entrar como cliente</a>
      </section>
      <section class="cartao flex flex-col items-start p-6">
        <h2 class="text-2xl">Lojista</h2>
        <p class="mt-2 mb-6 text-nevoa">Para cuidar da sua loja. Use o e-mail do convite. O cadastro de lojas é feito pela nossa equipe.</p>
        <a :href="enderecoLogin('lojista')" class="botao mt-auto">Entrar como lojista</a>
      </section>
    </div>
  </div>
</template>
