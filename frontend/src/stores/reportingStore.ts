import { defineStore, acceptHMRUpdate } from 'pinia'
import { ref } from 'vue';

export const useReportingStore = defineStore('reporting', () => {
  const data = ref<ReporingDTO['data']>()
  const error = ref<unknown>()
  const fetchReporters = async () => {
    try {
      const response = await fetch('/api/', {
        method: "GET"
      }).then(async (res) => await res.json())

      data.value = response.data
    } catch (error) {
      error.value = error
    }
  }

  return {
    data,
    error,
    fetchReporters
  }
});

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useReportingStore, import.meta.hot));
}
