<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Avisos' })
const { acesso } = useAcesso()
const loja = acesso.value!
const { data: avisos, error, refresh } = await useAvisosDaLoja()
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Avisos</h1>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar os avisos. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <ListaAvisos v-else-if="avisos.length" :avisos="avisos" :loja="loja.slug" class="mt-6" />
    <p v-else class="cartao mt-6 p-5 sm:p-8 text-base-content/70">Nada pede a sua atenção agora.</p>
    <p class="mt-6 text-sm text-base-content/70">Um aviso sai daqui quando é resolvido. Os de prazo, de cupons, de campanhas e da moderação também vão por e-mail, no máximo um por dia.</p>
  </div>
</template>
