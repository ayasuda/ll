<template>
  <div>
    <h1>社内図書貸出 — 管理者画面</h1>
    <nav style="margin-bottom:16px;">
      <button @click="currentView = 'books'" :style="currentView === 'books' ? 'font-weight:bold' : ''">
        Books 管理
      </button>
      <button @click="currentView = 'reservations'" :style="currentView === 'reservations' ? 'font-weight:bold' : ''" style="margin-left:8px;">
        予約承認
      </button>
    </nav>
    <BooksView v-if="currentView === 'books'" />
    <ReservationsView v-else-if="currentView === 'reservations'" />
  </div>
</template>

<script setup>
import { ref } from 'vue'
import BooksView from './components/BooksView.vue'
import ReservationsView from './components/ReservationsView.vue'

const currentView = ref('books')
</script>
