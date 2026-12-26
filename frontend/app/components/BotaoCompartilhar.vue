<script setup lang="ts">
const props = defineProps<{ titulo: string, caminho: string, metricas?: Metricas, rotulo?: string }>()
const { avisar } = useAviso()
async function compartilhar() {
  const url = new URL(props.caminho, location.origin).href
  try {
    if (navigator.share) await navigator.share({ title: props.titulo, url })
    else {
      await navigator.clipboard.writeText(url)
      avisar('Link copiado')
    }
    if (props.metricas) props.metricas.compartilhamentos++
  }
  catch (e) {
    // Fechar o menu de compartilhar do aparelho também cai aqui.
    if ((e as Error).name !== 'AbortError') avisar(`Copie o link: ${url}`)
  }
}
</script>

<template>
  <button type="button" class="botao-leve" @click="compartilhar">{{ rotulo ?? 'Compartilhar' }}</button>
</template>
