<script setup lang="ts">
const aberta = defineModel<boolean>({ required: true })
defineProps<{ titulo: string }>()
const janela = useTemplateRef('janela')
const mostrar = () => aberta.value ? janela.value?.showModal() : janela.value?.close()
watch(aberta, mostrar)
/** Pode já nascer aberta. */
onMounted(() => { if (aberta.value) mostrar() })
</script>

<template>
  <dialog
    ref="janela" :aria-label="titulo" class="m-auto w-[min(32rem,calc(100%-2rem))] rounded-lg bg-white p-6 text-tinta backdrop:bg-tinta/50"
    @close="aberta = false" @click.self="aberta = false"
  >
    <div class="flex items-start justify-between gap-4">
      <h2 class="text-xl">{{ titulo }}</h2>
      <button type="button" class="-mt-2 -mr-2 grid size-11 shrink-0 place-items-center text-2xl" aria-label="Fechar" @click="aberta = false">×</button>
    </div>
    <slot v-if="aberta" />
  </dialog>
</template>
