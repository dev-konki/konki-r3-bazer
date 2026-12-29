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
  <!-- No celular ela sobe da borda de baixo, perto do dedo. -->
  <dialog ref="janela" :aria-label="titulo" class="modal modal-bottom sm:modal-middle" @close="aberta = false" @click.self="aberta = false">
    <div class="modal-box">
      <div class="flex items-start justify-between gap-4">
        <h2 class="min-w-0 text-xl break-words">{{ titulo }}</h2>
        <button type="button" class="btn btn-ghost btn-circle -mt-2 -mr-2" aria-label="Fechar" @click="aberta = false"><Icone nome="fechar" /></button>
      </div>
      <slot v-if="aberta" />
    </div>
  </dialog>
</template>
