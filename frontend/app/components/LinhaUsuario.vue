<script setup lang="ts">
/** Sem "bloqueado", a pessoa não pode ser bloqueada por aqui. */
withDefaults(defineProps<{ nome: string, detalhe: string, bloqueado?: boolean, editavel?: boolean }>(), { bloqueado: undefined })
defineEmits<{ editar: [], bloquear: [], redefinir: [] }>()
</script>

<template>
  <li class="flex flex-wrap items-center justify-between gap-x-6 px-5 py-3">
    <div><p class="font-medium">{{ nome }} <span v-if="bloqueado" class="text-error">bloqueado</span></p><p class="text-sm text-base-content/70">{{ detalhe }}</p></div>
    <div class="flex gap-4 text-sm text-primary *:min-h-11 *:underline *:underline-offset-4">
      <button v-if="editavel" :aria-label="`Editar ${nome}`" @click="$emit('editar')">Editar</button>
      <button :aria-label="`Redefinir o acesso de ${nome}`" @click="$emit('redefinir')">Redefinir acesso</button>
      <button v-if="bloqueado !== undefined" class="text-error" :aria-label="`${bloqueado ? 'Desbloquear' : 'Bloquear'} ${nome}`" @click="$emit('bloquear')">{{ bloqueado ? 'Desbloquear' : 'Bloquear' }}</button>
    </div>
  </li>
</template>
