<script setup lang="ts">
const { query } = useRoute()
const texto = (v: unknown) => typeof v === 'string' ? v : ''
const loja = texto(query.loja)
const slug = texto(query.produto)
const pagina = `/api/vitrine/lojas/${encodeURIComponent(loja)}`
const { data, error } = slug
  ? await useFetch<PaginaDoProduto>(`${pagina}/produtos/${encodeURIComponent(slug)}`)
  : await useFetch<PaginaDaLoja>(pagina)
if (!data.value || slug && !('produto' in data.value && data.value.produto)) {
  const caiu = error.value && error.value.statusCode !== 404
  throw createError({ statusCode: caiu ? 502 : 404, message: caiu ? 'Não deu para carregar a página' : 'Esta página já saiu da vitrine', fatal: true })
}
const produto = 'produto' in data.value ? data.value.produto : null
const nome = produto ? `${produto.nome}, da ${data.value.loja.nome}` : data.value.loja.nome
const volta = `/lojas/${encodeURIComponent(loja)}${slug ? `/${encodeURIComponent(slug)}` : ''}`
useHead({ title: 'Denunciar', meta: [{ name: 'robots', content: 'noindex' }] })

const api = useApi('cliente')
const form = reactive({ motivo: '', texto: '', email: '' })
const ocupado = ref(false)
const enviada = ref(false)
async function enviar() {
  ocupado.value = true
  enviada.value = await api('/vitrine/denuncias', { method: 'POST', body: { loja, produto: slug, ...form } }) !== undefined
  ocupado.value = false
}
</script>

<template>
  <div class="conteudo max-w-2xl! pt-8">
    <template v-if="enviada">
      <h1 class="text-3xl">Denúncia recebida</h1>
      <p class="mt-3 text-lg">Obrigado por avisar. A nossa equipe vai analisar em até 5 dias úteis.<template v-if="form.email"> O resultado vai para {{ form.email }}.</template></p>
      <NuxtLink :to="volta" class="btn mt-6">Voltar à página</NuxtLink>
    </template>
    <form v-else @submit.prevent="enviar">
      <h1 class="text-3xl">Denunciar</h1>
      <p class="mt-2 break-words">Sobre <strong>{{ nome }}</strong>.</p>
      <p class="mt-1 text-base-content/70">Quem analisa é a nossa equipe. A loja não fica sabendo quem denunciou.</p>
      <fieldset class="cartao mt-6 p-5">
        <legend class="sr-only">Motivo</legend>
        <p class="font-medium" aria-hidden="true">Qual é o problema?</p>
        <label v-for="(rotulo, m) in motivosModeracao" :key="m" class="mt-1 flex min-h-11 items-center gap-3">
          <input v-model="form.motivo" type="radio" name="motivo" :value="m" required class="radio radio-primary radio-sm"> {{ rotulo }}
        </label>
      </fieldset>
      <label class="mt-5 block font-medium">Conte o que você viu {{ form.motivo === 'outro' ? '' : '(opcional)' }}
        <textarea v-model="form.texto" maxlength="1000" rows="4" :required="form.motivo === 'outro'" class="textarea w-full mt-1" />
      </label>
      <label class="mt-5 block font-medium">Seu e-mail (opcional)
        <input v-model="form.email" type="email" maxlength="200" autocomplete="email" class="input w-full mt-1" aria-describedby="uso-do-email">
      </label>
      <p id="uso-do-email" class="mt-1 text-sm text-base-content/70">Só para contar o resultado. Ele é apagado depois da resposta, e nem quem analisa o vê.</p>
      <div class="mt-6 flex flex-wrap gap-3">
        <button class="btn btn-primary" :disabled="ocupado">Enviar denúncia</button>
        <NuxtLink :to="volta" class="btn">Cancelar</NuxtLink>
      </div>
    </form>
  </div>
</template>
