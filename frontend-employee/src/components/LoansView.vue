<template>
  <div>
    <h2>貸出履歴</h2>

    <div v-if="error" style="color:red; margin-bottom:8px;">{{ error }}</div>

    <p v-if="loading">読み込み中...</p>
    <table v-else border="1" cellpadding="4" cellspacing="0">
      <thead>
        <tr>
          <th>ID</th><th>書籍ID</th><th>返却期限</th><th>返却日時</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="loan in loans" :key="loan.id">
          <td>{{ loan.id }}</td>
          <td>{{ loan.bookId }}</td>
          <td>{{ loan.dueDate }}</td>
          <td>{{ loan.returnedAt ?? '未返却' }}</td>
        </tr>
        <tr v-if="loans.length === 0">
          <td colspan="4">貸出履歴がありません</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { listLoans } from '../api.js'

const loans = ref([])
const loading = ref(false)
const error = ref('')

async function fetchLoans() {
  loading.value = true
  error.value = ''
  try {
    loans.value = await listLoans()
  } catch (e) {
    if (e.message.startsWith('401')) {
      error.value = 'トークンが必要です（401 Unauthorized）'
    } else {
      error.value = e.message
    }
  } finally {
    loading.value = false
  }
}

onMounted(fetchLoans)
</script>
