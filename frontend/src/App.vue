<script setup lang="ts">
import { ref } from 'vue'
import { Monitor, Settings, PanelLeftClose, PanelLeftOpen } from 'lucide-vue-next'
import Dashboard from './views/Dashboard.vue'
import SettingsView from './views/Settings.vue'

const currentView = ref<'dashboard' | 'settings'>('dashboard')
const collapsed = ref(false)
</script>

<template>
  <div class="flex h-screen bg-background text-foreground">
    <!-- Sidebar -->
    <nav
      :class="[
        'flex flex-col border-r border-border transition-all duration-200 ease-in-out',
        collapsed ? 'w-12' : 'w-44'
      ]"
    >
      <div class="flex-1 flex flex-col py-3 gap-1 px-2">
        <button
          @click="currentView = 'dashboard'"
          :class="[
            'flex items-center gap-3 px-2 py-2 rounded-md transition-colors text-sm',
            currentView === 'dashboard' ? 'bg-accent text-accent-foreground' : 'text-muted-foreground hover:text-foreground hover:bg-accent/50'
          ]"
        >
          <Monitor class="w-4 h-4 shrink-0" />
          <span v-if="!collapsed" class="truncate">控制台</span>
        </button>
        <button
          @click="currentView = 'settings'"
          :class="[
            'flex items-center gap-3 px-2 py-2 rounded-md transition-colors text-sm',
            currentView === 'settings' ? 'bg-accent text-accent-foreground' : 'text-muted-foreground hover:text-foreground hover:bg-accent/50'
          ]"
        >
          <Settings class="w-4 h-4 shrink-0" />
          <span v-if="!collapsed" class="truncate">配置</span>
        </button>
      </div>

      <!-- Collapse toggle -->
      <div class="px-2 py-3 border-t border-border">
        <button
          @click="collapsed = !collapsed"
          class="flex items-center gap-3 px-2 py-2 rounded-md text-muted-foreground hover:text-foreground hover:bg-accent/50 transition-colors text-sm w-full"
        >
          <PanelLeftClose v-if="!collapsed" class="w-4 h-4 shrink-0" />
          <PanelLeftOpen v-else class="w-4 h-4 shrink-0" />
          <span v-if="!collapsed" class="truncate">收起</span>
        </button>
      </div>
    </nav>

    <!-- Content -->
    <div class="flex-1 min-w-0">
      <Dashboard v-if="currentView === 'dashboard'" />
      <SettingsView v-else />
    </div>
  </div>
</template>