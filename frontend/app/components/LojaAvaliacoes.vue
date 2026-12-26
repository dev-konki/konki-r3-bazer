<script setup lang="ts">
const props = defineProps<{ loja: Loja }>()
const { dados, avaliacoesDe, nota } = useDados()
const { eu } = useCliente()
const { avisar } = useAviso()
const lista = computed(() => avaliacoesDe(props.loja.id))
const form = reactive({ nota: 0, texto: '' })
function enviar() {
  dados.value.avaliacoes.unshift({ id: novoId('a'), lojaId: props.loja.id, autor: eu.value.conta!.nome.split(' ')[0]!, ...form, quando: 'agora', visivel: true })
  Object.assign(form, { nota: 0, texto: '' })
  avisar('Avaliação publicada')
}
</script>

<template>
  <section>
    <h2 class="text-2xl">Avaliações</h2>
    <p class="mt-1 text-nevoa">{{ lista.length ? `Nota ${nota(loja.id)!.toFixed(1).replace('.', ',')} em ${contar(lista.length, 'avaliação', 'avaliações')}` : 'Ninguém avaliou esta loja ainda.' }}</p>
    <div class="mt-4 grid gap-6 md:grid-cols-2">
      <ul class="space-y-4">
        <li v-for="a in lista" :key="a.id" class="border-t border-linha pt-4">
          <p class="font-medium">{{ a.autor }}, nota {{ a.nota }} <span class="font-normal text-nevoa">{{ a.quando }}</span></p>
          <p class="mt-1">{{ a.texto }}</p>
        </li>
      </ul>
      <form v-if="eu.conta" class="cartao space-y-4 self-start p-5" @submit.prevent="enviar">
        <fieldset>
          <legend class="font-medium">Sua nota</legend>
          <div class="mt-1 flex gap-2">
            <label v-for="n in 5" :key="n" class="grid size-11 place-items-center rounded-md border border-linha has-checked:border-tinta has-checked:bg-etiqueta has-focus-visible:outline-2 has-focus-visible:outline-anil">
              <input v-model="form.nota" type="radio" name="nota" :value="n" required class="sr-only">{{ n }}
            </label>
          </div>
        </fieldset>
        <label class="block font-medium">Comentário <textarea v-model="form.texto" required rows="3" class="campo mt-1" /></label>
        <button class="botao">Publicar avaliação</button>
      </form>
      <p v-else-if="dados.configuracoes.contaCliente" class="self-start"><a :href="enderecoLogin('cliente', $route.fullPath)" class="text-anil underline underline-offset-4">Entre na sua conta</a> para avaliar.</p>
    </div>
  </section>
</template>
