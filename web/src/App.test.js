import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, expect, it, vi } from 'vitest'
import { ref } from 'vue'

const useHealth = vi.fn()
vi.mock('./composables/useHealth', () => ({ useHealth: () => useHealth() }))
vi.mock('gsap', () => ({ default: { from: vi.fn() } }))

import App from './App.vue'

beforeEach(() => useHealth.mockReset())

it('shows loading then the API status', async () => {
  const health = ref()
  const error = ref(null)
  const isLoading = ref(true)
  useHealth.mockReturnValue({ data: health, error, isLoading })
  const wrapper = mount(App)
  expect(wrapper.find('[data-testid="loading"]').exists()).toBe(true)

  isLoading.value = false
  health.value = { status: 'ok' }
  await flushPromises()
  expect(wrapper.find('[data-testid="ok"]').text()).toContain('ok')
})

it('shows the error message when the API is unreachable', async () => {
  useHealth.mockReturnValue({
    data: ref(),
    error: ref(new Error('offline')),
    isLoading: ref(false),
  })
  const wrapper = mount(App)
  await flushPromises()
  expect(wrapper.find('[data-testid="error"]').text()).toContain('offline')
})
