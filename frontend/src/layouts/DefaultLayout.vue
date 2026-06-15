<script setup lang="ts">
import SerifHealthLogo from '@/assets/serif_health_logo.svg'
</script>

<template>
  <div class="main-content w-full max-w-7xl m-auto px-4">
    <div class="py-2">
      <img class="h-6" :src="SerifHealthLogo" alt="Serif Health Logo" />
    </div>
    <main class="content-wrapper">
      <RouterView />
    </main>
  </div>
</template>
