<template>
  <div>
    <h2>書籍一覧</h2>

    <div v-if="error" style="color:red; margin-bottom:8px;">{{ error }}</div>
    <div v-if="message" style="color:green; margin-bottom:8px;">{{ message }}</div>

    <div style="margin-bottom:8px;">
      <input v-model="searchText" placeholder="タイトル / 著者で検索" style="width:240px;" />
    </div>

    <p v-if="loading">読み込み中...</p>
    <table v-else border="1" cellpadding="4" cellspacing="0">
      <thead>
        <tr>
          <th>ID</th><th>タイトル</th><th>著者</th><th>在庫</th><th>操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="book in filteredBooks" :key="book.id">
          <td>{{ book.id }}</td>
          <td>{{ book.title }}</td>
          <td>{{ book.author }}</td>
          <td>{{ book.stock }}</td>
          <td>
            <button
              @click="handleReserve(book.id)"
              :disabled="reservingId === book.id"
            >
              {{ reservingId === book.id ? '予約中...' : '予約' }}
            </button>
          </td>
        </tr>
        <tr v-if="filteredBooks.length === 0">
          <td colspan="5">該当する書籍がありません</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { listBooks, createReservation } from '../api.js'

const books = ref([])
const loading = ref(false)
const error = ref('')
const message = ref('')
const reservingId = ref(null)
const searchText = ref('')

const filteredBooks = computed(() => {
  const q = searchText.value.trim().toLowerCase()
  if (!q) return books.value
  return books.value.filter(
    (b) =>
      b.title.toLowerCase().includes(q) ||
      b.author.toLowerCase().includes(q)
  )
})

async function fetchBooks() {
  loading.value = true
  error.value = ''
  try {
    books.value = await listBooks()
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

async function handleReserve(bookId) {
  reservingId.value = bookId
  error.value = ''
  message.value = ''
  try {
    await createReservation(bookId)
    message.value = `書籍ID ${bookId} の予約を受け付けました`
  } catch (e) {
    if (e.message.startsWith('401')) {
      error.value = 'トークンが必要です（401 Unauthorized）'
    } else {
      error.value = e.message
    }
  } finally {
    reservingId.value = null
  }
}

onMounted(fetchBooks)
</script>
