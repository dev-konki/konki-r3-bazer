<script setup lang="ts">
const props = defineProps<{ lojaId: string, banner?: BannerGerido }>()
const emit = defineEmits<{ salvo: [] }>()
const api = useApi()
const b = props.banner
const caminho = `/lojas/${props.lojaId}/banners`
const form = reactive<CamposBanner>({ titulo: b?.titulo ?? '', texto: b?.texto ?? '' })
const ocupado = ref(false)
async function salvar() {
  ocupado.value = true
  const certo = await api(b ? `${caminho}/${b.id}` : caminho, { method: b ? 'PUT' : 'POST', body: form }) !== undefined
  ocupado.value = false
  if (certo) emit('salvo')
}
</script>

<template>
  <form class="mt-4 grid gap-4" @submit.prevent="salvar">
    <label class="font-medium">Título <input v-model="form.titulo" required maxlength="60" class="input w-full mt-1" placeholder="Chegou a jaqueta corta-vento"></label>
    <label class="font-medium">Texto (opcional) <input v-model="form.texto" maxlength="120" class="input w-full mt-1"></label>
    <p v-if="!b" class="text-sm text-base-content/70">O banner aparece na loja assim que for salvo. Depois, dá para pôr uma imagem nele.</p>
    <button class="btn btn-primary justify-self-start" :disabled="ocupado">Salvar</button>
  </form>
</template>
