<script setup>
import Sidebar from './Sidebar.vue'
import { RouterView } from 'vue-router'
</script>
<template>
  <div class="flex h-screen">
    <Sidebar />
    <RouterView />
  </div>
</template>
