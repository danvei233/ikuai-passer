<script setup>
import { computed, onMounted, onUnmounted, reactive, ref, watchEffect } from 'vue'
import { useRouter } from 'vue-router'
import {
  ArrowRightOutlined,
  BulbOutlined,
  CloudServerOutlined,
  DesktopOutlined,
  DeploymentUnitOutlined,
  GlobalOutlined,
  LockOutlined,
  StarOutlined,
  UserOutlined,
} from '@ant-design/icons-vue'
import { Button, Form, Input, message } from 'ant-design-vue'
import { USER_TOKEN_KEY, apiError, userApi } from '../api'

const router = useRouter()
const loading = ref(false)
const errorText = ref('')
const form = reactive({ username: '', password: '' })
const rules = {
  username: [{ required: true, message: '请输入用户名或邮箱', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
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
    const response = await userApi.post('/api/user/auth/login', form)
    const token = response.data?.data?.access_token || ''
    if (!token) throw new Error('登录响应缺少 access_token')
    localStorage.setItem(USER_TOKEN_KEY, token)
    message.success('登录成功')
    router.push('/user')
  } catch (error) {
    errorText.value = apiError(error)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="pg" :class="{ 'pg--dark': dark }">
    <header class="pg-nav">
      <div class="pg-row pg-nav-inner">
        <div class="pg-brand">
          <img src="/favicon.svg" alt="" class="pg-logo" />
          <div>
            <strong>ikuaipasser</strong>
            <span>用户控制台</span>
          </div>
        </div>
        <div class="pg-nav-actions">
          <button
            class="pg-icon-btn"
            :title="mode === 'system' ? '跟随系统' : mode === 'light' ? '亮色模式' : '暗色模式'"
            @click="cycleTheme"
          >
            <BulbOutlined v-if="mode === 'light'" />
            <StarOutlined v-else-if="mode === 'dark'" />
            <DesktopOutlined v-else />
          </button>
          <Button type="text" class="pg-admin-link" @click="router.push('/admin/login')">
            管理后台
          </Button>
        </div>
      </div>
    </header>

    <main class="pg-main">
      <div class="pg-row pg-layout">
        <section class="pg-context">
          <span class="pg-kicker">IP ACCELERATION CONSOLE</span>
          <h1>加速访问<br />控制台</h1>
          <p>云享互联账户与 iKuai 加速线路的统一入口</p>

          <div class="pg-route" aria-label="连接链路">
            <div class="pg-route-item">
              <span><CloudServerOutlined /></span>
              <strong>云服务器</strong>
            </div>
            <i aria-hidden="true" />
            <div class="pg-route-item">
              <span><DeploymentUnitOutlined /></span>
              <strong>加速节点</strong>
            </div>
            <i aria-hidden="true" />
            <div class="pg-route-item">
              <span><GlobalOutlined /></span>
              <strong>访问地址</strong>
            </div>
          </div>
        </section>

        <section class="pg-login" aria-labelledby="login-title">
          <div class="pg-login-head">
            <span>用户登录</span>
            <h2 id="login-title">欢迎回来</h2>
            <p>使用云享互联（XiaoheiFS）账号</p>
          </div>

          <div v-if="errorText" class="pg-error">{{ errorText }}</div>

          <Form :model="form" :rules="rules" layout="vertical" @finish="submit">
            <Form.Item label="用户名 / 邮箱" name="username">
              <Input
                v-model:value="form.username"
                size="large"
                placeholder="云享互联账号"
                autocomplete="username"
              >
                <template #prefix><UserOutlined /></template>
              </Input>
            </Form.Item>
            <Form.Item label="密码" name="password">
              <Input.Password
                v-model:value="form.password"
                size="large"
                placeholder="账号密码"
                autocomplete="current-password"
              >
                <template #prefix><LockOutlined /></template>
              </Input.Password>
            </Form.Item>
            <Button
              type="primary"
              html-type="submit"
              size="large"
              block
              :loading="loading"
              class="pg-submit"
            >
              登录控制台
              <template #icon><ArrowRightOutlined /></template>
            </Button>
          </Form>

          <div class="pg-login-foot">
            <span class="pg-status-dot" />
            <span>服务运行中</span>
          </div>
        </section>
      </div>
    </main>

    <footer class="pg-footer">
      <div class="pg-row">ikuaipasser · IP 加速通道管理平台</div>
    </footer>
  </div>
</template>

<style scoped>
.pg {
  --pg-bg: #f7f7f8;
  --pg-surface: #ffffff;
  --pg-line: #e2e2e2;
  --pg-text: #0d0d0d;
  --pg-muted: #6b6b6b;
  --pg-soft: #ececec;
  --pg-brand: #0d0d0d;
  --pg-rail: #c7c7c7;
  --pg-nav: rgba(247, 247, 248, 0.94);

  min-height: 100vh;
  display: flex;
  flex-direction: column;
  color: var(--pg-text);
  background:
    linear-gradient(90deg, transparent 49.9%, rgba(0, 0, 0, 0.04) 50%, transparent 50.1%),
    var(--pg-bg);
  transition: background 0.2s, color 0.2s;
}

.pg--dark {
  --pg-bg: #212121;
  --pg-surface: #2f2f2f;
  --pg-line: #424242;
  --pg-text: #ececec;
  --pg-muted: #a3a3a3;
  --pg-soft: #3a3a3a;
  --pg-brand: #f4f4f4;
  --pg-rail: #565656;
  --pg-nav: rgba(33, 33, 33, 0.94);
}

.pg-row {
  width: min(1120px, calc(100% - 48px));
  margin: 0 auto;
}

.pg-nav {
  position: relative;
  z-index: 10;
  border-bottom: 1px solid var(--pg-line);
  background: var(--pg-nav);
  backdrop-filter: blur(12px);
}

.pg-nav-inner {
  min-height: 68px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
}

.pg-brand {
  display: flex;
  align-items: center;
  gap: 11px;
}

.pg-logo {
  width: 30px;
  height: 30px;
}

.pg-brand > div {
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.pg-brand strong {
  color: var(--pg-text);
  font-size: 15px;
  line-height: 1.2;
}

.pg-brand span {
  color: var(--pg-muted);
  font-size: 11px;
}

.pg-nav-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.pg-icon-btn {
  width: 36px;
  height: 36px;
  display: grid;
  place-items: center;
  color: var(--pg-muted);
  background: transparent;
  border: 1px solid transparent;
  border-radius: 6px;
  cursor: pointer;
  transition: color 0.15s, background 0.15s, border-color 0.15s;
}

.pg-icon-btn:hover {
  color: var(--pg-text);
  background: var(--pg-surface);
  border-color: var(--pg-line);
}

.pg-admin-link {
  color: var(--pg-muted) !important;
}

.pg-main {
  flex: 1;
  display: grid;
  align-items: center;
  padding: 52px 0;
}

.pg-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.1fr) minmax(360px, 430px);
  align-items: center;
  gap: clamp(56px, 9vw, 140px);
}

.pg-context {
  min-width: 0;
}

.pg-kicker {
  display: block;
  margin-bottom: 16px;
  color: var(--pg-brand);
  font-family: 'SFMono-Regular', Consolas, monospace;
  font-size: 12px;
  font-weight: 700;
}

.pg-context h1 {
  margin: 0;
  color: var(--pg-text);
  font-size: 64px;
  line-height: 1.04;
  font-weight: 760;
  letter-spacing: 0;
}

.pg-context p {
  margin: 22px 0 0;
  color: var(--pg-muted);
  font-size: 16px;
  line-height: 1.7;
}

.pg-route {
  max-width: 540px;
  margin-top: 50px;
  display: grid;
  grid-template-columns: auto minmax(30px, 1fr) auto minmax(30px, 1fr) auto;
  align-items: start;
  gap: 10px;
}

.pg-route-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 9px;
  color: var(--pg-muted);
}

.pg-route-item > span {
  width: 44px;
  height: 44px;
  display: grid;
  place-items: center;
  color: var(--pg-brand);
  background: var(--pg-soft);
  border: 1px solid color-mix(in srgb, var(--pg-brand) 20%, transparent);
  border-radius: 50%;
  font-size: 19px;
}

.pg-route-item strong {
  color: var(--pg-muted);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.pg-route > i {
  height: 1px;
  margin-top: 22px;
  background: var(--pg-rail);
  position: relative;
}

.pg-route > i::after {
  content: '';
  position: absolute;
  top: -3px;
  right: -1px;
  width: 7px;
  height: 7px;
  border-top: 1px solid var(--pg-rail);
  border-right: 1px solid var(--pg-rail);
  transform: rotate(45deg);
}

.pg-login {
  padding: 32px;
  background: var(--pg-surface);
  border: 1px solid var(--pg-line);
  border-radius: 8px;
  box-shadow: 0 18px 50px rgba(0, 0, 0, 0.09);
}

.pg--dark .pg-login {
  box-shadow: 0 20px 56px rgba(0, 0, 0, 0.28);
}

.pg-login-head {
  margin-bottom: 26px;
}

.pg-login-head > span {
  color: var(--pg-brand);
  font-size: 12px;
  font-weight: 700;
}

.pg-login-head h2 {
  margin: 7px 0 5px;
  color: var(--pg-text);
  font-size: 25px;
  line-height: 1.25;
}

.pg-login-head p {
  margin: 0;
  color: var(--pg-muted);
  font-size: 13px;
}

.pg-error {
  margin-bottom: 18px;
  padding: 10px 12px;
  color: #c92a43;
  background: #fff0f2;
  border: 1px solid #f2b8c2;
  border-radius: 6px;
  font-size: 13px;
  line-height: 1.5;
}

.pg--dark .pg-error {
  color: #ff9eae;
  background: #321a20;
  border-color: #5d2934;
}

.pg-login :deep(.ant-input-affix-wrapper) {
  min-height: 44px;
}

.pg-login :deep(.ant-input-prefix) {
  margin-right: 10px;
  color: var(--pg-muted);
}

.pg-submit {
  height: 44px;
  margin-top: 2px;
  font-size: 14px;
}

.pg-login-foot {
  margin-top: 20px;
  padding-top: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  color: var(--pg-muted);
  border-top: 1px solid var(--pg-line);
  font-size: 12px;
}

.pg-status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #2f9e44;
  box-shadow: 0 0 0 3px rgba(47, 158, 68, 0.12);
}

.pg-footer {
  padding: 18px 0;
  color: var(--pg-muted);
  border-top: 1px solid var(--pg-line);
  font-size: 11px;
}

@media (max-width: 860px) {
  .pg-main { align-items: start; padding: 34px 0 44px; }
  .pg-layout { grid-template-columns: 1fr; gap: 34px; }
  .pg-context h1 { font-size: 42px; }
  .pg-context p { margin-top: 14px; }
  .pg-route { margin-top: 30px; }
  .pg-login { width: 100%; }
}

@media (max-width: 520px) {
  .pg-row { width: calc(100% - 24px); }
  .pg-nav-inner { min-height: 60px; }
  .pg-brand span { display: none; }
  .pg-admin-link { padding-inline: 7px; }
  .pg-main { padding-top: 28px; }
  .pg-context h1 { font-size: 36px; }
  .pg-context p { font-size: 14px; }
  .pg-route { gap: 6px; }
  .pg-route-item > span { width: 38px; height: 38px; font-size: 16px; }
  .pg-route > i { margin-top: 19px; }
  .pg-login { padding: 24px 20px; }
  .pg-footer { text-align: center; }
}
</style>

<style scoped>
.pg {
  font-family: var(--font-ui);
  background: var(--pg-bg);
}

.pg:not(.pg--dark) {
  background-color: #f7f7f8 !important;
  background-image: none !important;
}

.pg--dark {
  --pg-bg: #000000;
  --pg-surface: #2f2f2f;
  --pg-line: #3d3d3d;
  --pg-muted: #a3a3a3;
  --pg-soft: #3a3a3a;
  --pg-rail: #565656;
  --pg-nav: #000000;
  background: #000000;
}

.pg.pg--dark {
  background-color: #000000 !important;
  background-image: none !important;
}

.pg-nav {
  background: var(--pg-nav);
  backdrop-filter: none;
}

.pg-brand strong,
.pg-login-head h2,
.pg-context h1 {
  font-weight: 600;
}

.pg-context h1 {
  font-size: 56px;
}

.pg-kicker {
  font-family: var(--font-ui);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: .04em;
}

.pg-login {
  border-radius: 12px;
  box-shadow: none;
}

.pg--dark .pg-login {
  box-shadow: none;
}

.pg-login-head > span {
  font-weight: 500;
}

.pg-login-head h2 {
  font-size: 24px;
}

.pg-login :deep(.ant-form-item-label > label) {
  color: var(--pg-muted);
  font-size: 12px;
  font-weight: 500;
}

.pg-login :deep(.ant-input-affix-wrapper),
.pg-login :deep(.ant-input) {
  border-radius: 10px;
  box-shadow: none;
}

.pg--dark .pg-login :deep(.ant-input-affix-wrapper),
.pg--dark .pg-login :deep(.ant-input) {
  background: #2f2f2f;
  border-color: #565656;
}

.pg-submit {
  height: 40px;
  border-radius: 10px;
  font-weight: 500;
  box-shadow: none;
}

.pg--dark .pg-submit {
  color: #0d0d0d !important;
  background: #ececec !important;
  border-color: #ececec !important;
}

.pg-route-item > span {
  border-radius: 10px;
}

@media (max-width: 860px) {
  .pg-context h1 { font-size: 42px; }
}
</style>
