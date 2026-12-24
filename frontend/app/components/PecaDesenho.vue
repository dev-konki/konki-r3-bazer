<script setup lang="ts">
defineProps<{ peca: Peca, cor: string, cabide?: boolean }>()
</script>

<template>
  <svg viewBox="0 0 200 230" aria-hidden="true">
    <g v-if="cabide" fill="none" stroke="#16213a" stroke-width="3" stroke-linecap="round" stroke-linejoin="round">
      <path d="M100 0v6c10 0 12 14 0 18v8" />
      <path d="M100 32 56 62h88z" />
    </g>
    <g :fill="cor" stroke="#16213a" stroke-width="3" stroke-linejoin="round">
      <path v-if="peca === 'camiseta'" d="M72 50 40 64 18 106l28 13 10-18v103h88V101l10 18 28-13-22-42-32-14q-28 22-56 0Z" />
      <template v-else-if="peca === 'camisa'">
        <path d="M72 48 42 62 22 164l25 6 11-62v98h84v-98l11 62 25-6-20-102-30-14-28 20Z" />
        <path d="M100 68v138M72 48l14 32 14-12 14 12 14-32" fill="none" />
      </template>
      <path v-else-if="peca === 'vestido'" d="M72 46h10q18 34 36 0h10l4 54 36 112q-68 14-136 0l36-112Z" />
      <template v-else-if="peca === 'saia'">
        <path d="M64 64h72l34 136q-70 16-140 0Z" />
        <path d="M61 78h78M82 78 70 206M118 78l12 128" fill="none" />
      </template>
      <template v-else-if="peca === 'calca'">
        <path d="M62 56h76l12 162h-36l-14-112-14 112H50Z" />
        <path d="M61 70h78M100 70v36" fill="none" />
      </template>
      <template v-else-if="peca === 'short'">
        <path d="M58 64h84l14 90h-46l-10-40-10 40H44Z" />
        <path d="M56 80h88M100 80v34" fill="none" />
      </template>
      <template v-else-if="peca === 'jaqueta'">
        <path d="M70 46 38 62 16 170l28 6 10-54v86h92v-86l10 54 28-6-22-108-32-16q-30 14-60 0Z" />
        <path d="M100 54v154M70 46l10 42 20-34 20 34 10-42M66 164h20M114 164h20" fill="none" />
      </template>
      <template v-else>
        <path d="M68 104q0-54 32-54t32 54" fill="none" />
        <path d="M44 100h112l12 100H32Z" />
        <path d="M41 128h118M92 122h16v16H92z" fill="none" />
      </template>
    </g>
  </svg>
</template>
