<script setup lang="ts">
const lojas = [
  { x: 24, y: 72, parede: '#e9c3bb', toldo: '#1a1a1a', roupa: '#5f8fc6' },
  { x: 146, y: 48, parede: '#f0cf7a', toldo: '#c4161c', roupa: '#1a1a1a' },
  { x: 268, y: 72, parede: '#b9cde2', toldo: '#1a1a1a', roupa: '#d98a9c' },
]
</script>

<!-- Uma rua de lojas. Só enfeite: o texto ao lado já diz tudo. -->
<template>
  <svg viewBox="0 0 400 200" preserveAspectRatio="xMidYMax slice" fill="none" aria-hidden="true">
    <path fill="#e4ecf4" d="M0 0h400v200H0z" />
    <path fill="#d3deea" d="M0 92h34V64h44v-24h52v36h40V30h58v40h48V44h50v34h38v14h36v108H0z" />
    <g v-for="l in lojas" :key="l.x" :transform="`translate(${l.x})`">
      <path :fill="l.parede" :d="`M0 ${l.y}h108v${184 - l.y}H0z`" />
      <path fill="#1a1a1a" fill-opacity=".14" :d="`M-4 ${l.y - 6}h116v10H-4z`" />
      <rect x="30" :y="l.y + 12" width="48" height="10" rx="2" fill="#fff" />
      <!-- vitrine e porta -->
      <path fill="#fff" d="M8 118h56v52H8z" />
      <path :fill="l.roupa" d="M22 134l9-7c2 4 8 4 10 0l9 7-5 9-4-2v21H31v-21l-4 2z" />
      <path fill="#5a3a2c" d="M72 118h28v66H72z" />
      <path fill="#fff" fill-opacity=".75" d="M77 124h18v28H77z" />
      <circle cx="78" cy="160" r="2" fill="#fff" />
      <path v-for="i in 6" :key="i" :transform="`translate(${(i - 1) * 18} 100)`" :fill="i % 2 ? l.toldo : '#fff'" d="M0 0h18v14a9 7 0 0 1-18 0z" />
    </g>
    <path fill="#c9c4bd" d="M0 184h400v16H0z" />
    <path fill="#b3ada5" d="M0 184h400v3H0z" />
    <g v-for="x in [12, 139, 261, 388]" :key="x" :transform="`translate(${x} 184)`">
      <path fill="#7d9f84" d="M0-46c8 0 12 8 12 17S8-12 0-12s-12-8-12-17 4-17 12-17z" />
      <path fill="#8a5a44" d="M-2-22h4v12h-4zM-8-12H8L6 0H-6z" />
    </g>
  </svg>
</template>
