<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Dados da loja' })
const loja = useLojaDoPainel()
const { dados } = useDados()
const { registrar, registrarMudancas } = useAcoes()
const { avisar } = useAviso()
const { nome, razaoSocial, cnpj, descricao, segmento, whatsapp, telefone, instagram, site, endereco, regiao, cidade, uf, cor, logo } = loja
const form = reactive({ nome, razaoSocial, cnpj, descricao, segmento, whatsapp, telefone, instagram, site, endereco, regiao, cidade, uf, cor, logo, fotos: [...loja.fotos] })
const url = (a: File) => URL.createObjectURL(a)
function salvar() {
  const { fotos: _f, logo: _l, ...campos } = form
  registrarMudancas(loja.nome, loja.id, { ...loja }, campos)
  Object.assign(loja, form, { instagram: form.instagram.replace(/^@/, '') })
  avisar('Dados salvos')
}
function exibir(valor: boolean) {
  loja.exibir = valor
  registrar(valor ? 'Mostrou a loja' : 'Escondeu a loja', loja.nome, { lojaId: loja.id })
  avisar(valor ? 'Loja visível para os consumidores' : 'Loja escondida. Nada foi apagado.')
}
</script>

<template>
  <form @submit.prevent="salvar">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Dados da loja</h1>
      <NuxtLink :to="`/lojas/${loja.slug}`" class="text-anil underline underline-offset-4">Ver página da loja</NuxtLink>
    </div>
    <div class="cartao mt-6 flex items-center justify-between gap-4 p-5">
      <div><h2 class="text-lg">Loja visível</h2><p class="text-sm text-nevoa">Desligada, a página e os produtos saem do ar.</p></div>
      <Interruptor :model-value="loja.exibir" rotulo="Loja visível para os consumidores" @update:model-value="exibir" />
    </div>
    <section class="cartao mt-6 p-5">
      <h2 class="text-lg">Imagens</h2>
      <div class="mt-3 flex flex-wrap items-start gap-5">
        <LojaMarca :loja="form" />
        <CampoImagem rotulo="Trocar logotipo" @escolhidas="form.logo = url($event[0]!)" />
        <button v-if="form.logo" type="button" class="botao-leve" @click="form.logo = undefined">Tirar logotipo</button>
      </div>
      <ul v-if="form.fotos.length" class="mt-5 flex flex-wrap gap-4">
        <li v-for="(f, i) in form.fotos" :key="f">
          <img :src="f" :alt="`Foto ${i + 1} da loja`" class="h-28 rounded object-cover">
          <button type="button" class="min-h-11 text-sm text-alerta underline underline-offset-4" :aria-label="`Remover foto ${i + 1}`" @click="form.fotos.splice(i, 1)">Remover</button>
        </li>
      </ul>
      <CampoImagem rotulo="Adicionar fotos da loja" varias class="mt-5" @escolhidas="form.fotos.push(...$event.map(url))" />
    </section>
    <section class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-6">
      <h2 class="text-lg sm:col-span-6">Identificação</h2>
      <label class="font-medium sm:col-span-6">Nome fantasia <input v-model="form.nome" required class="campo mt-1"></label>
      <label class="font-medium sm:col-span-3">Razão social (opcional) <input v-model="form.razaoSocial" class="campo mt-1"></label>
      <label class="font-medium sm:col-span-3">CNPJ (opcional) <input v-model="form.cnpj" pattern="[0-9A-Z./\-]{14,18}" title="14 caracteres, com ou sem pontuação" class="campo mt-1"></label>
      <label class="font-medium sm:col-span-4">Segmento
        <select v-model="form.segmento" class="campo mt-1"><option value="">Escolha</option><option v-for="s in dados.segmentos" :key="s">{{ s }}</option></select>
      </label>
      <label class="font-medium sm:col-span-2">Cor da página <input v-model="form.cor" type="color" class="campo mt-1 h-11 p-1"></label>
      <label class="font-medium sm:col-span-6">Descrição <textarea v-model="form.descricao" rows="3" class="campo mt-1" /></label>
    </section>
    <section class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-2">
      <h2 class="text-lg sm:col-span-2">Contatos</h2>
      <label class="font-medium">WhatsApp
        <input v-model="form.whatsapp" required inputmode="numeric" pattern="[0-9]{10,15}" title="Só números, com 55 e DDD" class="campo mt-1">
        <span class="mt-1 block text-sm font-normal text-nevoa">Só números, com 55 e DDD.</span>
      </label>
      <label class="font-medium">Telefone <input v-model="form.telefone" type="tel" class="campo mt-1"></label>
      <label class="font-medium">Instagram <input v-model="form.instagram" class="campo mt-1" placeholder="nomedaloja"></label>
      <label class="font-medium">Site <input v-model="form.site" type="url" pattern="https?://.*" title="Comece com https://" class="campo mt-1" placeholder="https://"></label>
    </section>
    <section class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-6">
      <h2 class="text-lg sm:col-span-6">Localização</h2>
      <label class="font-medium sm:col-span-4">Endereço <input v-model="form.endereco" class="campo mt-1"></label>
      <label class="font-medium sm:col-span-2">Bairro ou região <input v-model="form.regiao" class="campo mt-1"></label>
      <label class="font-medium sm:col-span-5">Cidade <input v-model="form.cidade" required class="campo mt-1"></label>
      <label class="font-medium">UF <input v-model="form.uf" required maxlength="2" pattern="[A-Z]{2}" title="Duas letras maiúsculas" class="campo mt-1"></label>
    </section>
    <button class="botao mt-6">Salvar</button>
  </form>
</template>
