<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Suporte' })
const { dados, loja } = useDados()
const { notificar, registrar } = useAcoes()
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
  registrar('Enviou o comunicado', form.titulo)
  Object.assign(form, { titulo: '', texto: '' })
  avisar('Comunicado enviado a todas as lojas')
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Suporte</h1>
    <div class="mt-6 flex items-center justify-between gap-4">
      <h2 class="text-xl">Atendimentos</h2>
      <select v-model="mostrar" class="campo w-36!" aria-label="Mostrar atendimentos"><option value="aberto">Abertos</option><option value="resolvido">Resolvidos</option></select>
    </div>
    <div class="mt-3 space-y-4">
      <ConversaChamado v-for="c in chamados" :key="c.id" :chamado="c" :autor="dados.administradores[0]!.nome" @respondido="respondido(c)">
        <template #origem>{{ loja(c.lojaId)?.nome }} · </template>
      </ConversaChamado>
    </div>
    <p v-if="!chamados.length" class="cartao p-6 text-nevoa">Nenhum atendimento aqui.</p>
    <form class="cartao mt-10 space-y-4 p-5" @submit.prevent="comunicar">
      <h2 class="text-xl">Comunicado para todas as lojas</h2>
      <label class="block font-medium">Título <input v-model="form.titulo" required class="campo mt-1"></label>
      <label class="block font-medium">Mensagem <textarea v-model="form.texto" required rows="3" class="campo mt-1" /></label>
      <button class="botao">Enviar comunicado</button>
    </form>
    <ul class="mt-4 divide-y divide-linha"><li v-for="c in dados.comunicados" :key="c.id" class="py-3"><p class="font-medium">{{ c.titulo }}</p><p>{{ c.texto }}</p><p class="text-sm text-nevoa">Enviado {{ c.quando }}</p></li></ul>
  </div>
</template>
