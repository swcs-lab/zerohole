<script setup>
import gsap from 'gsap'
import { onMounted, ref } from 'vue'
import { useHealth } from './composables/useHealth'

const root = ref()
const { data: health, error, isLoading } = useHealth()

onMounted(() => gsap.from(root.value, { opacity: 0, y: 12, duration: 0.4 }))
</script>

<template>
  <main ref="root" class="grid min-h-screen place-items-center bg-slate-950 text-slate-100">
    <div class="w-full max-w-md rounded-xl border border-slate-800 p-8 text-center">
      <h1 class="text-2xl font-semibold">zerohole</h1>
      <p v-if="isLoading" data-testid="loading" class="mt-2 text-sm text-slate-400">loading…</p>
      <p v-else-if="error" data-testid="error" class="mt-2 text-sm text-red-400">
        API unreachable: {{ error.message }}
      </p>
      <p v-else data-testid="ok" class="mt-2 text-sm text-emerald-400">API {{ health.status }}</p>
    </div>
  </main>
</template>
