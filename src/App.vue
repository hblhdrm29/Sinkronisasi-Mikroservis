<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import logo from '@/assets/logo.png'
import { Button } from '@/components/ui/button'
import { Sparkles, Send, Trash2 } from 'lucide-vue-next'

interface Message {
  id: number
  text: string
  time: string
}

const taskTitle = ref('')
const socket = ref<WebSocket | null>(null)
const messages = ref<Message[]>([])
const connectionStatus = ref('Disconnected')

const removeMessage = (id: number) => {
  messages.value = messages.value.filter(m => m.id !== id)
}

const connectWebSocket = () => {
  socket.value = new WebSocket('ws://localhost:8086/ws')
  
  socket.value.onopen = () => {
    connectionStatus.value = 'Connected'
    console.log('WS Connected')
  }
  
  socket.value.onmessage = (event) => {
    const data = JSON.parse(event.data)
    messages.value.unshift({
      id: Date.now(),
      text: `Pesan baru: ${data.title}`,
      time: new Date().toLocaleTimeString()
    })
  }
  
  socket.value.onclose = () => {
    connectionStatus.value = 'Disconnected'
    setTimeout(connectWebSocket, 3000)
  }
}

const createTask = async () => {
  if (!taskTitle.value) return
  
  try {
    const response = await fetch('http://localhost:8085/tasks', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ title: taskTitle.value, description: 'Created from Frontend' })
    })
    
    if (response.ok) {
      taskTitle.value = ''
    }
  } catch (error) {
    console.error('Failed to create task:', error)
  }
}

onMounted(() => {
  connectWebSocket()
})

onUnmounted(() => {
  socket.value?.close()
})
</script>

<template>
  <div class="min-h-screen bg-background font-sans selection:bg-primary/20">
    <!-- Navbar -->
    <nav class="sticky top-0 z-50 w-full border-b bg-background/80 backdrop-blur-md">
      <div class="container flex h-16 items-center justify-between px-4 sm:px-8">
        <div class="flex items-center">
          <img :src="logo" alt="Syncro Microservices" class="h-10 w-auto object-contain" />
        </div>
      </div>
    </nav>

    <main>
      <!-- Hero Section -->
      <section class="container relative py-12 sm:py-20 px-4 sm:px-8 text-center overflow-hidden">
        <div class="absolute inset-0 -z-10 bg-[radial-gradient(ellipse_at_center,_var(--tw-gradient-stops))] from-primary/10 via-transparent to-transparent"></div>
        
        <h1 class="mx-auto max-w-4xl text-5xl font-bold tracking-tight sm:text-7xl mb-8 leading-[1.1]">
          Sistem <span class="text-primary italic">Alur Data Kilat</span>
        </h1>
        
        <div class="max-w-md mx-auto mb-12 p-6 rounded-2xl border bg-card shadow-xl">
          <div class="flex flex-col gap-4">
            <label class="text-left text-sm font-medium">Kirim Pesan ke Queue</label>
            <div class="flex gap-2">
              <input 
                v-model="taskTitle"
                type="text" 
                placeholder="Masukkan judul task..." 
                class="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                @keyup.enter="createTask"
              />
              <Button @click="createTask">
                <Send class="h-4 w-4" />
              </Button>
            </div>
          </div>
        </div>

        <!-- Real-time Notifications Feed -->
        <div class="max-w-2xl mx-auto mb-12">
          <div class="flex items-center justify-between mb-4 px-2">
            <h2 class="font-bold flex items-center gap-2">
              <Sparkles class="h-4 w-4 text-primary" /> Log Pesan Real-time
            </h2>
            <span class="text-xs text-muted-foreground">{{ messages.length }} pesan diterima</span>
          </div>
          <div class="space-y-3 max-h-[300px] overflow-y-auto px-2">
            <transition-group name="list">
              <div v-for="msg in messages" :key="msg.id" class="p-4 rounded-xl border bg-card/50 text-left flex justify-between items-center animate-in fade-in slide-in-from-top-2 group">
                <div class="flex flex-col gap-1">
                  <span class="font-medium">{{ msg.text }}</span>
                  <span class="text-[10px] text-muted-foreground bg-muted w-fit px-2 py-0.5 rounded-full">{{ msg.time }}</span>
                </div>
                <Button 
                  variant="ghost" 
                  size="icon" 
                  class="h-8 w-8 text-muted-foreground hover:text-destructive transition-colors opacity-0 group-hover:opacity-100"
                  @click="removeMessage(msg.id)"
                >
                  <Trash2 class="h-4 w-4" />
                </Button>
              </div>
            </transition-group>
            <div v-if="messages.length === 0" class="py-12 text-muted-foreground italic border-2 border-dashed rounded-2xl">
              Belum ada pesan. Kirim task di atas!
            </div>
          </div>
        </div>
      </section>
    </main>

    <footer class="border-t py-8 bg-muted/30">
      <div class="container text-center text-sm text-muted-foreground">
        <p>&copy; 2026 Arus Data Mikroservis.</p>
      </div>
    </footer>
  </div>
</template>

<style scoped>
.list-enter-active,
.list-leave-active {
  transition: all 0.5s ease;
}
.list-enter-from {
  opacity: 0;
  transform: translateY(-30px);
}
.list-leave-to {
  opacity: 0;
  transform: translateX(30px);
}
</style>
