<template>
  <div>
    <h2>予約承認</h2>

    <div v-if="error" style="color:red; margin-bottom:8px;">{{ error }}</div>

    <p v-if="loading">読み込み中...</p>
    <table v-else border="1" cellpadding="4" cellspacing="0">
      <thead>
        <tr>
          <th>予約ID</th><th>Book ID</th><th>ステータス</th><th>作成日時</th><th>操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="r in reservations" :key="r.id">
          <td>{{ r.id }}</td>
          <td>{{ r.bookId }}</td>
          <td>{{ r.status }}</td>
          <td>{{ r.createdAt }}</td>
          <td>
            <template v-if="r.status === 'pending'">
              <button @click="handleApprove(r.id)" :disabled="processingId === r.id">
                {{ processingId === r.id ? '処理中...' : '承認' }}
              </button>
              <button @click="handleReject(r.id)" :disabled="processingId === r.id">
                {{ processingId === r.id ? '処理中...' : '却下' }}
              </button>
            </template>
            <span v-else>—</span>
          </td>
        </tr>
        <tr v-if="reservations.length === 0">
          <td colspan="5">予約なし</td>
        </tr>
      </tbody>
    </table>

    <button @click="fetchReservations" :disabled="loading" style="margin-top:8px;">
      再読み込み
    </button>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { listReservations, approveReservation, rejectReservation } from '../api.js'

const reservations = ref([])
const loading = ref(false)
const error = ref('')
const processingId = ref(null)

async function fetchReservations() {
  loading.value = true
  error.value = ''
  try {
    reservations.value = await listReservations('pending')
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

async function handleApprove(id) {
  processingId.value = id
  error.value = ''
  try {
    await approveReservation(id)
    await fetchReservations()
  } catch (e) {
    error.value = e.message
  } finally {
    processingId.value = null
  }
}

async function handleReject(id) {
  processingId.value = id
  error.value = ''
  try {
    await rejectReservation(id)
    await fetchReservations()
  } catch (e) {
    error.value = e.message
  } finally {
    processingId.value = null
  }
}

onMounted(fetchReservations)
</script>
