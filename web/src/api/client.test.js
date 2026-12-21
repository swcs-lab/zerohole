import { afterEach, expect, it, vi } from 'vitest'
import { api } from './client'

afterEach(() => vi.unstubAllGlobals())

it('prefixes requests with /api', async () => {
  const fetchMock = vi.fn().mockResolvedValue(new Response('{"status":"ok"}'))
  vi.stubGlobal('fetch', fetchMock)

  const body = await api.get('health').json()

  expect(body).toEqual({ status: 'ok' })
  const req = fetchMock.mock.calls[0][0]
  expect(req.url).toMatch(/\/api\/health$/)
})
