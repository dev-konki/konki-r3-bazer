<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Suporte' })
const { dados, loja } = useDados()
const { notificar } = useAcoes()
const { avisar } = useAviso()
const mostrar = ref<'aberto' | 'resolvido'>('aberto')
const chamados = computed(() => dados.value.chamados.filter(c => c.situacao === mostrar.value))
function respondido(c: Chamado) {
  notificar(c.lojaId, 'Resposta do suporte', c.assunto)
  avisar('Resposta enviada')
}
const form = reactive({ titulo: '', texto: '' })
function comunicar() {
  dados.value.comunicados.unshift({ id: novoId('com'), ...form, quando: 'agora' })
  for (const l of dados.value.lojas) notificar(l.id, form.titulo, form.texto)
  Object.assign(form, { titulo: '', texto: '' })
  avisar('Comunicado enviado a todas as lojas')
}
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Suporte</h1>
    <div class="mt-6 flex items-center justify-between gap-4">
      <h2 class="text-xl">Atendimentos</h2>
      <select v-model="mostrar" class="select w-full w-36!" aria-label="Mostrar atendimentos"><option value="aberto">Abertos</option><option value="resolvido">Resolvidos</option></select>
    </div>
    <div class="mt-3 space-y-4">
      <ConversaChamado v-for="c in chamados" :key="c.id" :chamado="c" :autor="dados.administradores[0]!.nome" @respondido="respondido(c)">
        <template #origem>{{ loja(c.lojaId)?.nome }} · </template>
      </ConversaChamado>
    </div>
    <p v-if="!chamados.length" class="cartao p-6 text-base-content/70">Nenhum atendimento aqui.</p>
    <form class="cartao mt-10 space-y-4 p-4 sm:p-5" @submit.prevent="comunicar">
      <h2 class="text-xl">Comunicado para todas as lojas</h2>
      <label class="block font-medium">Título <input v-model="form.titulo" required class="input w-full mt-1"></label>
      <label class="block font-medium">Mensagem <textarea v-model="form.texto" required rows="3" class="textarea w-full mt-1" /></label>
      <button class="btn btn-primary">Enviar comunicado</button>
    </form>
    <ul class="mt-4 divide-y divide-base-300"><li v-for="c in dados.comunicados" :key="c.id" class="py-3"><p class="font-medium">{{ c.titulo }}</p><p>{{ c.texto }}</p><p class="text-sm text-base-content/70">Enviado {{ c.quando }}</p></li></ul>
  </div>
</template>
