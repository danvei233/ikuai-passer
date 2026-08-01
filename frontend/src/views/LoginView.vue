<script setup>
import { computed, onMounted, onUnmounted, reactive, ref, watchEffect } from 'vue'
import { useRouter } from 'vue-router'
import {
  ArrowLeftOutlined,
  BulbOutlined,
  DesktopOutlined,
  LockOutlined,
  StarOutlined,
  SafetyCertificateOutlined,
  UserOutlined,
} from '@ant-design/icons-vue'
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

const STORAGE_KEY = 'ikuaipasser_theme'
const mode = ref('system')
const systemDark = ref(false)
let mq = null

function onMQChange(event) {
  systemDark.value = event.matches
}

onMounted(() => {
  const saved = localStorage.getItem(STORAGE_KEY)
  if (['light', 'dark', 'system'].includes(saved)) mode.value = saved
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
  mode.value = mode.value === 'system' ? 'light' : mode.value === 'light' ? 'dark' : 'system'
  localStorage.setItem(STORAGE_KEY, mode.value)
}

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
    <header class="al-topbar">
      <button class="al-back" @click="router.push('/')">
        <ArrowLeftOutlined />
        <span>用户入口</span>
      </button>
      <button
        class="al-theme"
        :title="mode === 'system' ? '跟随系统' : mode === 'light' ? '亮色模式' : '暗色模式'"
        @click="cycleTheme"
      >
        <BulbOutlined v-if="mode === 'light'" />
        <StarOutlined v-else-if="mode === 'dark'" />
        <DesktopOutlined v-else />
      </button>
    </header>

    <main class="al-main">
      <div class="al-panel">
        <div class="al-mark"><SafetyCertificateOutlined /></div>
        <div class="al-head">
          <span>IKUAIPASSER ADMIN</span>
          <h1>登录管理后台</h1>
          <p>仅限系统管理员访问</p>
        </div>

        <div v-if="errorText" class="al-error">{{ errorText }}</div>

        <Form :model="form" :rules="rules" layout="vertical" @finish="submit">
          <Form.Item label="管理员账号" name="username">
            <Input v-model:value="form.username" size="large" placeholder="admin" autocomplete="username">
              <template #prefix><UserOutlined /></template>
            </Input>
          </Form.Item>
          <Form.Item label="管理员密码" name="password">
            <Input.Password
              v-model:value="form.password"
              size="large"
              placeholder="密码"
              autocomplete="current-password"
            >
              <template #prefix><LockOutlined /></template>
            </Input.Password>
          </Form.Item>
          <Button type="primary" html-type="submit" size="large" block :loading="loading" class="al-submit">
            继续
          </Button>
        </Form>

        <div class="al-default">
          <span>初始账户</span>
          <code>admin / admin</code>
        </div>
      </div>
    </main>

    <footer class="al-footer">ikuaipasser · secure administration</footer>
  </div>
</template>

<style scoped>
.al {
  --al-bg: #f7f7f8;
  --al-surface: #ffffff;
  --al-line: #e2e2e2;
  --al-text: #0d0d0d;
  --al-muted: #6b6b6b;
  --al-brand: #0d0d0d;
  --al-soft: #ececec;

  min-height: 100vh;
  display: flex;
  flex-direction: column;
  color: var(--al-text);
  background: var(--al-bg);
}

.al--dark {
  --al-bg: #212121;
  --al-surface: #2f2f2f;
  --al-line: #424242;
  --al-text: #ececec;
  --al-muted: #a3a3a3;
  --al-brand: #f4f4f4;
  --al-soft: #3a3a3a;
}

.al-topbar {
  min-height: 64px;
  padding: 0 22px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid var(--al-line);
}

.al-back,
.al-theme {
  min-height: 36px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: var(--al-muted);
  background: transparent;
  border: 1px solid transparent;
  border-radius: 6px;
  cursor: pointer;
  transition: color 0.15s, background 0.15s, border-color 0.15s;
}

.al-back {
  padding: 0 10px;
}

.al-theme {
  width: 36px;
}

.al-back:hover,
.al-theme:hover {
  color: var(--al-text);
  background: var(--al-surface);
  border-color: var(--al-line);
}

.al-main {
  flex: 1;
  display: grid;
  place-items: center;
  padding: 48px 24px;
}

.al-panel {
  width: min(390px, 100%);
}

.al-mark {
  width: 44px;
  height: 44px;
  margin-bottom: 24px;
  display: grid;
  place-items: center;
  color: var(--al-brand);
  background: var(--al-soft);
  border: 1px solid color-mix(in srgb, var(--al-brand) 18%, transparent);
  border-radius: 8px;
  font-size: 20px;
}

.al-head {
  margin-bottom: 28px;
}

.al-head > span {
  color: var(--al-brand);
  font-family: 'SFMono-Regular', Consolas, monospace;
  font-size: 11px;
  font-weight: 700;
}

.al-head h1 {
  margin: 8px 0 6px;
  color: var(--al-text);
  font-size: 26px;
  line-height: 1.25;
}

.al-head p {
  margin: 0;
  color: var(--al-muted);
  font-size: 13px;
}

.al-error {
  margin-bottom: 18px;
  padding: 10px 12px;
  color: #c92a43;
  background: #fff0f2;
  border: 1px solid #f2b8c2;
  border-radius: 6px;
  font-size: 13px;
  line-height: 1.5;
}

.al--dark .al-error {
  color: #ff9eae;
  background: #321a20;
  border-color: #5d2934;
}

.al-panel :deep(.ant-input-affix-wrapper) {
  min-height: 44px;
}

.al-panel :deep(.ant-input-prefix) {
  margin-right: 10px;
  color: var(--al-muted);
}

.al-submit {
  height: 44px;
  margin-top: 2px;
}

.al-default {
  margin-top: 22px;
  padding-top: 18px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  color: var(--al-muted);
  border-top: 1px solid var(--al-line);
  font-size: 12px;
}

.al-default code {
  color: var(--al-text);
  font-size: 12px;
}

.al-footer {
  padding: 18px 24px;
  color: var(--al-muted);
  text-align: center;
  border-top: 1px solid var(--al-line);
  font-size: 11px;
}

@media (max-width: 520px) {
  .al-topbar { padding-inline: 12px; }
  .al-main { place-items: start center; padding-top: 38px; }
}
</style>

<style scoped>
.al {
  font-family: var(--font-ui);
  background: var(--al-bg);
}

.al:not(.al--dark) {
  background-color: #f7f7f8 !important;
  background-image: none !important;
}

.al--dark {
  --al-bg: #000000;
  --al-surface: #2f2f2f;
  --al-line: #3d3d3d;
  --al-soft: #3a3a3a;
  background: #000000;
}

.al.al--dark {
  background-color: #000000 !important;
  background-image: none !important;
}

.al-topbar {
  min-height: 60px;
  padding-inline: 18px;
  background: var(--al-bg);
}

.al-back,
.al-theme {
  border-radius: 10px;
}

.al-main {
  padding: 52px 24px 64px;
}

.al-panel {
  width: min(410px, 100%);
}

.al-mark {
  width: 40px;
  height: 40px;
  margin-bottom: 22px;
  border-radius: 10px;
}

.al-head > span {
  font-family: var(--font-ui);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: .04em;
}

.al-head h1 {
  font-size: 28px;
  font-weight: 600;
  letter-spacing: 0;
}

.al-panel :deep(.ant-form-item-label > label) {
  color: var(--al-muted);
  font-size: 12px;
  font-weight: 500;
}

.al-panel :deep(.ant-input-affix-wrapper),
.al-panel :deep(.ant-input) {
  border-radius: 10px;
  box-shadow: none;
}

.al--dark .al-panel :deep(.ant-input-affix-wrapper),
.al--dark .al-panel :deep(.ant-input) {
  background: #2f2f2f;
  border-color: #565656;
}

.al-submit {
  height: 40px;
  border-radius: 10px;
  font-weight: 500;
  box-shadow: none;
}

.al--dark .al-submit {
  color: #0d0d0d !important;
  background: #ececec !important;
  border-color: #ececec !important;
}

.al-default,
.al-footer {
  font-family: var(--font-ui);
}
</style>
