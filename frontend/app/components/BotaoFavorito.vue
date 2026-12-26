<script setup lang="ts">
const props = defineProps<{ tipo: TipoFavorito, chave: string, nome: string }>()
const { tem, alternar } = useFavoritos()
const salvo = computed(() => tem(props.tipo, props.chave))
const ocupado = ref(false)
async function tocar() {
  if (ocupado.value) return
  ocupado.value = true
  await alternar(props.tipo, props.chave)
  ocupado.value = false
}
</script>

<template>
  <button
    type="button" :aria-pressed="salvo" :aria-label="`Salvar ${nome} nos favoritos`"
    class="grid size-11 shrink-0 place-items-center rounded-full border border-linha bg-white hover:border-tinta"
    @click="tocar"
  >
    <svg viewBox="0 0 24 24" class="size-5" :class="salvo ? 'fill-alerta stroke-alerta' : 'fill-none stroke-tinta'" stroke-width="2" stroke-linejoin="round" aria-hidden="true">
      <path d="M12 20S4 15 4 9a4.2 4.2 0 0 1 8-1.8A4.2 4.2 0 0 1 20 9c0 6-8 11-8 11z" />
    </svg>
  </button>
</template>
