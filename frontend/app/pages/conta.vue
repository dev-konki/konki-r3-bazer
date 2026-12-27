<script setup lang="ts">
useHead({ title: 'Minha conta' })
const conta = useConta()
if (!conta.value) await navigateTo(enderecoLogin('cliente', '/conta'), { external: true })
const { data, error, refresh } = await useFetch<ContaDeCliente>('/api/cliente', { immediate: !!conta.value })
// Bloqueada ou excluída: a API diz qual.
const recusa = computed(() => error.value?.statusCode === 403 ? (error.value.data as { erro?: string })?.erro ?? 'Esta conta não tem acesso.' : '')

const { avisar } = useAviso()
const excluindo = ref(false)
const ocupado = ref(false)
async function excluir() {
  ocupado.value = true
  try {
    await $fetch('/auth/excluir', { method: 'POST' })
    return navigateTo('/entrar?conta=excluida', { external: true })
  }
  catch {
    avisar('Não deu para excluir a conta agora. Tente de novo em instantes.')
  }
  ocupado.value = false
  excluindo.value = false
}
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl">Minha conta</h1>
    <p v-if="recusa" role="alert" class="cartao mt-6 p-8">{{ recusa }}</p>
    <p v-else-if="error" role="alert" class="cartao mt-6 p-8">Não deu para carregar a sua conta. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <template v-else-if="data">
      <section class="cartao mt-6 max-w-2xl p-5">
        <h2 class="text-xl">Seus dados</h2>
        <dl class="mt-3 space-y-3">
          <div><dt class="text-sm text-nevoa">Nome</dt><dd class="break-words">{{ data.nome }}</dd></div>
          <div><dt class="text-sm text-nevoa">E-mail</dt><dd class="break-words">{{ data.email }}</dd></div>
        </dl>
        <p class="mt-4 text-sm text-nevoa">As lojas não veem estes dados nem os seus favoritos. Para trocar a senha, saia e use "Esqueci a senha" ao entrar.</p>
      </section>
      <section class="cartao mt-6 max-w-2xl p-5">
        <h2 class="text-xl">Excluir a conta</h2>
        <p class="mt-1 text-nevoa">Apaga os seus dados e favoritos de vez. Você pode criar outra conta quando quiser.</p>
        <button class="mt-2 min-h-11 text-alerta underline underline-offset-4" @click="excluindo = true">Excluir minha conta</button>
      </section>
    </template>
    <form method="post" action="/auth/sair" class="mt-6"><button class="botao-leve">Sair</button></form>
    <Janela v-model="excluindo" titulo="Excluir a sua conta?">
      <p class="mt-3">A sua conta e os seus favoritos são apagados agora, e não dá para desfazer. O que restar no histórico do login é apagado em até um dia.</p>
      <div class="mt-5 flex gap-3">
        <button class="botao bg-alerta hover:bg-alerta" :disabled="ocupado" @click="excluir">Excluir a conta</button>
        <button class="botao-leve" @click="excluindo = false">Cancelar</button>
      </div>
    </Janela>
  </div>
</template>
