<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Save, RotateCcw } from 'lucide-vue-next'
import { GetConfig, SaveConfig } from '../wailsjs/go/app/WailsApp'
import type { config } from '../wailsjs/go/models'

const cfg = ref<config.Config | null>(null)
const saving = ref(false)
const message = ref('')

onMounted(async () => {
  try {
    cfg.value = await GetConfig()
  } catch (e: any) {
    message.value = `加载配置失败: ${e}`
  }
})

async function saveConfig() {
  if (!cfg.value) return
  saving.value = true
  message.value = ''
  try {
    await SaveConfig(cfg.value)
    message.value = '配置已保存'
  } catch (e: any) {
    message.value = `保存失败: ${e}`
  } finally {
    saving.value = false
  }
}

async function resetConfig() {
  try {
    cfg.value = await GetConfig()
    message.value = '已重置为当前配置'
  } catch (e: any) {
    message.value = `重置失败: ${e}`
  }
}
</script>

<template>
  <div class="h-full overflow-y-auto">
    <div class="max-w-2xl mx-auto py-6 px-6 space-y-5">
      <!-- Header -->
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-semibold">配置</h2>
        <div class="flex gap-2">
          <button
            @click="resetConfig"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs rounded-md bg-secondary text-secondary-foreground hover:bg-secondary/80"
          >
            <RotateCcw class="w-3 h-3" />
            重置
          </button>
          <button
            @click="saveConfig"
            :disabled="saving"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs rounded-md bg-primary text-primary-foreground hover:bg-primary/90 disabled:opacity-50"
          >
            <Save class="w-3 h-3" />
            保存
          </button>
        </div>
      </div>

      <p v-if="message" class="text-xs text-green-400">{{ message }}</p>

      <template v-if="cfg">
        <!-- Server -->
        <div class="rounded-lg border border-border p-4 space-y-3">
          <h3 class="text-xs font-medium text-muted-foreground uppercase tracking-wider">服务器</h3>
          <div class="grid grid-cols-2 gap-x-4 gap-y-3">
            <label class="space-y-1">
              <span class="text-xs text-muted-foreground">端口</span>
              <input v-model.number="cfg.server.port" type="number" class="w-full h-8 px-2.5 text-sm rounded border border-input bg-background focus:outline-none focus:ring-1 focus:ring-ring" />
            </label>
            <label class="space-y-1">
              <span class="text-xs text-muted-foreground">Bearer Token</span>
              <input v-model="cfg.auth.bearer_token" type="password" class="w-full h-8 px-2.5 text-sm rounded border border-input bg-background focus:outline-none focus:ring-1 focus:ring-ring" />
            </label>
          </div>
        </div>

        <!-- AI -->
        <div class="rounded-lg border border-border p-4 space-y-3">
          <h3 class="text-xs font-medium text-muted-foreground uppercase tracking-wider">AI</h3>
          <div class="grid grid-cols-2 gap-x-4 gap-y-3">
            <label class="space-y-1">
              <span class="text-xs text-muted-foreground">Provider</span>
              <input v-model="cfg.ai.provider" class="w-full h-8 px-2.5 text-sm rounded border border-input bg-background focus:outline-none focus:ring-1 focus:ring-ring" />
            </label>
            <label class="space-y-1">
              <span class="text-xs text-muted-foreground">Model</span>
              <input v-model="cfg.ai.model" class="w-full h-8 px-2.5 text-sm rounded border border-input bg-background focus:outline-none focus:ring-1 focus:ring-ring" />
            </label>
            <label class="space-y-1">
              <span class="text-xs text-muted-foreground">API Key</span>
              <input v-model="cfg.ai.api_key" type="password" class="w-full h-8 px-2.5 text-sm rounded border border-input bg-background focus:outline-none focus:ring-1 focus:ring-ring" />
            </label>
            <label class="space-y-1">
              <span class="text-xs text-muted-foreground">Base URL</span>
              <input v-model="cfg.ai.base_url" class="w-full h-8 px-2.5 text-sm rounded border border-input bg-background focus:outline-none focus:ring-1 focus:ring-ring" />
            </label>
            <label class="space-y-1">
              <span class="text-xs text-muted-foreground">Mode</span>
              <select v-model="cfg.ai.mode" class="w-full h-8 px-2.5 text-sm rounded border border-input bg-background focus:outline-none focus:ring-1 focus:ring-ring">
                <option value="auto">auto</option>
                <option value="always">always</option>
                <option value="off">off</option>
              </select>
            </label>
          </div>
        </div>

        <!-- Hook -->
        <div class="rounded-lg border border-border p-4 space-y-3">
          <h3 class="text-xs font-medium text-muted-foreground uppercase tracking-wider">JS Hook</h3>
          <div class="grid grid-cols-2 gap-x-4 gap-y-3 items-end">
            <label class="flex items-center gap-2 h-8">
              <input v-model="cfg.hook.enabled" type="checkbox" class="w-4 h-4 rounded border-input accent-primary" />
              <span class="text-sm">启用</span>
            </label>
            <label class="space-y-1">
              <span class="text-xs text-muted-foreground">脚本路径</span>
              <input v-model="cfg.hook.script_path" class="w-full h-8 px-2.5 text-sm rounded border border-input bg-background focus:outline-none focus:ring-1 focus:ring-ring" />
            </label>
          </div>
        </div>

        <!-- Log -->
        <div class="rounded-lg border border-border p-4 space-y-3">
          <h3 class="text-xs font-medium text-muted-foreground uppercase tracking-wider">日志</h3>
          <div class="grid grid-cols-2 gap-x-4 gap-y-3">
            <label class="space-y-1">
              <span class="text-xs text-muted-foreground">级别</span>
              <select v-model="cfg.log.level" class="w-full h-8 px-2.5 text-sm rounded border border-input bg-background focus:outline-none focus:ring-1 focus:ring-ring">
                <option value="debug">debug</option>
                <option value="info">info</option>
                <option value="warn">warn</option>
                <option value="error">error</option>
              </select>
            </label>
            <label class="space-y-1">
              <span class="text-xs text-muted-foreground">文件路径</span>
              <input v-model="cfg.log.file_path" class="w-full h-8 px-2.5 text-sm rounded border border-input bg-background focus:outline-none focus:ring-1 focus:ring-ring" />
            </label>
          </div>
          <div class="flex flex-wrap gap-x-6 gap-y-2 pt-1">
            <label class="flex items-center gap-2">
              <input v-model="cfg.log.console" type="checkbox" class="w-4 h-4 rounded border-input accent-primary" />
              <span class="text-sm">控制台输出</span>
            </label>
            <label class="flex items-center gap-2">
              <input v-model="cfg.log.ai.enabled" type="checkbox" class="w-4 h-4 rounded border-input accent-primary" />
              <span class="text-sm">AI 日志</span>
            </label>
            <label class="flex items-center gap-2">
              <input v-model="cfg.log.request.enabled" type="checkbox" class="w-4 h-4 rounded border-input accent-primary" />
              <span class="text-sm">请求日志</span>
            </label>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>