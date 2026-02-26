<template>
  <div>
    <h1>社内図書貸出 — 社員画面</h1>
    <nav style="margin-bottom:16px;">
      <button @click="currentView = 'books'" :style="currentView === 'books' ? 'font-weight:bold' : ''">
        書籍検索 / 予約
      </button>
      <button @click="currentView = 'loans'" :style="currentView === 'loans' ? 'font-weight:bold' : ''" style="margin-left:8px;">
        貸出履歴
      </button>
    </nav>
    <BooksView v-if="currentView === 'books'" />
    <LoansView v-else-if="currentView === 'loans'" />
  </div>
</template>

<script setup>
import { ref } from 'vue'
import BooksView from './components/BooksView.vue'
import LoansView from './components/LoansView.vue'

const currentView = ref('books')
</script>
