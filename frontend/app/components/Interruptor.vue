<script setup lang="ts">
const ligado = defineModel<boolean>({ required: true })
defineProps<{ rotulo: string, disabled?: boolean }>()
</script>

<template>
  <button
    type="button" role="switch" :disabled="disabled" :aria-checked="ligado" :aria-label="rotulo"
    class="toggle toggle-primary toggle-lg shrink-0 after:absolute after:-inset-2" @click="ligado = !ligado"
  />
</template>
