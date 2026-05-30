<script setup lang="ts">
import { ref, watch } from 'vue'
import { CheckCircle } from 'lucide-vue-next'

const visible = ref(false)
const message = ref('')

function show(msg: string) {
  message.value = msg
  visible.value = true
  setTimeout(() => {
    visible.value = false
  }, 3000)
}

defineExpose({ show })
</script>

<template>
  <Transition name="fade">
    <div
      v-if="visible"
      class="fixed top-4 left-1/2 -translate-x-1/2 z-[100] bg-white rounded-full px-4 py-2 shadow-lg flex items-center gap-2"
    >
      <CheckCircle :size="18" class="text-green-500" />
      <span class="text-dark text-sm">{{ message }}</span>
    </div>
  </Transition>
</template>
