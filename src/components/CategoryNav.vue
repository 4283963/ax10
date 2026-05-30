<script setup lang="ts">
import type { Category } from '@/types'

defineProps<{
  categories: Category[]
  activeId: number
}>()

const emit = defineEmits<{
  select: [id: number]
}>()
</script>

<template>
  <div class="flex overflow-x-auto gap-2 px-4 py-3 scrollbar-hide">
    <button
      v-for="cat in categories"
      :key="cat.id"
      class="flex-shrink-0 px-4 py-2 rounded-full text-sm font-medium transition-all min-h-[44px]"
      :class="
        activeId === cat.id
          ? 'bg-primary text-white shadow-md'
          : 'bg-white text-dark/70 hover:bg-white/80'
      "
      @click="emit('select', cat.id)"
    >
      {{ cat.name }}
    </button>
  </div>
</template>

<style scoped>
.scrollbar-hide::-webkit-scrollbar {
  display: none;
}
.scrollbar-hide {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
</style>
