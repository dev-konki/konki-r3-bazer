<script setup lang="ts">
import { criarSlug } from '~/mocks/dados'

definePageMeta({ layout: 'painel' })
useHead({ title: 'Cadastrar loja' })
const { dados } = useDados()
const { avisar } = useAviso()
const form = reactive({ empresaId: '', empresa: '', dono: '', email: '', nome: '', whatsapp: '', endereco: '', cidade: '', uf: '', planoId: 'arara' })
const slug = computed(() => criarSlug(form.nome))
const erro = ref('')

function salvar() {
  erro.value = !slug.value || dados.value.lojas.some(l => l.slug === slug.value) ? 'Já existe uma loja com esse nome, ou ele não tem letras.' : ''
  if (erro.value) return
  let empresaId = form.empresaId
  if (empresaId === 'nova') {
    empresaId = `e${dados.value.empresas.length + 1}`
    dados.value.empresas.push({ id: empresaId, nome: form.empresa, dono: form.dono, email: form.email })
  }
  dados.value.lojas.push({
    id: slug.value, slug: slug.value, empresaId, nome: form.nome, descricao: '', whatsapp: form.whatsapp, endereco: form.endereco,
    cidade: form.cidade, uf: form.uf, cor: '#5b7a99', equipe: [],
    licenca: { planoId: form.planoId, diasRestantes: 30, diasTolerancia: 7 },
  })
  avisar(`${form.nome} cadastrada`)
  return navigateTo('/admin')
}
</script>

<template>
  <form @submit.prevent="salvar">
    <NuxtLink to="/admin" class="text-anil underline underline-offset-4">Voltar às empresas</NuxtLink>
    <h1 class="mt-3 text-3xl">Cadastrar loja</h1>
    <section class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-2">
      <h2 class="text-lg sm:col-span-2">Empresa</h2>
      <label class="font-medium sm:col-span-2">Cliente
        <select v-model="form.empresaId" required class="campo mt-1">
          <option value="" disabled>Escolha</option>
          <option value="nova">Nova empresa</option>
          <option v-for="e in dados.empresas" :key="e.id" :value="e.id">{{ e.nome }}</option>
        </select>
      </label>
      <template v-if="form.empresaId === 'nova'">
        <label class="font-medium sm:col-span-2">Nome da empresa <input v-model="form.empresa" required class="campo mt-1"></label>
        <label class="font-medium">Nome do dono <input v-model="form.dono" required class="campo mt-1"></label>
        <label class="font-medium">E-mail do dono <input v-model="form.email" type="email" required class="campo mt-1"></label>
      </template>
    </section>
    <section class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-6">
      <h2 class="text-lg sm:col-span-6">Loja</h2>
      <label class="font-medium sm:col-span-6">Nome
        <input v-model="form.nome" required class="campo mt-1">
        <span class="mt-1 block text-sm font-normal" :class="erro ? 'text-alerta' : 'text-nevoa'">{{ erro || `Endereço da página: /lojas/${slug || 'nome-da-loja'}` }}</span>
      </label>
      <label class="font-medium sm:col-span-6">WhatsApp <input v-model="form.whatsapp" required inputmode="numeric" pattern="[0-9]{10,15}" title="Só números, com 55 e DDD" placeholder="55 + DDD + número" class="campo mt-1"></label>
      <label class="font-medium sm:col-span-6">Endereço <input v-model="form.endereco" class="campo mt-1"></label>
      <label class="font-medium sm:col-span-5">Cidade <input v-model="form.cidade" required class="campo mt-1"></label>
      <label class="font-medium">UF <input v-model="form.uf" required maxlength="2" pattern="[A-Z]{2}" title="Duas letras maiúsculas" class="campo mt-1"></label>
    </section>
    <fieldset class="cartao mt-6 p-5">
      <legend class="float-left font-titulo text-lg font-semibold">Licença</legend>
      <div class="clear-both grid gap-3 pt-3 sm:grid-cols-3">
        <label v-for="p in dados.planos" :key="p.id" class="flex gap-3 rounded-md border border-linha p-4 has-checked:border-anil has-checked:bg-parede">
          <input v-model="form.planoId" type="radio" name="plano" :value="p.id" class="mt-1 size-4 accent-anil">
          <span><span class="block font-medium">{{ p.nome }}</span>
            <span class="text-sm text-nevoa">{{ p.limiteProdutos }} produtos, {{ p.limiteUsuarios }} usuários</span></span>
        </label>
      </div>
    </fieldset>
    <button class="botao mt-6">Cadastrar loja</button>
  </form>
</template>
