<script setup>
import { reactive, ref, computed, onMounted, onUnmounted, watchEffect } from 'vue'
import { useRouter } from 'vue-router'
import { LockOutlined, UserOutlined } from '@ant-design/icons-vue'
import { Button, Form, Input, message } from 'ant-design-vue'
import api, { ADMIN_TOKEN_KEY, apiError } from '../api'

const router = useRouter()
const loading = ref(false)
const errorText = ref('')
const form = reactive({ username: 'admin', password: 'admin' })
const rules = {
  username: [{ required: true, message: '请输入管理员账号', trigger: 'blur' }],
  password: [{ required: true, message: '请输入管理员密码', trigger: 'blur' }],
}

/* ── dark mode ── */
const STORAGE_KEY = 'ikuaipasser_theme'
const mode = ref('system')
const systemDark = ref(false)
let mq = null
function onMQChange(e) { systemDark.value = e.matches }

onMounted(() => {
  const saved = localStorage.getItem(STORAGE_KEY)
  if (saved === 'light' || saved === 'dark' || saved === 'system') mode.value = saved
  mq = window.matchMedia('(prefers-color-scheme: dark)')
  systemDark.value = mq.matches
  mq.addEventListener('change', onMQChange)
})

onUnmounted(() => {
  if (mq) mq.removeEventListener('change', onMQChange)
})

const dark = computed(() => mode.value === 'dark' || (mode.value === 'system' && systemDark.value))

watchEffect(() => {
  document.documentElement.setAttribute('data-theme', dark.value ? 'dark' : 'light')
})

function cycleTheme() {
  const next = mode.value === 'system' ? 'light' : mode.value === 'light' ? 'dark' : 'system'
  mode.value = next
  localStorage.setItem(STORAGE_KEY, next)
}

const themeIcon = computed(() => {
  if (mode.value === 'light') return 'light'
  if (mode.value === 'dark') return 'dark'
  return 'system'
})

async function submit() {
  loading.value = true
  errorText.value = ''
  try {
    const response = await api.post('/api/auth/login', form)
    localStorage.setItem(ADMIN_TOKEN_KEY, response.data?.data?.token || '')
    message.success('登录成功')
    router.push('/admin/dashboard')
  } catch (error) {
    errorText.value = apiError(error)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="al" :class="{ 'al--dark': dark }">
    <!-- bg -->
    <div class="al-bg" aria-hidden="true">
      <div class="al-bg-glow al-bg-glow--a" />
      <div class="al-bg-glow al-bg-glow--b" />
      <div class="al-bg-grid" />
    </div>

    <!-- theme toggle -->
    <button class="al-theme" @click="cycleTheme" :title="mode === 'system' ? '跟随系统' : mode === 'light' ? '亮色模式' : '暗色模式'">
      <svg v-if="themeIcon === 'light'" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="5"/><line x1="12" y1="1" x2="12" y2="3"/><line x1="12" y1="21" x2="12" y2="23"/><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"/><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"/><line x1="1" y1="12" x2="3" y2="12"/><line x1="21" y1="12" x2="23" y2="12"/><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"/><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"/></svg>
      <svg v-else-if="themeIcon === 'dark'" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>
      <svg v-else width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="3" width="20" height="14" rx="2" ry="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/></svg>
    </button>

    <!-- card -->
    <div class="al-card">
      <div class="al-head">
        <img src="/favicon.svg" alt="" class="al-logo" />
        <div>
          <h1>管理后台</h1>
          <p>ikuaipasser admin console</p>
        </div>
      </div>

      <div v-if="errorText" class="al-err">{{ errorText }}</div>

      <Form :model="form" :rules="rules" layout="vertical" @finish="submit">
        <Form.Item label="管理员账号" name="username">
          <Input v-model:value="form.username" size="large" placeholder="admin" autocomplete="username">
            <template #prefix><UserOutlined style="color:var(--al-text3)" /></template>
          </Input>
        </Form.Item>
        <Form.Item label="管理员密码" name="password">
          <Input.Password v-model:value="form.password" size="large" placeholder="密码" autocomplete="current-password">
            <template #prefix><LockOutlined style="color:var(--al-text3)" /></template>
          </Input.Password>
        </Form.Item>
        <Button type="primary" html-type="submit" size="large" block :loading="loading" class="al-submit">
          登录管理后台
        </Button>
      </Form>

      <p class="al-hint">默认账号：admin / 默认密码：admin</p>
    </div>
  </div>
</template>

<style scoped>
.al {
  --al-bg: #0f172a;
  --al-card-bg: rgba(30, 41, 59, 0.85);
  --al-card-border: rgba(255, 255, 255, 0.08);
  --al-text1: #e2e8f0;
  --al-text2: #94a3b8;
  --al-text3: #475569;
  --al-err-bg: rgba(220, 38, 38, 0.12);
  --al-err-border: rgba(220, 38, 38, 0.3);
  --al-err-text: #fca5a5;
  --al-hint: rgba(255, 255, 255, 0.35);
  --al-glow-a: rgba(124, 58, 237, 0.14);
  --al-glow-b: rgba(59, 130, 246, 0.10);
  --al-grid: rgba(255, 255, 255, 0.025);
  --al-theme-bg: rgba(255, 255, 255, 0.08);
  --al-theme-hover: rgba(255, 255, 255, 0.16);
  --al-theme-fg: #94a3b8;

  min-height: 100vh;
  display: grid;
  place-items: center;
  position: relative;
  background: var(--al-bg);
  color: var(--al-text1);
  padding: 24px;
  overflow: hidden;
}

.al--dark {
  --al-bg: #050810;
  --al-card-bg: rgba(20, 25, 38, 0.92);
  --al-glow-a: rgba(124, 58, 237, 0.20);
  --al-glow-b: rgba(59, 130, 246, 0.14);
}

/* ── background ── */
.al-bg {
  position: fixed;
  inset: 0;
  pointer-events: none;
  overflow: hidden;
}

.al-bg-glow {
  position: absolute;
  border-radius: 50%;
  filter: blur(120px);
}

.al-bg-glow--a {
  width: 550px; height: 550px;
  background: var(--al-glow-a);
  top: -12%; left: -8%;
  animation: alga 18s ease-in-out infinite alternate;
}

.al-bg-glow--b {
  width: 450px; height: 450px;
  background: var(--al-glow-b);
  bottom: -10%; right: -6%;
  animation: algb 22s ease-in-out infinite alternate;
}

.al-bg-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(var(--al-grid) 1px, transparent 1px),
    linear-gradient(90deg, var(--al-grid) 1px, transparent 1px);
  background-size: 60px 60px;
  mask-image: radial-gradient(ellipse 60% 60% at 50% 50%, black, transparent);
  -webkit-mask-image: radial-gradient(ellipse 60% 60% at 50% 50%, black, transparent);
}

@keyframes alga {
  0% { transform: translate(0, 0); }
  100% { transform: translate(100px, 50px); }
}

@keyframes algb {
  0% { transform: translate(0, 0); }
  100% { transform: translate(-70px, -40px); }
}

/* ── theme button ── */
.al-theme {
  position: fixed;
  top: 20px;
  right: 20px;
  z-index: 10;
  width: 38px;
  height: 38px;
  border: none;
  border-radius: 10px;
  background: var(--al-theme-bg);
  color: var(--al-theme-fg);
  cursor: pointer;
  display: grid;
  place-items: center;
  transition: background .15s;
}

.al-theme:hover {
  background: var(--al-theme-hover);
}

/* ── card ── */
.al-card {
  position: relative;
  z-index: 1;
  width: min(420px, 100%);
  padding: 36px 32px 28px;
  border: 1px solid var(--al-card-border);
  border-radius: 20px;
  background: var(--al-card-bg);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  box-shadow: 0 24px 80px rgba(0, 0, 0, 0.35);
}

.al-head {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 28px;
}

.al-logo {
  width: 40px;
  height: 40px;
}

.al-head h1 {
  margin: 0;
  font-size: 24px;
  font-weight: 700;
  color: var(--al-text1);
  line-height: 1.2;
}

.al-head p {
  margin: 2px 0 0;
  font-size: 13px;
  color: var(--al-text2);
}

.al-err {
  padding: 10px 14px;
  margin-bottom: 16px;
  border-radius: 10px;
  background: var(--al-err-bg);
  border: 1px solid var(--al-err-border);
  color: var(--al-err-text);
  font-size: 13px;
  line-height: 1.5;
}

.al-submit {
  height: 44px;
  font-size: 15px;
  font-weight: 600;
  border-radius: 10px;
  margin-top: 4px;
}

.al-hint {
  margin: 16px 0 0;
  font-size: 12px;
  color: var(--al-hint);
  text-align: center;
}
</style>
