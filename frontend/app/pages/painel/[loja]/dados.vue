<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Dados da loja' })
const { acesso, pode } = useAcesso()
const { avisar } = useAviso()
const api = useApi()
const loja = acesso.value!
const caminho = `/lojas/${loja.id}/dados`
const { data, error, refresh } = await useFetch<RespostaDados>(`/api${caminho}`, { immediate: pode('loja.editar') })
const form = ref<DadosDaLoja>()
// Depois de salvar, volta como foi gravado: o Instagram sem @, o WhatsApp com 55.
watch(() => data.value?.dados, (d) => { form.value = d && { ...d } }, { immediate: true })

const ocupado = ref(false)
async function salvar() {
  ocupado.value = true
  if (await api(caminho, { method: 'PUT', body: form.value }) !== undefined) {
    await refresh()
    loja.nome = data.value?.dados.nome ?? loja.nome
    avisar('Dados salvos')
  }
  ocupado.value = false
}

/** O logotipo é salvo na hora. O resto do formulário não é recarregado, para não perder o que foi digitado. */
async function trocarLogo(arquivo?: File) {
  ocupado.value = true
  const r = await api<{ logo: string }>(`/lojas/${loja.id}/logo`, arquivo ? { method: 'PUT', body: arquivo } : { method: 'DELETE' })
  if (r !== undefined && data.value) {
    data.value.logo = r?.logo ?? ''
    avisar(arquivo ? 'Logotipo salvo' : 'Logotipo removido')
  }
  ocupado.value = false
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Dados da loja</h1>
    <p v-if="error" role="alert" class="cartao mt-6 p-8">Não deu para carregar os dados. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <form v-else-if="form" @submit.prevent="salvar">
      <section class="cartao mt-6 p-5">
        <h2 class="text-lg">Logotipo</h2>
        <div class="mt-3 flex flex-wrap items-start gap-5">
          <LojaMarca :loja="{ nome: form.nome, cor: form.cor, logo: data?.logo ? urlImagem(data.logo, 400) : undefined }" />
          <CampoImagem :rotulo="data?.logo ? 'Trocar logotipo' : 'Enviar logotipo'" :disabled="ocupado" @escolhidas="trocarLogo($event[0])" />
          <button v-if="data?.logo" type="button" class="botao-leve" :disabled="ocupado" @click="trocarLogo()">Remover logotipo</button>
        </div>
      </section>
      <EditorFotos v-if="data" :caminho="`/lojas/${loja.id}`" :iniciais="data.fotos" :maximo="6" primeira="capa" ajuda="Mostre a fachada e o interior. A primeira é a capa da página." deitadas class="mt-6" />
      <section class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-6">
        <h2 class="text-lg sm:col-span-6">Identificação</h2>
        <label class="font-medium sm:col-span-6">Nome da loja <input v-model="form.nome" required maxlength="100" class="campo mt-1">
          <span class="mt-1 block text-sm font-normal text-nevoa">O endereço da página continua /lojas/{{ loja.slug }}, para não quebrar links já divulgados.</span>
        </label>
        <label class="font-medium sm:col-span-3">Razão social (opcional) <input v-model="form.razaoSocial" maxlength="150" class="campo mt-1"></label>
        <label class="font-medium sm:col-span-3">CNPJ (opcional) <input v-model="form.cnpj" maxlength="20" class="campo mt-1"></label>
        <label class="font-medium sm:col-span-4">Segmento
          <select v-model="form.segmento" class="campo mt-1"><option value="">Não informar</option><option v-for="s in data?.segmentos" :key="s">{{ s }}</option></select>
        </label>
        <label class="font-medium sm:col-span-2">Cor da página <input v-model="form.cor" type="color" class="campo mt-1 h-11 p-1"></label>
        <label class="font-medium sm:col-span-6">Descrição <textarea v-model="form.descricao" rows="3" maxlength="1000" class="campo mt-1" /></label>
      </section>
      <section class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-2">
        <h2 class="text-lg sm:col-span-2">Contatos</h2>
        <label class="font-medium">WhatsApp, com DDD <input v-model="form.whatsapp" type="tel" required maxlength="25" class="campo mt-1"></label>
        <label class="font-medium">Telefone, com DDD (opcional) <input v-model="form.telefone" type="tel" maxlength="20" class="campo mt-1"></label>
        <label class="font-medium">Instagram (opcional) <input v-model="form.instagram" maxlength="100" class="campo mt-1" placeholder="nomedaloja"></label>
        <label class="font-medium">Site (opcional) <input v-model="form.site" inputmode="url" maxlength="200" class="campo mt-1" placeholder="https://"></label>
      </section>
      <section class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-6">
        <h2 class="text-lg sm:col-span-6">Localização</h2>
        <label class="font-medium sm:col-span-4">Endereço (opcional) <input v-model="form.endereco" maxlength="200" class="campo mt-1"></label>
        <label class="font-medium sm:col-span-2">Bairro (opcional) <input v-model="form.bairro" maxlength="100" class="campo mt-1"></label>
        <label class="font-medium sm:col-span-5">Cidade <input v-model="form.cidade" required maxlength="100" class="campo mt-1"></label>
        <label class="font-medium">UF <input v-model="form.uf" required maxlength="2" class="campo mt-1 uppercase"></label>
      </section>
      <button class="botao mt-6" :disabled="ocupado">Salvar</button>
    </form>
  </div>
</template>
