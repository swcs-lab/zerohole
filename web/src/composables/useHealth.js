import { useQuery } from '@pinia/colada'
import { api } from '../api/client'

export function useHealth() {
  return useQuery({
    key: ['health'],
    query: () => api.get('health').json(),
  })
}
