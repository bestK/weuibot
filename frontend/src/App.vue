<script setup lang="ts">
import { ref } from 'vue'
import { Monitor, Settings } from 'lucide-vue-next'
import Dashboard from './views/Dashboard.vue'
import SettingsView from './views/Settings.vue'

const currentView = ref<'dashboard' | 'settings'>('dashboard')
</script>

<template>
  <div class="flex h-screen bg-background text-foreground">
    <!-- Sidebar -->
    <nav class="w-12 flex flex-col items-center py-4 gap-3 border-r border-border">
      <button
        @click="currentView = 'dashboard'"
        :class="[
          'p-2 rounded-md transition-colors',
          currentView === 'dashboard' ? 'bg-accent text-accent-foreground' : 'text-muted-foreground hover:text-foreground'
        ]"
        title="控制台"
      >
        <Monitor class="w-5 h-5" />
      </button>
      <button
        @click="currentView = 'settings'"
        :class="[
          'p-2 rounded-md transition-colors',
          currentView === 'settings' ? 'bg-accent text-accent-foreground' : 'text-muted-foreground hover:text-foreground'
        ]"
        title="配置"
      >
        <Settings class="w-5 h-5" />
      </button>
    </nav>

    <!-- Content -->
    <div class="flex-1 min-w-0">
      <Dashboard v-if="currentView === 'dashboard'" />
      <SettingsView v-else />
    </div>
  </div>
</template>