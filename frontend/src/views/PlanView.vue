<script setup lang="ts">
import PVDataTable from 'primevue/datatable';
import PVColumn from 'primevue/column';
import PVButton from 'primevue/button';
import InputText from 'primevue/inputtext';
import InputGroup from 'primevue/inputgroup';
import InputGroupAddon from 'primevue/inputgroupaddon';
import { usePlanStore } from '@/stores/planStore';
import { computed, onBeforeMount, ref } from 'vue';
import { useRoute } from 'vue-router';

const route = useRoute()

const planStore = usePlanStore()

const onPageChange = (event: { page: number, rows: number }) => {
  planStore.limit = event.rows;
  planStore.currentPage = event.page + 1; // 0 based
  planStore.fetchPlans(route.params.planId);
}

const searchTerm = ref<string>('');
const handleSearch = async () => {
  await planStore.handleSearch(route.params.planId, searchTerm.value)
}

const planData = computed(() => planStore.data.flatMap(plan => plan))

onBeforeMount(() => planStore.fetchPlans(route.params.planId))
</script>

<template>
  <div class="border border-slate-400 rounded-xl overflow-hidden">
    <PVDataTable :value="planData" paginator :rows="planStore.limit" :rows-per-page-options="[10, 30, 50, 100]"
      :loading="planStore.state === 'loading'" tableStyle="min-width: 50rem" lazy :total-records="planStore.total"
      @page="onPageChange">
      <template #header>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <InputGroup>
            <InputText placeholder="Keyword" v-model="searchTerm" />
            <InputGroupAddon>
              <PVButton icon="pi pi-search" severity="secondary" variant="text" @click="handleSearch" />
            </InputGroupAddon>
          </InputGroup>
        </div>
      </template>
      <PVColumn field="billing_code" header="Billing Code"></PVColumn>
      <PVColumn header="Name">
        <template #body="slotProps">
          <div class="p-flex p-col">
            <p class="text-xl"> {{ slotProps.data.name }}</p>
            <span class="text-sm text-gray-500">{{ slotProps.data.description }}</span>
          </div>
        </template>
      </PVColumn>
      <PVColumn header="Code">
        <template #body="slotProps">
          {{ slotProps.data.billing_code_type }}:{{ slotProps.data.billing_code_type_version }}
        </template>
      </PVColumn>

    </PVDataTable>
  </div>
</template>
