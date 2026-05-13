<script setup>
import { reactive, ref, computed, onMounted, onUnmounted, watchEffect } from 'vue'
import { useRouter } from 'vue-router'
import { LockOutlined, UserOutlined, CloseOutlined } from '@ant-design/icons-vue'
import { Button, Form, Input, message } from 'ant-design-vue'
import { USER_TOKEN_KEY, apiError, userApi } from '../api'

const router = useRouter()
const showModal = ref(false)
const loading = ref(false)
const errorText = ref('')
const form = reactive({ username: '', password: '' })
const rules = {
  username: [{ required: true, message: '请输入用户名或邮箱', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

/* ── dark mode: follow system, with manual toggle ── */
const STORAGE_KEY = 'ikuaipasser_theme'
const mode = ref('system')
const systemDark = ref(false)

let mq = null
function onMQChange(e) { systemDark.value = e.matches }

onMounted(() => {
  const saved = localStorage.getItem(STORAGE_KEY)
  if (saved === 'light' || saved === 'dark' || saved === 'system') {
    mode.value = saved
  }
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

/* ── login ── */
function openLogin() {
  errorText.value = ''
  showModal.value = true
}

function closeLogin() {
  if (loading.value) return
  showModal.value = false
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
    <!-- animated bg -->
    <div class="pg-bg" aria-hidden="true">
      <div class="pg-bg-glow pg-bg-glow--a" />
      <div class="pg-bg-glow pg-bg-glow--b" />
      <div class="pg-bg-glow pg-bg-glow--c" />
      <div class="pg-bg-grid" />
    </div>

    <!-- nav -->
    <nav class="pg-nav">
      <div class="pg-row">
        <div class="pg-brand">
          <img src="/favicon.svg" alt="" class="pg-logo" />
          <span>ikuaipasser</span>
        </div>
        <div class="pg-nav-actions">
          <button class="pg-theme-btn" @click="cycleTheme" :title="mode === 'system' ? '跟随系统' : mode === 'light' ? '亮色模式' : '暗色模式'">
            <svg v-if="themeIcon === 'light'" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="5"/><line x1="12" y1="1" x2="12" y2="3"/><line x1="12" y1="21" x2="12" y2="23"/><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"/><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"/><line x1="1" y1="12" x2="3" y2="12"/><line x1="21" y1="12" x2="23" y2="12"/><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"/><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"/></svg>
            <svg v-else-if="themeIcon === 'dark'" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>
            <svg v-else width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="3" width="20" height="14" rx="2" ry="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/></svg>
          </button>
          <Button type="link" size="small" class="pg-link" @click="router.push('/admin/login')">管理后台</Button>
          <Button type="primary" @click="openLogin">立即使用</Button>
        </div>
      </div>
    </nav>

    <!-- hero -->
    <section class="pg-hero">
      <div class="pg-row">
        <div class="pg-hero-center">
          <span class="pg-tag">IP Acceleration Platform</span>
          <h1>IP 加速通道<br />管理平台</h1>
          <p>
            为您的机器分配加速 IP 端口映射，实现低延迟高速访问。<br />
            使用云享互联（XiaoheiFS）账号登录，即可管理所有加速通道。
          </p>
          <div class="pg-hero-btns">
            <Button type="primary" size="large" @click="openLogin">立即使用</Button>
          </div>
        </div>
      </div>
    </section>

    <!-- features -->
    <section class="pg-features">
      <div class="pg-row">
        <div class="pg-feat-grid">
          <div class="pg-feat">
            <div class="pg-feat-dot pg-feat-dot--purple">
              <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z"/></svg>
            </div>
            <strong>极速映射</strong>
            <span>一键创建端口转发，自动分配最优端口</span>
          </div>
          <div class="pg-feat">
            <div class="pg-feat-dot pg-feat-dot--green">
              <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>
            </div>
            <strong>安全可靠</strong>
            <span>基于 iKuai 企业级路由器 DNAT 规则</span>
          </div>
          <div class="pg-feat">
            <div class="pg-feat-dot pg-feat-dot--blue">
              <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="2" y1="12" x2="22" y2="12"/><path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"/></svg>
            </div>
            <strong>多线加速</strong>
            <span>支持多条加速线路，灵活选择切换</span>
          </div>
          <div class="pg-feat">
            <div class="pg-feat-dot pg-feat-dot--amber">
              <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="23 4 23 10 17 10"/><path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"/></svg>
            </div>
            <strong>实时同步</strong>
            <span>与云享互联平台数据自动同步</span>
          </div>
        </div>
      </div>
    </section>

    <!-- footer -->
    <footer class="pg-footer">
      <div class="pg-row">
        <span>ikuaipasser &mdash; IP 加速通道管理平台</span>
      </div>
    </footer>

    <!-- login modal (inside ConfigProvider scope, no Teleport) -->
    <Transition name="overlay">
      <div v-if="showModal" class="lm-overlay" @click.self="closeLogin">
        <Transition name="modal" appear>
          <div class="lm" @click.stop>
            <button class="lm-close" @click="closeLogin"><CloseOutlined /></button>
            <div class="lm-head">
              <h2>登录</h2>
              <p>使用云享互联（XiaoheiFS）账号</p>
            </div>

            <div v-if="errorText" class="lm-err">{{ errorText }}</div>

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
                class="lm-submit"
              >
                登录
              </Button>
            </Form>
          </div>
        </Transition>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
/* ═══════════════════════════════════
   CSS Variables — light / dark
   ═══════════════════════════════════ */
.pg {
  --bg: #f8fafc;
  --surface: #ffffff;
  --surface-border: #edf0f4;
  --text-1: #0f172a;
  --text-2: #64748b;
  --text-3: #94a3b8;
  --nav-glass: rgba(255,255,255,.8);
  --footer-line: #f1f5f9;

  --glow-a: rgba(124,58,237,.12);
  --glow-b: rgba(59,130,246,.10);
  --glow-c: rgba(236,72,153,.08);
  --grid-color: rgba(0,0,0,.03);

  --dot-purple-bg: #f0ebff; --dot-purple-fg: #7c3aed;
  --dot-green-bg: #ecfdf5;  --dot-green-fg: #059669;
  --dot-blue-bg: #eff6ff;   --dot-blue-fg: #2563eb;
  --dot-amber-bg: #fef3c7;  --dot-amber-fg: #d97706;

  --overlay-bg: rgba(15,23,42,.3);
  --modal-shadow: rgba(0,0,0,.12);

  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--bg);
  color: var(--text-1);
  position: relative;
  transition: background .3s, color .3s;
}

.pg--dark {
  --bg: #0b0f1a;
  --surface: #141926;
  --surface-border: #1e2740;
  --text-1: #e8ecf4;
  --text-2: #8b95aa;
  --text-3: #4e5a70;
  --nav-glass: rgba(11,15,26,.75);
  --footer-line: #1a2035;

  --glow-a: rgba(124,58,237,.18);
  --glow-b: rgba(59,130,246,.14);
  --glow-c: rgba(236,72,153,.10);
  --grid-color: rgba(255,255,255,.025);

  --dot-purple-bg: rgba(124,58,237,.15);  --dot-purple-fg: #a78bfa;
  --dot-green-bg: rgba(5,150,105,.15);    --dot-green-fg: #34d399;
  --dot-blue-bg: rgba(37,99,235,.15);     --dot-blue-fg: #60a5fa;
  --dot-amber-bg: rgba(217,119,6,.15);    --dot-amber-fg: #fbbf24;

  --overlay-bg: rgba(0,0,0,.55);
  --modal-shadow: rgba(0,0,0,.4);
}

.pg-row {
  width: min(960px, calc(100% - 40px));
  margin: 0 auto;
}

/* ══════ Animated Background ══════ */
.pg-bg {
  position: fixed;
  inset: 0;
  z-index: 0;
  overflow: hidden;
  pointer-events: none;
}

.pg-bg-glow {
  position: absolute;
  border-radius: 50%;
  filter: blur(100px);
  will-change: transform;
}

.pg-bg-glow--a {
  width: 600px; height: 600px;
  background: var(--glow-a);
  top: -15%; left: -10%;
  animation: drift-a 18s ease-in-out infinite alternate;
}

.pg-bg-glow--b {
  width: 500px; height: 500px;
  background: var(--glow-b);
  bottom: -10%; right: -8%;
  animation: drift-b 22s ease-in-out infinite alternate;
}

.pg-bg-glow--c {
  width: 400px; height: 400px;
  background: var(--glow-c);
  top: 40%; left: 55%;
  animation: drift-c 16s ease-in-out infinite alternate;
}

.pg-bg-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(var(--grid-color) 1px, transparent 1px),
    linear-gradient(90deg, var(--grid-color) 1px, transparent 1px);
  background-size: 60px 60px;
  mask-image: radial-gradient(ellipse 70% 60% at 50% 40%, black, transparent);
  -webkit-mask-image: radial-gradient(ellipse 70% 60% at 50% 40%, black, transparent);
}

@keyframes drift-a {
  0%   { transform: translate(0, 0) scale(1); }
  100% { transform: translate(120px, 60px) scale(1.15); }
}

@keyframes drift-b {
  0%   { transform: translate(0, 0) scale(1); }
  100% { transform: translate(-90px, -50px) scale(1.1); }
}

@keyframes drift-c {
  0%   { transform: translate(0, 0) scale(1); }
  100% { transform: translate(60px, -40px) scale(1.2); }
}

/* ══════ Nav ══════ */
.pg-nav {
  height: 56px;
  border-bottom: 1px solid var(--surface-border);
  position: sticky;
  top: 0;
  z-index: 50;
  background: var(--nav-glass);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  transition: background .3s, border-color .3s;
}

.pg-nav .pg-row {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.pg-brand {
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 16px;
  font-weight: 700;
  color: var(--text-1);
  letter-spacing: -0.01em;
}

.pg-logo {
  width: 26px;
  height: 26px;
}

.pg-nav-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.pg-theme-btn {
  width: 32px;
  height: 32px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--text-3);
  cursor: pointer;
  display: grid;
  place-items: center;
  transition: background .12s, color .12s;
}

.pg-theme-btn:hover {
  background: var(--surface-border);
  color: var(--text-2);
}

.pg-link {
  color: var(--text-3) !important;
  font-size: 13px;
}

.pg-link:hover {
  color: var(--text-2) !important;
}

/* ══════ Hero ══════ */
.pg-hero {
  position: relative;
  z-index: 1;
  padding: 80px 0 60px;
  text-align: center;
}

.pg-hero-center {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20px;
}

.pg-tag {
  display: inline-block;
  padding: 5px 16px;
  border-radius: 20px;
  background: var(--dot-purple-bg);
  color: var(--dot-purple-fg);
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.04em;
  transition: background .3s, color .3s;
}

.pg-hero h1 {
  margin: 0;
  font-size: 44px;
  font-weight: 700;
  color: var(--text-1);
  letter-spacing: -0.03em;
  line-height: 1.15;
  transition: color .3s;
}

.pg-hero p {
  margin: 0;
  max-width: 480px;
  font-size: 16px;
  line-height: 1.75;
  color: var(--text-2);
  transition: color .3s;
}

.pg-hero-btns {
  margin-top: 8px;
}

.pg-hero-btns .ant-btn {
  height: 48px;
  padding: 0 36px;
  font-size: 16px;
  font-weight: 600;
  border-radius: 12px;
}

/* ══════ Features ══════ */
.pg-features {
  position: relative;
  z-index: 1;
  padding: 0 0 80px;
}

.pg-feat-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}

.pg-feat {
  padding: 24px 20px;
  border-radius: 14px;
  border: 1px solid var(--surface-border);
  background: var(--surface);
  display: flex;
  flex-direction: column;
  gap: 10px;
  transition: border-color .15s, box-shadow .15s, background .3s;
}

.pg-feat:hover {
  border-color: var(--text-3);
  box-shadow: 0 4px 20px rgba(0,0,0,.06);
}

.pg-feat-dot {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  transition: background .3s, color .3s;
}

.pg-feat-dot--purple { background: var(--dot-purple-bg); color: var(--dot-purple-fg); }
.pg-feat-dot--green  { background: var(--dot-green-bg);  color: var(--dot-green-fg); }
.pg-feat-dot--blue   { background: var(--dot-blue-bg);   color: var(--dot-blue-fg); }
.pg-feat-dot--amber  { background: var(--dot-amber-bg);  color: var(--dot-amber-fg); }

.pg-feat strong {
  font-size: 15px;
  color: var(--text-1);
  transition: color .3s;
}

.pg-feat span {
  font-size: 13px;
  line-height: 1.6;
  color: var(--text-2);
  transition: color .3s;
}

/* ══════ Footer ══════ */
.pg-footer {
  position: relative;
  z-index: 1;
  margin-top: auto;
  padding: 24px 0;
  text-align: center;
  font-size: 12px;
  color: var(--text-3);
  border-top: 1px solid var(--footer-line);
  transition: border-color .3s, color .3s;
}

/* ══════ Login Modal ══════ */
.lm-overlay {
  position: fixed;
  inset: 0;
  z-index: 200;
  background: var(--overlay-bg);
  backdrop-filter: blur(6px);
  -webkit-backdrop-filter: blur(6px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  transition: background .3s;
}

.lm {
  position: relative;
  width: min(400px, 100%);
  padding: 36px 32px 32px;
  border: 1px solid var(--surface-border);
  border-radius: 18px;
  box-shadow: 0 24px 64px var(--modal-shadow);
  transition: background .3s, border-color .3s, box-shadow .3s;
  /* use CSS var for background but also fall back to what antd provides */
  background: var(--surface);
}

.lm-close {
  position: absolute;
  top: 16px;
  right: 16px;
  width: 32px;
  height: 32px;
  border: none;
  background: var(--surface-border);
  border-radius: 8px;
  display: grid;
  place-items: center;
  cursor: pointer;
  color: var(--text-2);
  font-size: 14px;
  transition: background .12s;
}

.lm-close:hover {
  opacity: .7;
}

.lm-head {
  margin-bottom: 28px;
}

.lm-head h2 {
  margin: 0 0 4px;
  font-size: 22px;
  font-weight: 700;
  color: var(--text-1);
}

.lm-head p {
  margin: 0;
  font-size: 14px;
  color: var(--text-3);
}

.lm-err {
  padding: 10px 14px;
  margin-bottom: 16px;
  border-radius: 10px;
  background: #fef2f2;
  border: 1px solid #fecaca;
  color: #dc2626;
  font-size: 13px;
  line-height: 1.5;
}

.lm-submit {
  height: 44px;
  font-size: 15px;
  font-weight: 600;
  border-radius: 10px;
  margin-top: 4px;
}

/* ══════ Transitions ══════ */
.overlay-enter-active,
.overlay-leave-active {
  transition: opacity .2s ease;
}

.overlay-enter-from,
.overlay-leave-to {
  opacity: 0;
}

.modal-enter-active {
  transition: transform .25s cubic-bezier(.16,1,.3,1), opacity .2s ease;
}

.modal-leave-active {
  transition: transform .15s ease, opacity .12s ease;
}

.modal-enter-from {
  opacity: 0;
  transform: translateY(16px) scale(.97);
}

.modal-leave-to {
  opacity: 0;
  transform: translateY(8px) scale(.99);
}

/* ══════ Responsive ══════ */
@media (max-width: 768px) {
  .pg-hero {
    padding: 52px 0 40px;
  }

  .pg-hero h1 {
    font-size: 28px;
  }

  .pg-hero p {
    font-size: 14px;
  }

  .pg-feat-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 12px;
  }

  .pg-feat {
    padding: 20px 16px;
  }

  .pg-features {
    padding: 0 0 48px;
  }

  .pg-hero-btns .ant-btn {
    height: 44px;
    padding: 0 28px;
    font-size: 15px;
  }

  .lm {
    padding: 28px 24px 24px;
    border-radius: 14px;
  }
}

@media (max-width: 480px) {
  .pg-feat-grid {
    grid-template-columns: 1fr;
  }

  .pg-hero h1 {
    font-size: 24px;
  }

  .pg-row {
    width: calc(100% - 24px);
  }
}
</style>
