import { defineStore, acceptHMRUpdate } from 'pinia'
import { ref } from 'vue';

export const usePlanStore = defineStore('plan', () => {
  const data = ref<PlanDto[]>([]);
  const currentPage = ref<number>(0)
  const limit = ref<number>(50)
  const total = ref<number>()
  const totalPages = ref<number>()
  const error = ref();
  const state = ref<"ready" | "loading">("ready");

  const fetchPlans = async (planId: string) => {
    state.value = 'loading'
    try {
      const response = await fetch(`/api/plan/${planId}?page=${currentPage.value}&limit=${limit.value}`, {
        method: "GET"
      }).then(async (res) => await res.json())

      data.value = response.data
      total.value = response.total
      totalPages.value = response.totalPages
    } catch (error) {
      error.value = error
    } finally {
      state.value = "ready"
    }
  }

  const handleSearch = async (planId: string, billingCode: string) => {
    try {
      state.value = "loading"
      const response = await fetch(`/api/plan/${planId}/search`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ billingCode }),
      }).then(async (res) => await res.json())

      data.value = response.data
      total.value = response.total
      totalPages.value = response.totalPages
    } catch (error) {
      error.value = error
    } finally {
      state.value = "ready"
    }
  }

  return {
    currentPage,
    data,
    error,
    fetchPlans,
    handleSearch,
    limit,
    state,
    total,
    totalPages,
  }
});

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(usePlanStore, import.meta.hot));
}
