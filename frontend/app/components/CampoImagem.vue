<script setup lang="ts">
const emit = defineEmits<{ escolhidas: [arquivos: File[]] }>()
defineProps<{ rotulo: string, varias?: boolean, disabled?: boolean }>()
const erros = ref<string[]>([])
function escolher(e: Event) {
  const campo = e.target as HTMLInputElement
  const arquivos = [...(campo.files ?? [])]
  erros.value = arquivos.map(recusarImagem).filter(Boolean)
  const boas = arquivos.filter(a => !recusarImagem(a))
  if (boas.length) emit('escolhidas', boas)
  campo.value = ''
}
</script>

<template>
  <div>
    <label class="btn has-disabled:cursor-not-allowed has-disabled:opacity-50 focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-primary">
      {{ rotulo }}
      <input type="file" :accept="formatosImagem" :multiple="varias" :disabled="disabled" class="sr-only" @change="escolher">
    </label>
    <p class="mt-2 text-sm text-base-content/70">JPG, PNG ou WebP, até {{ tamanhoMaximoMb }} MB.</p>
    <p v-for="e in erros" :key="e" role="alert" class="mt-1 text-sm text-error">{{ e }}</p>
  </div>
</template>
