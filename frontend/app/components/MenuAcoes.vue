<script setup lang="ts">
/** As ações menos usadas de um item. Cada filho é um li com um botão ou link. */
defineProps<{ rotulo: string }>()
const menu = useTemplateRef('menu')
/** Perto do pé da tela, abre para cima: a barra de atalhos cobriria as ações. */
const acima = ref(false)
function posicionar() { acima.value = !!menu.value && innerHeight - menu.value.getBoundingClientRect().bottom < 260 }
const fechar = () => { if (menu.value) menu.value.open = false }
function fora(e: Event) { if (!menu.value?.contains(e.target as Node)) fechar() }
function esc(e: KeyboardEvent) {
  if (e.key !== 'Escape' || !menu.value?.open) return
  fechar()
  menu.value.querySelector('summary')?.focus()
}
onMounted(() => document.addEventListener('click', fora))
onBeforeUnmount(() => document.removeEventListener('click', fora))
</script>

<template>
  <details ref="menu" class="dropdown dropdown-end shrink-0" :class="acima && 'dropdown-top'" @keydown="esc">
    <summary class="btn btn-ghost btn-circle" :aria-label="rotulo" @click="posicionar"><Icone nome="pontos" class="size-6 stroke-3" /></summary>
    <ul class="dropdown-content menu z-10 w-56 rounded-box border border-base-300 bg-base-100 text-base shadow-lg *:*:min-h-11 *:*:content-center" @click="fechar"><slot /></ul>
  </details>
</template>
