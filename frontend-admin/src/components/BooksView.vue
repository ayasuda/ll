<template>
  <div>
    <h2>Books 管理</h2>

    <div v-if="error" style="color:red; margin-bottom:8px;">{{ error }}</div>

    <h3>新規作成</h3>
    <form @submit.prevent="handleCreate">
      <input v-model="form.title" placeholder="タイトル" required />
      <input v-model="form.author" placeholder="著者" required />
      <input v-model.number="form.stock" type="number" min="0" placeholder="在庫数" required />
      <button type="submit" :disabled="creating">{{ creating ? '作成中...' : '作成' }}</button>
    </form>

    <h3>一覧</h3>
    <p v-if="loading">読み込み中...</p>
    <table v-else border="1" cellpadding="4" cellspacing="0">
      <thead>
        <tr>
          <th>ID</th><th>タイトル</th><th>著者</th><th>在庫</th><th>操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="book in books" :key="book.id">
          <td>{{ book.id }}</td>
          <td>
            <span v-if="editId !== book.id">{{ book.title }}</span>
            <input v-else v-model="editForm.title" />
          </td>
          <td>
            <span v-if="editId !== book.id">{{ book.author }}</span>
            <input v-else v-model="editForm.author" />
          </td>
          <td>
            <span v-if="editId !== book.id">{{ book.stock }}</span>
            <input v-else v-model.number="editForm.stock" type="number" min="0" style="width:60px" />
          </td>
          <td>
            <template v-if="editId !== book.id">
              <button @click="startEdit(book)">編集</button>
              <button @click="handleDelete(book.id)" :disabled="deletingId === book.id">
                {{ deletingId === book.id ? '削除中...' : '削除' }}
              </button>
            </template>
            <template v-else>
              <button @click="handleUpdate(book.id)" :disabled="updating">
                {{ updating ? '更新中...' : '保存' }}
              </button>
              <button @click="cancelEdit">キャンセル</button>
            </template>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { listBooks, createBook, updateBook, deleteBook } from '../api.js'

const books = ref([])
const loading = ref(false)
const error = ref('')
const creating = ref(false)
const updating = ref(false)
const deletingId = ref(null)
const editId = ref(null)

const form = ref({ title: '', author: '', stock: 0 })
const editForm = ref({ title: '', author: '', stock: 0 })

async function fetchBooks() {
  loading.value = true
  error.value = ''
  try {
    books.value = await listBooks()
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

async function handleCreate() {
  creating.value = true
  error.value = ''
  try {
    await createBook({ title: form.value.title, author: form.value.author, stock: form.value.stock })
    form.value = { title: '', author: '', stock: 0 }
    await fetchBooks()
  } catch (e) {
    error.value = e.message
  } finally {
    creating.value = false
  }
}

function startEdit(book) {
  editId.value = book.id
  editForm.value = { title: book.title, author: book.author, stock: book.stock }
}

function cancelEdit() {
  editId.value = null
}

async function handleUpdate(id) {
  updating.value = true
  error.value = ''
  try {
    await updateBook(id, { title: editForm.value.title, author: editForm.value.author, stock: editForm.value.stock })
    editId.value = null
    await fetchBooks()
  } catch (e) {
    error.value = e.message
  } finally {
    updating.value = false
  }
}

async function handleDelete(id) {
  deletingId.value = id
  error.value = ''
  try {
    await deleteBook(id)
    await fetchBooks()
  } catch (e) {
    error.value = e.message
  } finally {
    deletingId.value = null
  }
}

onMounted(fetchBooks)
</script>
