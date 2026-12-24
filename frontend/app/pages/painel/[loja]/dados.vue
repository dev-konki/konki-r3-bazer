<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Dados da loja' })
const loja = useLojaDoPainel()
const { avisar } = useAviso()
const { nome, descricao, whatsapp, endereco, cidade, uf } = loja
const form = reactive({ nome, descricao, whatsapp, endereco, cidade, uf })
function salvar() {
  Object.assign(loja, form)
  avisar('Dados salvos')
}
</script>

<template>
  <form @submit.prevent="salvar">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Dados da loja</h1>
      <NuxtLink :to="`/lojas/${loja.slug}`" class="text-anil underline underline-offset-4">Ver página da loja</NuxtLink>
    </div>
    <div class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-6">
      <label class="font-medium sm:col-span-6">Nome <input v-model="form.nome" required class="campo mt-1"></label>
      <label class="font-medium sm:col-span-6">Descrição <textarea v-model="form.descricao" rows="3" class="campo mt-1" /></label>
      <label class="font-medium sm:col-span-6">WhatsApp
        <input v-model="form.whatsapp" required inputmode="numeric" pattern="[0-9]{10,15}" title="Só números, com 55 e DDD" class="campo mt-1">
        <span class="mt-1 block text-sm font-normal text-nevoa">Só números, com 55 e DDD. É para cá que vão as mensagens dos clientes.</span>
      </label>
      <label class="font-medium sm:col-span-6">Endereço <input v-model="form.endereco" class="campo mt-1"></label>
      <label class="font-medium sm:col-span-5">Cidade <input v-model="form.cidade" required class="campo mt-1"></label>
      <label class="font-medium">UF <input v-model="form.uf" required maxlength="2" pattern="[A-Z]{2}" title="Duas letras maiúsculas" class="campo mt-1"></label>
    </div>
    <button class="botao mt-6">Salvar</button>
  </form>
</template>
