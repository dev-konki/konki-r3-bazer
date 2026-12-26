<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Configurações' })
const { dados } = useDados()
const { registrar } = useAcoes()
const { avisar } = useAviso()
const form = reactive({ ...dados.value.configuracoes })
type Chave = { [K in keyof Configuracoes]-?: Configuracoes[K] extends boolean ? K : never }[keyof Configuracoes]
const regras: [Chave, string][] = [['aprovarProdutos', 'Analisar cada produto antes de publicar'], ['avaliacoes', 'Avaliações de lojas'], ['contaCliente', 'Conta do cliente']]
const avisos: [Chave, string][] = [['avisoVencimento', 'Licença perto do vencimento'], ['avisoLimite', 'Limites perto do fim'], ['avisoReprovacao', 'Produto reprovado'], ['avisoPlano', 'Mudança de plano']]
function salvar() {
  const antes = dados.value.configuracoes
  for (const k of Object.keys(form) as (keyof Configuracoes)[])
    if (antes[k] !== form[k]) registrar('Mudou a configuração', k, { de: String(antes[k] ?? 'vazio').slice(0, 80), para: String(form[k] ?? 'vazio').slice(0, 80) })
  dados.value.configuracoes = { ...form }
  avisar('Configurações salvas')
}

const api = useApi()
const { data: prazo, error: semPrazo, refresh } = await useFetch<{ diasPublicacao: number }>('/api/admin/configuracoes')
const ocupado = ref(false)
async function salvarPrazo() {
  ocupado.value = true
  if (await api('/admin/configuracoes', { method: 'PUT', body: prazo.value! }) !== undefined) avisar('Prazo salvo')
  await refresh()
  ocupado.value = false
}
const endereco = (a: File) => URL.createObjectURL(a)
</script>

<template>
  <div>
    <h1 class="text-3xl">Configurações</h1>
    <form class="cartao mt-6 p-5" @submit.prevent="salvarPrazo">
      <h2 class="text-xl">Prazo na vitrine</h2>
      <p class="text-sm text-nevoa">No fim do prazo, o produto sai da vitrine, e a loja pode renovar. Uma mudança vale para as próximas publicações e renovações.</p>
      <p v-if="semPrazo" role="alert" class="mt-3">Não deu para carregar. <button type="button" class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
      <div v-else-if="prazo" class="mt-4 flex items-end gap-3">
        <label class="font-medium">Dias <input v-model.number="prazo.diasPublicacao" type="number" min="15" max="365" required class="campo mt-1 w-28!"></label>
        <button class="botao" :disabled="ocupado">Salvar prazo</button>
      </div>
    </form>
    <form @submit.prevent="salvar">
      <p class="mt-8 text-nevoa"><strong>Protótipo:</strong> as configurações abaixo ainda não são gravadas.</p>
      <section class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-[1fr_10rem]">
        <h2 class="text-xl sm:col-span-2">Identidade</h2>
        <label class="font-medium">Nome da plataforma <input v-model="form.nome" required class="campo mt-1"></label>
        <label class="font-medium">Cor principal <input v-model="form.corPrincipal" type="color" class="campo mt-1 h-11 p-1"></label>
        <div class="flex flex-wrap items-start gap-4 sm:col-span-2">
          <img v-if="form.logo" :src="form.logo" alt="Logotipo atual" class="h-11">
          <CampoImagem rotulo="Trocar logotipo" @escolhidas="form.logo = endereco($event[0]!)" />
          <button v-if="form.logo" type="button" class="botao-leve" @click="form.logo = undefined">Tirar logotipo</button>
        </div>
      </section>
      <section class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-2">
        <h2 class="text-xl sm:col-span-2">Regras gerais</h2>
        <label class="font-medium">Tolerância das novas licenças, em dias <input v-model.number="form.diasTolerancia" type="number" min="0" required class="campo mt-1"></label>
        <label class="font-medium">Dias em que um produto é novidade <input v-model.number="form.diasNovidade" type="number" min="1" required class="campo mt-1"></label>
        <div v-for="[k, nome] in regras" :key="k" class="flex min-h-11 items-center justify-between gap-4 sm:col-span-2">{{ nome }}<Interruptor v-model="form[k]" :rotulo="nome" /></div>
      </section>
      <section class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-2">
        <h2 class="text-xl sm:col-span-2">E-mails e avisos</h2>
        <label class="font-medium">Remetente <input v-model="form.emailRemetente" type="email" required class="campo mt-1"></label>
        <label class="font-medium">Suporte <input v-model="form.emailSuporte" type="email" required class="campo mt-1"></label>
        <div v-for="[k, nome] in avisos" :key="k" class="flex min-h-11 items-center justify-between gap-4 sm:col-span-2">{{ nome }}<Interruptor v-model="form[k]" :rotulo="`Avisar: ${nome}`" /></div>
      </section>
      <section class="cartao mt-6 space-y-4 p-5">
        <h2 class="text-xl">Textos legais</h2>
        <label class="block font-medium">Termos de uso <textarea v-model="form.termos" rows="5" class="campo mt-1" /></label>
        <label class="block font-medium">Política de privacidade <textarea v-model="form.privacidade" rows="5" class="campo mt-1" /></label>
      </section>
      <button class="botao mt-6">Salvar</button>
    </form>
  </div>
</template>
