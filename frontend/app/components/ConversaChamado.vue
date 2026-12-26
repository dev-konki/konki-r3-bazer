<script setup lang="ts">
const props = defineProps<{ chamado: Chamado, autor: string }>()
const emit = defineEmits<{ respondido: [] }>()
const texto = ref('')
function responder() {
  props.chamado.mensagens.push({ de: props.autor, texto: texto.value, quando: 'agora' })
  props.chamado.situacao = 'aberto'
  texto.value = ''
  emit('respondido')
}
</script>

<template>
  <details class="cartao p-5">
    <summary class="flex min-h-11 flex-wrap items-center justify-between gap-x-4">
      <span class="font-titulo text-lg font-semibold">{{ chamado.assunto }}</span>
      <span class="text-sm text-nevoa"><slot name="origem" />{{ chamado.tipo }} · {{ chamado.situacao === 'aberto' ? 'Aberto' : 'Resolvido' }}</span>
    </summary>
    <ol class="mt-3 space-y-3">
      <li v-for="(m, i) in chamado.mensagens" :key="i" class="border-l-2 border-linha pl-4"><p class="text-sm text-nevoa">{{ m.de }}, {{ m.quando }}</p><p>{{ m.texto }}</p></li>
    </ol>
    <form class="mt-4 space-y-3" @submit.prevent="responder">
      <label class="block font-medium">Responder <textarea v-model="texto" required rows="2" class="campo mt-1" /></label>
      <div class="flex flex-wrap gap-3">
        <button class="botao">Enviar</button>
        <button v-if="chamado.situacao === 'aberto'" type="button" class="botao-leve" @click="chamado.situacao = 'resolvido'">Marcar como resolvido</button>
      </div>
    </form>
  </details>
</template>
