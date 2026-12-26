<script setup lang="ts">
useHead({ title: 'Recuperar senha' })
const email = ref('')
const enviado = ref(false)
</script>

<template>
  <div class="conteudo pt-12">
    <div class="cartao mx-auto max-w-md p-6">
      <h1 class="text-3xl">Recuperar senha</h1>
      <p v-if="enviado" role="status" class="mt-4">Se {{ email }} tiver uma conta, enviaremos um link para criar outra senha. No protótipo nada é enviado.</p>
      <form v-else class="mt-4 space-y-4" @submit.prevent="enviado = true">
        <label class="block font-medium">E-mail da conta <input v-model="email" type="email" required autocomplete="email" class="campo mt-1"></label>
        <button class="botao w-full">Enviar link</button>
      </form>
    </div>
  </div>
</template>
