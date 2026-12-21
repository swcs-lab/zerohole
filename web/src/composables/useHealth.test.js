import { PiniaColada } from '@pinia/colada'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, expect, it, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { useHealth } from './useHealth'

afterEach(() => vi.unstubAllGlobals())

function mountHealth() {
  const Comp = defineComponent({
    setup() {
      const { data, error } = useHealth()
      return () => h('pre', error.value?.message ?? data.value?.status ?? 'pending')
    },
  })
  const pinia = createPinia()
  setActivePinia(pinia)
  return mount(Comp, { global: { plugins: [pinia, PiniaColada] } })
}

it('queries /api/health and exposes the payload', async () => {
  const fetchMock = vi.fn().mockResolvedValue(new Response('{"status":"ok"}'))
  vi.stubGlobal('fetch', fetchMock)
  const wrapper = mountHealth()
  await flushPromises()

  expect(String(fetchMock.mock.calls[0][0].url)).toContain('/api/health')
  await vi.waitFor(() => expect(wrapper.text()).toBe('ok'))
})

it('surfaces errors from the API', async () => {
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('offline')))
  const wrapper = mountHealth()
  await flushPromises()

  await vi.waitFor(() => expect(wrapper.find('pre').text()).toContain('offline'))
})
