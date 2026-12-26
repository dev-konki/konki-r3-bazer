<script setup lang="ts">
useHead({ title: 'Entrar' })
const rota = useRoute()
</script>

<template>
  <div class="conteudo pt-12">
    <h1 class="max-w-xl text-4xl font-bold">Entre para cuidar da sua loja</h1>
    <p v-if="rota.query.erro" role="alert" class="mt-4 max-w-md text-alerta">O login não foi concluído ou demorou demais. Tente de novo.</p>
    <p class="mt-3 max-w-md text-lg text-nevoa">Use o e-mail do convite que você recebeu. Se esqueceu a senha, a próxima tela envia um link para criar outra.</p>
    <a href="/auth/entrar" class="botao mt-6">Entrar</a>
    <p class="mt-8 max-w-md text-nevoa">Ainda não tem uma loja na Konki? O cadastro é feito pela nossa equipe.</p>
  </div>
</template>
