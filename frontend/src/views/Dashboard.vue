<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { Play, Square, ScrollText, Send } from 'lucide-vue-next'
import { StartService, StopService, SendTestMessage } from '../wailsjs/go/app/WailsApp'
import { EventsOn } from '../wailsjs/runtime/runtime'

const running = ref(false)
const logs = ref<string[]>([])
const logContainer = ref<HTMLElement | null>(null)

const testName = ref('')
const testContent = ref('')
const sending = ref(false)

let offLog: (() => void) | null = null

onMounted(() => {
  offLog = EventsOn('log', (line: string) => {
    logs.value.push(line)
    if (logs.value.length > 500) logs.value.shift()
    nextTick(() => {
      if (logContainer.value) {
        logContainer.value.scrollTop = logContainer.value.scrollHeight
      }
    })
  })
})

onUnmounted(() => {
  if (offLog) offLog()
})

async function startService() {
  try {
    await StartService()
    running.value = true
    logs.value.push(`[${new Date().toLocaleTimeString()}] 服务已启动`)
  } catch (e: any) {
    logs.value.push(`[${new Date().toLocaleTimeString()}] 启动失败: ${e}`)
  }
}

async function stopService() {
  try {
    await StopService()
    running.value = false
    logs.value.push(`[${new Date().toLocaleTimeString()}] 服务已停止`)
  } catch (e: any) {
    logs.value.push(`[${new Date().toLocaleTimeString()}] 停止失败: ${e}`)
  }
}

async function sendTest() {
  if (!testName.value || !testContent.value) return
  sending.value = true
  try {
    await SendTestMessage(testName.value, testContent.value)
    logs.value.push(`[${new Date().toLocaleTimeString()}] 发送成功 → ${testName.value}`)
  } catch (e: any) {
    logs.value.push(`[${new Date().toLocaleTimeString()}] 发送失败: ${e}`)
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <div class="flex flex-col h-screen">
    <!-- Header -->
    <header class="flex items-center justify-between px-6 py-4 border-b border-border">
      <h1 class="text-lg font-semibold">WeUIBot</h1>
      <div class="flex items-center gap-2">
        <span
          class="inline-block w-2 h-2 rounded-full"
          :class="running ? 'bg-green-500' : 'bg-zinc-500'"
        />
        <span class="text-sm text-muted-foreground">
          {{ running ? '运行中' : '已停止' }}
        </span>
      </div>
    </header>

    <!-- Main -->
    <main class="flex-1 flex flex-col gap-4 p-6 overflow-hidden">
      <!-- Controls -->
      <section class="flex gap-3">
        <button
          @click="startService"
          :disabled="running"
          class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-md bg-primary text-primary-foreground hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <Play class="w-4 h-4" />
          启动服务
        </button>
        <button
          @click="stopService"
          :disabled="!running"
          class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-md bg-secondary text-secondary-foreground hover:bg-secondary/80 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <Square class="w-4 h-4" />
          停止服务
        </button>
      </section>

      <!-- Test Send -->
      <section class="rounded-lg border border-border p-4 space-y-3">
        <div class="flex items-center gap-2">
          <Send class="w-4 h-4 text-muted-foreground" />
          <span class="text-sm font-medium">测试发送</span>
        </div>
        <div class="flex gap-3">
          <input
            v-model="testName"
            placeholder="联系人/群名"
            class="flex-1 h-8 px-2.5 text-sm rounded border border-input bg-background focus:outline-none focus:ring-1 focus:ring-ring"
          />
          <input
            v-model="testContent"
            placeholder="消息内容"
            class="flex-[2] h-8 px-2.5 text-sm rounded border border-input bg-background focus:outline-none focus:ring-1 focus:ring-ring"
            @keyup.enter="sendTest"
          />
          <button
            @click="sendTest"
            :disabled="!running || sending || !testName || !testContent"
            class="inline-flex items-center gap-1.5 px-3 h-8 text-sm rounded-md bg-primary text-primary-foreground hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <Send class="w-3.5 h-3.5" />
            发送
          </button>
        </div>
      </section>

      <!-- Logs -->
      <section class="flex-1 flex flex-col min-h-0">
        <div class="flex items-center gap-2 mb-2">
          <ScrollText class="w-4 h-4 text-muted-foreground" />
          <span class="text-sm font-medium">日志</span>
        </div>
        <div ref="logContainer" class="flex-1 overflow-y-auto rounded-md border border-border bg-card p-3 font-mono text-xs leading-relaxed">
          <p v-if="logs.length === 0" class="text-muted-foreground">暂无日志</p>
          <p v-for="(log, i) in logs" :key="i" class="text-muted-foreground">{{ log }}</p>
        </div>
      </section>
    </main>
  </div>
</template>