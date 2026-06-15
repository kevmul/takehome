<script setup lang="ts">
import PVButton from 'primevue/button';
import PVDataTable from 'primevue/datatable';
import PVColumn from 'primevue/column';
import { useReportingStore } from '@/stores/reportingStore';
import { computed, onMounted } from 'vue';

const reportingStore = useReportingStore()

const reportingPlans = computed(() => {
  return reportingStore.data?.reporting_structure
    .flatMap(struct => struct.reporting_plans)
})

onMounted(() => reportingStore.fetchReporters())

</script>

<template>
  <div class="border border-slate-400 rounded-xl overflow-hidden">
    <PVDataTable :value="reportingPlans" tableStyle="min-width: 50rem">
      <template #header>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h1 class="text-xl font-bold">{{ reportingStore.data?.reporting_entity_name }}</h1>
          </div>
          <p>{{ reportingStore.data?.reporting_entity_type }} v{{ reportingStore.data?.version }}</p>
          <p>Last updated: {{ reportingStore.data?.last_updated_on }}</p>
        </div>
      </template>
      <PVColumn field="issuer_name" header="Name">
        <template #body="slotProps">
          <div class="p-flex p-col">
            <p class="text-xl"> {{ slotProps.data.issuer_name }}</p>
            <span class="text-sm text-gray-500">{{ slotProps.data.plan_id }} ({{ slotProps.data.plan_id_type }})</span>
          </div>
        </template>
      </PVColumn>
      <PVColumn header="Plan">
        <template #body="slotProps">
          <p> {{ slotProps.data.plan_name }}</p>
          <span class="text-sm text-gray-500">{{ slotProps.data.plan_market_type }}</span>
        </template>
      </PVColumn>
      <PVColumn header="Action">
        <template #body="slotProps">
          <router-link :to="{ name: 'Plan', params: { planId: slotProps.data.plan_id } }">
            <PVButton>View Plan</PVButton>
          </router-link>
        </template>
      </PVColumn>
    </PVDataTable>
  </div>
</template>
