<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Funcionalidades' })
const { dados, temRecurso } = useDados()
const { avisar } = useAviso()
const estados: Record<Recurso['estado'], string> = { ativo: 'Ativa', experimental: 'Experimental', desligado: 'Desligada', descontinuado: 'Descontinuada' }
const ajuda: Record<Recurso['estado'], string> = {
  ativo: 'Segue os planos marcados abaixo.', experimental: 'Só abre para as lojas liberadas uma a uma.',
  desligado: 'Fechada para todas as lojas, até religar.', descontinuado: 'Fechada para todas as lojas, sem volta prevista.',
}
const comAcesso = (id: string) => dados.value.lojas.filter(l => temRecurso(l, id))
function mudarEstado(r: Recurso, e: Event) {
  const novo = (e.target as HTMLSelectElement).value as Recurso['estado']
  r.estado = novo
}
function mudarPlano(p: Plano, r: Recurso, e: Event) {
  const liga = (e.target as HTMLInputElement).checked
  p.recursos = liga ? [...p.recursos, r.id] : p.recursos.filter(x => x !== r.id)
}
const form = reactive({ nome: '', descricao: '' })
function criar() {
  dados.value.recursos.push({ id: novoId('rec'), ...form, estado: 'experimental' })
  Object.assign(form, { nome: '', descricao: '' })
  avisar('Funcionalidade experimental criada')
}
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Funcionalidades</h1>
    <p class="mt-1 text-base-content/70">Para liberar ou bloquear em uma loja só, abra a loja e use as exceções.</p>
    <ul class="mt-6 space-y-4">
      <li v-for="r in dados.recursos" :key="r.id" class="cartao p-4 sm:p-5">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="min-w-52 flex-1"><h2 class="text-lg">{{ r.nome }}</h2><p class="text-sm text-base-content/70">{{ r.descricao }}</p></div>
          <select class="select w-full w-44!" :value="r.estado" :aria-label="`Situação de ${r.nome}`" @change="mudarEstado(r, $event)"><option v-for="(n, e) in estados" :key="e" :value="e">{{ n }}</option></select>
        </div>
        <p class="mt-3 text-sm">{{ ajuda[r.estado] }}</p>
        <div v-if="r.estado === 'ativo'" class="flex flex-wrap gap-x-6">
          <label v-for="p in dados.planos" :key="p.id" class="flex min-h-11 items-center gap-3"><input type="checkbox" class="checkbox checkbox-primary checkbox-sm" :checked="p.recursos.includes(r.id)" @change="mudarPlano(p, r, $event)"> {{ p.nome }}</label>
        </div>
        <p class="mt-1 text-sm text-base-content/70">Lojas com acesso: {{ comAcesso(r.id).map(l => l.nome).join(', ') || 'nenhuma' }}</p>
      </li>
    </ul>
    <form class="cartao mt-6 space-y-4 p-4 sm:p-5" @submit.prevent="criar">
      <h2 class="text-xl">Nova funcionalidade experimental</h2>
      <label class="block font-medium">Nome <input v-model="form.nome" required class="input w-full mt-1"></label>
      <label class="block font-medium">Descrição <input v-model="form.descricao" required class="input w-full mt-1"></label>
      <button class="btn btn-primary">Criar</button>
    </form>
  </div>
</template>
