<script setup lang="ts">
const props = defineProps<{ tipo: 'produto' | 'loja', alvoId: string }>()
const { dados } = useDados()
const { notificar } = useAcoes()
const { avisar } = useAviso()
const motivos = ['Preço diferente na loja', 'Endereço ou contato errado', 'Produto que não existe mais', 'Conteúdo impróprio', 'Outro']
const aberta = ref(false)
const form = reactive({ motivo: motivos[0]!, texto: '' })
function enviar() {
  dados.value.denuncias.unshift({ id: novoId('d'), tipo: props.tipo, alvoId: props.alvoId, ...form, quando: 'agora', situacao: 'aberta' })
  notificar('admin', 'Nova denúncia', form.motivo)
  aberta.value = false
  form.texto = ''
  avisar('Recebido. Nossa equipe vai conferir.')
}
</script>

<template>
  <div>
    <button type="button" class="min-h-11 text-sm text-nevoa underline underline-offset-4" @click="aberta = true">Informar um erro</button>
    <Janela v-model="aberta" titulo="Informar um erro">
      <form class="mt-4 space-y-4" @submit.prevent="enviar">
        <label class="block font-medium">O que está errado?
          <select v-model="form.motivo" class="campo mt-1"><option v-for="m in motivos" :key="m">{{ m }}</option></select>
        </label>
        <label class="block font-medium">Detalhes <textarea v-model="form.texto" rows="3" class="campo mt-1" /></label>
        <button class="botao">Enviar</button>
      </form>
    </Janela>
  </div>
</template>
