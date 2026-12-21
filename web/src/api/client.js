import ky from 'ky'

// ky v2 needs an absolute base; resolve once so it works in the browser and in tests.
const base = `${globalThis.location?.origin ?? ''}/api`

export const api = ky.create({ prefix: base })
