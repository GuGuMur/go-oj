<script setup lang="ts">
import MainLayout from './layouts/MainLayout.vue'
import { useRoute, RouterView } from 'vue-router';
import { NConfigProvider, NMessageProvider } from 'naive-ui'
const route = useRoute()
</script>

<template>
  <n-config-provider>
    <n-message-provider closable>
        <MainLayout />
    </n-message-provider>
  </n-config-provider>
</template>

<style scoped></style>
