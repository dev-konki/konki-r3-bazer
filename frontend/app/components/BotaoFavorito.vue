<script setup lang="ts">
const props = defineProps<{ tipo: 'produtos' | 'lojas', id: string, nome: string }>()
const { eu, favoritar } = useConsumidor()
const salvo = computed(() => eu.value[props.tipo].includes(props.id))
</script>

<template>
  <button
    type="button" :aria-pressed="salvo" :aria-label="`Salvar ${nome} nos favoritos`"
    class="grid size-11 shrink-0 place-items-center rounded-full border border-linha bg-white hover:border-tinta"
    @click="favoritar(tipo, id)"
  >
    <svg viewBox="0 0 24 24" class="size-5" :class="salvo ? 'fill-alerta stroke-alerta' : 'fill-none stroke-tinta'" stroke-width="2" stroke-linejoin="round" aria-hidden="true">
      <path d="M12 20S4 15 4 9a4.2 4.2 0 0 1 8-1.8A4.2 4.2 0 0 1 20 9c0 6-8 11-8 11z" />
    </svg>
  </button>
</template>
