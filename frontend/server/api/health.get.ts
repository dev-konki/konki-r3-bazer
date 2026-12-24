export default defineEventHandler((event) => {
  const { apiBase } = useRuntimeConfig(event)
  return $fetch<{ status: string, database: string }>('/health', { baseURL: apiBase })
})
