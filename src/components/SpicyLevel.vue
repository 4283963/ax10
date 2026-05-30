<script setup lang="ts">
import { Flame } from 'lucide-vue-next'

defineProps<{
  level: number
}>()
</script>

<template>
  <div class="flex items-center gap-0.5">
    <Flame
      v-for="i in 3"
      :key="i"
      :size="12"
      :class="i <= level ? 'text-primary' : 'text-dark/15'"
    />
  </div>
</template>
