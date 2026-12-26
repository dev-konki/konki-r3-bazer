<script setup lang="ts">
const ligado = defineModel<boolean>({ required: true })
defineProps<{ rotulo: string, disabled?: boolean }>()
</script>

<template>
  <button
    type="button" role="switch" :disabled="disabled" :aria-checked="ligado" :aria-label="rotulo"
    class="relative inline-flex h-7 w-12 shrink-0 items-center rounded-full transition-colors disabled:cursor-not-allowed disabled:opacity-50 after:absolute after:-inset-2"
    :class="ligado ? 'bg-anil' : 'bg-nevoa'"
    @click="ligado = !ligado"
  >
    <span class="size-5 rounded-full bg-white transition-transform" :class="ligado ? 'translate-x-6' : 'translate-x-1'" />
  </button>
</template>
