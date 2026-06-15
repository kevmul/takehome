<script setup lang="ts">
import { onMounted } from 'vue';
import { useReportingStore } from './stores/reportingStore';

const store = useReportingStore()

onMounted(() => store.fetchReporters())
</script>

<template>
<main>
  <RouterView></RouterView>
</main>

</template>
