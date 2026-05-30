import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useUserStore = defineStore('user', () => {
  const userId = ref(localStorage.getItem('userId') || '')
  const userName = ref(localStorage.getItem('userName') || '')
  const tableId = ref(localStorage.getItem('tableId') || '')

  function setUserId(id: string) {
    userId.value = id
    localStorage.setItem('userId', id)
  }

  function setUserName(name: string) {
    userName.value = name
    localStorage.setItem('userName', name)
  }

  function setTableId(id: string) {
    tableId.value = id
    localStorage.setItem('tableId', id)
  }

  function clearUser() {
    userId.value = ''
    userName.value = ''
    tableId.value = ''
    localStorage.removeItem('userId')
    localStorage.removeItem('userName')
    localStorage.removeItem('tableId')
  }

  return {
    userId,
    userName,
    tableId,
    setUserId,
    setUserName,
    setTableId,
    clearUser,
  }
})
