<!-- Um lojista atrás do balcão, com a arara e o toldo da loja. Só enfeite: o texto ao lado já diz tudo. -->
<template>
  <svg viewBox="0 0 400 320" preserveAspectRatio="xMidYMid slice" fill="none" aria-hidden="true">
    <path fill="#d5e2ef" d="M0 0h400v320H0z" />
    <!-- arara -->
    <path stroke="#1a1a1a" stroke-width="5" stroke-linecap="round" d="M14 122h114M24 122v160M272 122h114M376 122v160" />
    <path stroke="#1a1a1a" stroke-width="3" stroke-linecap="round" d="M56 122v10M98 122v10M306 122v10M346 122v10" />
    <path fill="#d98a9c" d="M36 142l20-12 20 12v88H36z" />
    <path fill="#7d9f84" d="M80 142l18-12 18 12-4 24 10 78H74l10-78z" />
    <path fill="#e0a526" d="M286 142l20-12 20 12v74h-40z" />
    <path fill="#8a5a44" d="M328 142l18-12 18 12v96h-36z" />
    <!-- pescoço e rosto -->
    <path fill="#74482f" d="M184 132h32v36c0 10-32 10-32 0z" />
    <path fill="#8d5a3c" d="M168 106c0-24 12-36 32-36s32 12 32 36c0 27-15 44-32 44s-32-17-32-44z" />
    <path fill="#8d5a3c" d="M170 102a8 9 0 1 0 0 18zM230 102a8 9 0 1 1 0 18z" />
    <!-- barba e cabelo -->
    <path fill="#241a17" d="M167 108c4 8 8 12 14 13 8-4 30-4 38 0 6-1 10-5 14-13 1 28-14 45-33 45s-34-17-33-45z" />
    <path fill="#241a17" d="M166 106c-8-28 6-48 34-48s42 20 34 48c-3-6-5-12-6-20-14 4-42 4-56 0-1 8-3 14-6 20z" />
    <path stroke="#241a17" stroke-width="3" stroke-linecap="round" d="M182 106c3-3 7-3 10 0M208 106c3-3 7-3 10 0" />
    <path stroke="#fff" stroke-width="3" stroke-linecap="round" d="M192 130c5 5 11 5 16 0" />
    <!-- camisa e braços apoiados no balcão -->
    <path fill="#fff" d="M182 160c-30 5-50 14-56 38l-8 82h164l-8-82c-6-24-26-33-56-38-4 12-32 12-36 0z" />
    <path stroke="#fff" stroke-width="32" stroke-linecap="round" stroke-linejoin="round" d="M136 202l-14 50 28 16M264 202l14 50-28 16" />
    <path stroke="#c9d3dd" stroke-width="3" stroke-linecap="round" d="M150 212l-8 34M250 212l8 34" />
    <!-- avental -->
    <path stroke="#1a1a1a" stroke-width="7" d="M174 164l-2 46M226 164l2 46" />
    <path fill="#1a1a1a" d="M166 200h68v24l12 60h-92l12-60z" />
    <path fill="#fff" d="M188 226l8-6c2 5 6 5 8 0l8 6-4 9-4-2v16h-8v-16l-4 2z" />
    <!-- balcão, com roupas dobradas -->
    <path stroke="#8d5a3c" stroke-width="18" stroke-linecap="round" d="M152 270l16 3M248 270l-16 3" />
    <path fill="#8a5a44" d="M0 280h400v40H0z" />
    <path fill="#a87058" d="M0 276h400v10H0z" />
    <rect x="292" y="262" width="70" height="14" rx="4" fill="#5f8fc6" />
    <rect x="296" y="248" width="62" height="14" rx="4" fill="#fff" />
    <rect x="292" y="234" width="70" height="14" rx="4" fill="#d98a9c" />
    <!-- toldo -->
    <path fill="#fff" d="M0 0h400v34H0z" />
    <path v-for="i in 8" :key="i" :transform="`translate(${(i - 1) * 50})`" :fill="i % 2 ? '#1a1a1a' : '#fff'" d="M0 0h50v34a25 18 0 0 1-50 0z" />
  </svg>
</template>
