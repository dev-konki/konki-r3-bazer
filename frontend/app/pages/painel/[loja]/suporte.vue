<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Suporte' })
const loja = useLojaDoPainel()
const { dados } = useDados()
const pessoa = useEu()
const { notificar } = useAcoes()
const { avisar } = useAviso()
const eu = computed(() => pessoa.value?.nome ?? loja.nome)
const chamados = computed(() => dados.value.chamados.filter(c => c.lojaId === loja.id))
const form = reactive({ tipo: 'Dúvida' as Chamado['tipo'], assunto: '', texto: '' })
function abrir() {
  dados.value.chamados.unshift({ id: novoId('c'), lojaId: loja.id, tipo: form.tipo, assunto: form.assunto, situacao: 'aberto', mensagens: [{ de: eu.value, texto: form.texto, quando: 'agora' }] })
  notificar('admin', 'Novo pedido de suporte', `${loja.nome}: ${form.assunto}`)
  Object.assign(form, { assunto: '', texto: '' })
  avisar('Pedido enviado')
}
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Suporte</h1>
    <form class="cartao mt-6 grid gap-4 p-4 sm:p-5 sm:grid-cols-[12rem_1fr]" @submit.prevent="abrir">
      <label class="font-medium">Tipo <select v-model="form.tipo" class="select w-full mt-1"><option>Dúvida</option><option>Problema técnico</option></select></label>
      <label class="font-medium">Assunto <input v-model="form.assunto" required class="input w-full mt-1"></label>
      <label class="font-medium sm:col-span-2">O que aconteceu? <textarea v-model="form.texto" required rows="3" class="textarea w-full mt-1" /></label>
      <button class="btn btn-primary justify-self-start">Enviar pedido</button>
    </form>
    <h2 class="mt-8 text-xl">Atendimentos</h2>
    <div class="mt-3 space-y-4"><ConversaChamado v-for="c in chamados" :key="c.id" :chamado="c" :autor="eu" @respondido="avisar('Resposta enviada')" /></div>
    <p v-if="!chamados.length" class="mt-3 text-base-content/70">Nenhum pedido ainda.</p>
  </div>
</template>
