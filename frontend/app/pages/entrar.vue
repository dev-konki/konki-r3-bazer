<script setup lang="ts">
useHead({ title: 'Entrar' })
</script>

<template>
  <div class="conteudo grid items-center gap-10 pt-12 md:grid-cols-2">
    <div>
      <h1 class="text-4xl font-bold">Entre para cuidar da sua loja</h1>
      <p class="mt-3 max-w-md text-lg text-nevoa">Ainda não tem uma loja na Konki? O cadastro é feito pela nossa equipe.</p>
    </div>
    <form class="cartao space-y-4 p-6" @submit.prevent="navigateTo('/painel')">
      <label class="block font-medium">E-mail
        <input type="email" autocomplete="username" class="campo mt-1">
      </label>
      <label class="block font-medium">Senha
        <input type="password" autocomplete="current-password" class="campo mt-1">
      </label>
      <button class="botao w-full">Entrar</button>
      <NuxtLink to="/recuperar-senha" class="flex min-h-11 items-center text-anil underline underline-offset-4">Esqueci a senha</NuxtLink>
      <p class="text-sm text-nevoa">No protótipo, qualquer valor abre o painel. Não use uma senha real.</p>
    </form>
  </div>
</template>
