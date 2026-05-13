<script setup>
import { computed, onMounted, onUnmounted, reactive, ref, watch, watchEffect } from 'vue'
import { useRouter } from 'vue-router'
import { CopyOutlined, DeleteOutlined, EditOutlined, LogoutOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons-vue'
import { Alert, Button, Form, Input, Modal, Popconfirm, Select, Space, Spin, Tag, message } from 'ant-design-vue'
import { USER_TOKEN_KEY, apiError, userApi } from '../api'

const router = useRouter()
const loading = ref(false)
const errorText = ref('')
const overview = ref(null)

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
  load()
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
const createOpen = ref(false)
const createLoading = ref(false)
const suggestLoading = ref(false)
const portSuggestOptions = ref([])
const selectedMachine = ref(null)
const editingAddress = ref(null)
const deletingIDs = reactive({})
const createForm = reactive({
  accelerate_ip_id: undefined,
  source_port_mapping_id: undefined,
  name: '',
  preferred_external_port: undefined,
})
const machines = computed(() => overview.value?.items || [])
const addressCount = computed(() => machines.value.reduce((total, item) => total + (item.addresses?.length || 0), 0))
const selectedAccelerateOptions = computed(() => selectedMachine.value?.accelerate_options || [])
const selectedServiceOptions = computed(() => selectedMachine.value?.service_options || [])
const dialogTitle = computed(() => editingAddress.value ? '编辑访问地址' : '添加访问地址')
const dialogOkText = computed(() => editingAddress.value ? '保存' : '创建')

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const response = await userApi.get('/api/user/overview')
    overview.value = response.data?.data || null
  } catch (error) {
    errorText.value = apiError(error)
  } finally {
    loading.value = false
  }
}

async function copyAddress(address) {
  await navigator.clipboard.writeText(address)
  message.success('地址已复制')
}

function openCreate(item) {
  const options = item.accelerate_options || []
  if (!options.length) {
    message.warning(item.unavailable_reason || '当前机器暂无可用线路，请联系管理员启用')
    return
  }
  if (!(item.service_options?.length)) {
    message.warning(item.unavailable_reason || '当前机器没有可选择的服务')
    return
  }
  selectedMachine.value = item
  editingAddress.value = null
  createForm.accelerate_ip_id = options[0].accelerate_ip_id
  createForm.source_port_mapping_id = item.service_options?.[0]?.id
  createForm.name = ''
  createForm.preferred_external_port = undefined
  portSuggestOptions.value = []
  createOpen.value = true
}

function openEdit(item, addressItem) {
  if (!addressItem.mapping_id) {
    message.warning('这条地址缺少映射编号，无法编辑')
    return
  }
  if (!addressItem.source_port_mapping_id) {
    message.warning('这条地址缺少原服务记录，无法编辑')
    return
  }
  selectedMachine.value = item
  editingAddress.value = addressItem
  createForm.accelerate_ip_id = addressItem.accelerate_ip_id
  createForm.source_port_mapping_id = addressItem.source_port_mapping_id
  createForm.name = addressItem.name || ''
  createForm.preferred_external_port = addressItem.external_port || undefined
  portSuggestOptions.value = addressItem.external_port
    ? [{ label: String(addressItem.external_port), value: String(addressItem.external_port) }]
    : []
  createOpen.value = true
}

async function fetchPortSuggestions() {
  if (!createOpen.value || !selectedMachine.value || !createForm.accelerate_ip_id || !createForm.source_port_mapping_id) {
    portSuggestOptions.value = []
    return
  }
  suggestLoading.value = true
  try {
    const params = new URLSearchParams({
      vps_id: String(selectedMachine.value.vps_id),
      accelerate_ip_id: String(createForm.accelerate_ip_id),
      source_port_mapping_id: String(createForm.source_port_mapping_id),
      count: '8',
    })
    if (createForm.preferred_external_port !== undefined && createForm.preferred_external_port !== null) {
      params.set('preferred_external_port', String(createForm.preferred_external_port))
    }
    const response = await userApi.get(`/api/user/ports/suggest?${params}`)
    const ports = response.data?.data?.items || []
    portSuggestOptions.value = ports.map((port) => ({
      label: String(port),
      value: String(port),
    }))
  } catch (error) {
    portSuggestOptions.value = []
  } finally {
    suggestLoading.value = false
  }
}

function handlePreferredPortSearch(value) {
  const digits = String(value || '').replace(/\D/g, '').slice(0, 5)
  createForm.preferred_external_port = digits ? Number(digits) : undefined
}

function handlePreferredPortSelect(value) {
  createForm.preferred_external_port = value ? Number(value) : undefined
}

async function submitAddress() {
  if (!selectedMachine.value) return
  if (!createForm.accelerate_ip_id || !createForm.source_port_mapping_id) {
    message.warning('请选择加速出口和要加速的服务')
    return
  }
  if (editingAddress.value && !createForm.preferred_external_port) {
    message.warning('请填写访问端口')
    return
  }
  createLoading.value = true
  errorText.value = ''
  try {
    const payload = {
      vps_id: selectedMachine.value.vps_id,
      accelerate_ip_id: Number(createForm.accelerate_ip_id),
      source_port_mapping_id: Number(createForm.source_port_mapping_id),
      name: createForm.name || '',
    }
    if (createForm.preferred_external_port) {
      payload.preferred_external_port = Number(createForm.preferred_external_port)
    }
    if (editingAddress.value) {
      await userApi.put(`/api/user/accelerate-mappings/${editingAddress.value.mapping_id}`, {
        ...payload,
        external_port: Number(createForm.preferred_external_port),
      })
      message.success('访问地址已保存')
    } else {
      await userApi.post('/api/user/accelerate-mappings', payload)
      message.success('访问地址已创建')
    }
    createOpen.value = false
    editingAddress.value = null
    await load()
  } catch (error) {
    errorText.value = apiError(error)
  } finally {
    createLoading.value = false
  }
}

async function deleteAddress(addressItem) {
  if (!addressItem.mapping_id) {
    message.warning('这条地址缺少映射编号，无法删除')
    return
  }
  deletingIDs[addressItem.mapping_id] = true
  errorText.value = ''
  try {
    await userApi.delete(`/api/user/accelerate-mappings/${addressItem.mapping_id}`)
    message.success('访问地址已删除')
    await load()
  } catch (error) {
    errorText.value = apiError(error)
  } finally {
    deletingIDs[addressItem.mapping_id] = false
  }
}

function logout() {
  localStorage.removeItem(USER_TOKEN_KEY)
  router.push('/')
}

function statusLabel(status, adminStatus) {
  const value = adminStatus && adminStatus !== 'normal' ? adminStatus : status
  const map = {
    running: '运行中',
    active: '运行中',
    normal: '正常',
    locked: '已锁定',
    stopped: '已停止',
    shutdown: '已关机',
    provisioning: '开通中',
    failed: '异常',
  }
  return map[value] || value || '未知'
}

function statusColor(status, adminStatus) {
  const value = adminStatus && adminStatus !== 'normal' ? adminStatus : status
  if (['running', 'active', 'normal'].includes(value)) return 'success'
  if (['locked', 'stopped', 'shutdown'].includes(value)) return 'warning'
  if (['failed'].includes(value)) return 'error'
  return 'default'
}

let suggestTimer = 0
watch(
  () => [
    createOpen.value,
    createForm.accelerate_ip_id,
    createForm.source_port_mapping_id,
    createForm.preferred_external_port,
  ],
  () => {
    clearTimeout(suggestTimer)
    suggestTimer = window.setTimeout(fetchPortSuggestions, 180)
  },
)
</script>

<template>
  <div class="ud" :class="{ 'ud--dark': dark }">
    <!-- subtle bg -->
    <div class="ud-bg" aria-hidden="true">
      <div class="ud-bg-glow ud-bg-glow--a" />
      <div class="ud-bg-glow ud-bg-glow--b" />
    </div>

    <!-- topbar -->
    <header class="ud-bar">
      <div class="ud-row">
        <div class="ud-bar-left">
          <img src="/favicon.svg" alt="" class="ud-bar-logo" />
          <div class="ud-bar-text">
            <span class="ud-bar-eyebrow">ikuaipasser</span>
            <strong class="ud-bar-name">{{ overview?.user?.username || '用户面板' }}</strong>
          </div>
        </div>
        <div class="ud-bar-right">
          <button class="ud-theme-btn" @click="cycleTheme" :title="mode === 'system' ? '跟随系统' : mode === 'light' ? '亮色模式' : '暗色模式'">
            <svg v-if="themeIcon === 'light'" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="5"/><line x1="12" y1="1" x2="12" y2="3"/><line x1="12" y1="21" x2="12" y2="23"/><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"/><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"/><line x1="1" y1="12" x2="3" y2="12"/><line x1="21" y1="12" x2="23" y2="12"/><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"/><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"/></svg>
            <svg v-else-if="themeIcon === 'dark'" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>
            <svg v-else width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="3" width="20" height="14" rx="2" ry="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/></svg>
          </button>
          <Button :loading="loading" @click="load" class="ud-bar-btn">
            <template #icon><ReloadOutlined /></template>
            刷新
          </Button>
          <Button @click="logout" class="ud-bar-btn">
            <template #icon><LogoutOutlined /></template>
            退出
          </Button>
        </div>
      </div>
    </header>

    <!-- main -->
    <main class="ud-main">
      <div class="ud-row">
        <Alert v-if="errorText" type="error" show-icon :message="errorText" style="margin-bottom:16px" />

        <Spin :spinning="loading">
          <!-- stats -->
          <div class="ud-stats">
            <div class="ud-stat">
              <span class="ud-stat-label">机器</span>
              <strong class="ud-stat-value">{{ machines.length }}</strong>
            </div>
            <div class="ud-stat">
              <span class="ud-stat-label">可用地址</span>
              <strong class="ud-stat-value">{{ addressCount }}</strong>
            </div>
          </div>

          <!-- machine list -->
          <div v-if="machines.length" class="ud-machines">
            <div v-for="item in machines" :key="item.vps_id" class="ud-card">
              <div class="ud-card-head">
                <div class="ud-card-info">
                  <strong class="ud-card-name">{{ item.name }}</strong>
                  <span v-if="item.remote_ip" class="ud-card-ip">{{ item.remote_ip }}</span>
                </div>
                <div class="ud-card-actions">
                  <Tag :color="statusColor(item.status, item.admin_status)">
                    {{ statusLabel(item.status, item.admin_status) }}
                  </Tag>
                  <Button
                    type="primary"
                    :disabled="!item.can_create_address"
                    :title="item.unavailable_reason || ''"
                    @click="openCreate(item)"
                  >
                    <template #icon><PlusOutlined /></template>
                    添加
                  </Button>
                </div>
              </div>

              <div v-if="item.addresses?.length" class="ud-addrs">
                <div
                  v-for="addressItem in item.addresses"
                  :key="`${item.vps_id}-${addressItem.address}-${addressItem.protocol}`"
                  class="ud-addr"
                >
                  <div class="ud-addr-main">
                    <span class="ud-addr-name">{{ addressItem.name }}</span>
                    <strong class="ud-addr-value">{{ addressItem.address }}</strong>
                  </div>
                  <div class="ud-addr-side">
                    <Tag color="blue">{{ addressItem.protocol }}</Tag>
                    <Button type="primary" size="small" @click="copyAddress(addressItem.address)">
                      <template #icon><CopyOutlined /></template>
                      复制
                    </Button>
                    <Button size="small" @click="openEdit(item, addressItem)">
                      <template #icon><EditOutlined /></template>
                    </Button>
                    <Popconfirm
                      title="删除这个访问地址？"
                      ok-text="删除"
                      cancel-text="取消"
                      placement="topRight"
                      @confirm="deleteAddress(addressItem)"
                    >
                      <Button size="small" danger :loading="!!deletingIDs[addressItem.mapping_id]">
                        <template #icon><DeleteOutlined /></template>
                      </Button>
                    </Popconfirm>
                  </div>
                </div>
              </div>

              <div v-else class="ud-card-empty">
                <span>暂无访问地址</span>
                <small v-if="item.unavailable_reason">{{ item.unavailable_reason }}</small>
              </div>
            </div>
          </div>

          <div v-else class="ud-empty">
            <span>没有查询到机器</span>
          </div>
        </Spin>

        <!-- create / edit modal -->
        <Modal
          v-model:open="createOpen"
          :title="dialogTitle"
          :confirm-loading="createLoading"
          :ok-text="dialogOkText"
          cancel-text="取消"
          @ok="submitAddress"
        >
          <div class="ud-ctx">
            <span>机器</span>
            <strong>{{ selectedMachine?.name }}</strong>
          </div>
          <Form layout="vertical">
            <Form.Item label="加速出口" required>
              <Select v-model:value="createForm.accelerate_ip_id" placeholder="选择加速地址">
                <Select.Option
                  v-for="option in selectedAccelerateOptions"
                  :key="option.accelerate_ip_id"
                  :value="option.accelerate_ip_id"
                >
                  {{ option.name }} / {{ option.display_address }}
                </Select.Option>
              </Select>
            </Form.Item>
            <Form.Item label="要加速的服务" required>
              <Select v-model:value="createForm.source_port_mapping_id" placeholder="选择已有服务记录">
                <Select.Option
                  v-for="option in selectedServiceOptions"
                  :key="option.id"
                  :value="option.id"
                >
                  {{ option.name }} / {{ option.protocol }} / {{ option.port || '原记录' }}
                </Select.Option>
              </Select>
            </Form.Item>
            <Form.Item label="名称">
              <Input v-model:value="createForm.name" :maxlength="64" placeholder="可不填，默认使用所选服务名称" />
            </Form.Item>
            <Form.Item label="期望访问端口">
              <Select
                show-search
                allow-clear
                :value="createForm.preferred_external_port ? String(createForm.preferred_external_port) : undefined"
                :options="portSuggestOptions"
                :loading="suggestLoading"
                :filter-option="false"
                placeholder="输入端口，下面会推荐可用端口"
                @search="handlePreferredPortSearch"
                @change="handlePreferredPortSelect"
              />
            </Form.Item>
          </Form>
        </Modal>
      </div>
    </main>
  </div>
</template>

<style scoped>
/* ── variables ── */
.ud {
  --bg: #f4f5f7;
  --surface: #ffffff;
  --surface-border: #ebedf2;
  --surface-hover: #f8f9fb;
  --bar-bg: #0f172a;
  --bar-text: #e2e8f0;
  --bar-muted: #64748b;
  --text-1: #0f172a;
  --text-2: #475569;
  --text-3: #94a3b8;
  --glow-a: rgba(124,58,237,.06);
  --glow-b: rgba(59,130,246,.05);
  --stat-bg: linear-gradient(135deg, #7c3aed, #6d28d9);
  --stat-bg2: linear-gradient(135deg, #2563eb, #1d4ed8);
  --empty-bg: #f8f9fb;
  --ctx-bg: #f8f9fb;
  --addr-border: #f1f5f9;
  --addr-hover: #fafbfc;

  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--bg);
  color: var(--text-1);
  position: relative;
  transition: background .3s, color .3s;
}

/* dark */
.ud--dark {
  --bg: #0b0f1a;
  --surface: #141926;
  --surface-border: #1e2740;
  --surface-hover: #1a2035;
  --bar-bg: #0a0e18;
  --bar-text: #e2e8f0;
  --bar-muted: #4e5a70;
  --text-1: #e8ecf4;
  --text-2: #8b95aa;
  --text-3: #4e5a70;
  --glow-a: rgba(124,58,237,.08);
  --glow-b: rgba(59,130,246,.06);
  --stat-bg: linear-gradient(135deg, #6d28d9, #5b21b6);
  --stat-bg2: linear-gradient(135deg, #1d4ed8, #1e40af);
  --empty-bg: #111728;
  --ctx-bg: #111728;
  --addr-border: #1e2740;
  --addr-hover: #1a2035;
}

.ud-row {
  width: min(1080px, calc(100% - 40px));
  margin: 0 auto;
}

/* ── background glow ── */
.ud-bg {
  position: fixed;
  inset: 0;
  pointer-events: none;
  z-index: 0;
  overflow: hidden;
}

.ud-bg-glow {
  position: absolute;
  border-radius: 50%;
  filter: blur(120px);
}

.ud-bg-glow--a {
  width: 500px; height: 500px;
  background: var(--glow-a);
  top: -10%; left: -5%;
  animation: uda 20s ease-in-out infinite alternate;
}

.ud-bg-glow--b {
  width: 400px; height: 400px;
  background: var(--glow-b);
  bottom: -10%; right: -5%;
  animation: udb 24s ease-in-out infinite alternate;
}

@keyframes uda {
  0% { transform: translate(0,0); }
  100% { transform: translate(80px,40px); }
}
@keyframes udb {
  0% { transform: translate(0,0); }
  100% { transform: translate(-60px,-30px); }
}

/* ── topbar ── */
.ud-bar {
  position: sticky;
  top: 0;
  z-index: 50;
  background: var(--bar-bg);
  border-bottom: 1px solid rgba(255,255,255,.06);
  transition: background .3s;
}

.ud-bar .ud-row {
  min-height: 64px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.ud-bar-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.ud-bar-logo {
  width: 28px;
  height: 28px;
}

.ud-bar-text {
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.ud-bar-eyebrow {
  font-size: 11px;
  color: var(--bar-muted);
  text-transform: uppercase;
  letter-spacing: .06em;
}

.ud-bar-name {
  font-size: 16px;
  color: var(--bar-text);
  font-weight: 600;
}

.ud-bar-right {
  display: flex;
  gap: 8px;
}

.ud-bar-btn {
  border-radius: 8px !important;
}

.ud-theme-btn {
  width: 36px;
  height: 36px;
  border: none;
  border-radius: 8px;
  background: rgba(255,255,255,.1);
  color: var(--bar-text);
  cursor: pointer;
  display: grid;
  place-items: center;
  transition: background .12s;
}

.ud-theme-btn:hover {
  background: rgba(255,255,255,.18);
}

/* ── main ── */
.ud-main {
  position: relative;
  z-index: 1;
  flex: 1;
  padding: 24px 0 48px;
}

/* ── stats ── */
.ud-stats {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  margin-bottom: 20px;
}

.ud-stat {
  padding: 20px 22px;
  border-radius: 14px;
  color: #fff;
  display: flex;
  flex-direction: column;
  gap: 6px;
  transition: transform .15s;
}

.ud-stat:first-child {
  background: var(--stat-bg);
}

.ud-stat:last-child {
  background: var(--stat-bg2);
}

.ud-stat:hover {
  transform: translateY(-1px);
}

.ud-stat-label {
  font-size: 13px;
  opacity: .8;
}

.ud-stat-value {
  font-size: 32px;
  line-height: 1;
  font-weight: 700;
}

/* ── machine cards ── */
.ud-machines {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(480px, 1fr));
  gap: 16px;
}

.ud-card {
  background: var(--surface);
  border: 1px solid var(--surface-border);
  border-radius: 14px;
  overflow: hidden;
  transition: background .3s, border-color .3s, box-shadow .15s;
}

.ud-card:hover {
  box-shadow: 0 4px 20px rgba(0,0,0,.04);
}

.ud-card-head {
  padding: 18px 20px;
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  border-bottom: 1px solid var(--surface-border);
}

.ud-card-info {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.ud-card-name {
  font-size: 16px;
  color: var(--text-1);
  line-height: 1.3;
  overflow-wrap: anywhere;
}

.ud-card-ip {
  font-size: 12px;
  color: var(--text-3);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

.ud-card-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}

/* ── address rows ── */
.ud-addrs {
  display: flex;
  flex-direction: column;
}

.ud-addr {
  padding: 14px 20px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  border-bottom: 1px solid var(--addr-border);
  transition: background .1s;
}

.ud-addr:last-child {
  border-bottom: 0;
}

.ud-addr:hover {
  background: var(--addr-hover);
}

.ud-addr-main {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.ud-addr-name {
  font-size: 13px;
  color: var(--text-2);
}

.ud-addr-value {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 17px;
  color: var(--text-1);
  line-height: 1.25;
  overflow-wrap: anywhere;
}

.ud-addr-side {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

/* ── empty states ── */
.ud-card-empty {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  color: var(--text-3);
  font-size: 13px;
  background: var(--empty-bg);
  transition: background .3s;
}

.ud-card-empty small {
  color: #d97706;
}

.ud-empty {
  min-height: 200px;
  display: grid;
  place-items: center;
  border: 1px dashed var(--surface-border);
  border-radius: 14px;
  color: var(--text-3);
  font-size: 14px;
  background: var(--surface);
  transition: background .3s, border-color .3s;
}

/* ── modal context ── */
.ud-ctx {
  margin-bottom: 16px;
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  background: var(--ctx-bg);
  border-radius: 10px;
  border: 1px solid var(--surface-border);
  transition: background .3s, border-color .3s;
}

.ud-ctx span {
  font-size: 12px;
  color: var(--text-3);
}

.ud-ctx strong {
  color: var(--text-1);
}

/* ── responsive ── */
@media (max-width: 768px) {
  .ud-bar .ud-row {
    flex-direction: column;
    align-items: stretch;
    padding: 12px 0;
    gap: 10px;
  }

  .ud-bar-right {
    width: 100%;
  }

  .ud-bar-right .ud-bar-btn {
    flex: 1;
  }

  .ud-machines {
    grid-template-columns: 1fr;
  }

  .ud-card-head {
    flex-direction: column;
  }

  .ud-card-actions {
    width: 100%;
    justify-content: space-between;
  }

  .ud-addr {
    flex-direction: column;
    align-items: stretch;
  }

  .ud-addr-side {
    justify-content: flex-end;
    flex-wrap: wrap;
  }

  .ud-stats {
    grid-template-columns: repeat(2, 1fr);
  }

  .ud-row {
    width: calc(100% - 24px);
  }
}

@media (max-width: 480px) {
  .ud-stats {
    grid-template-columns: 1fr;
  }

  .ud-stat {
    flex-direction: row;
    align-items: center;
    justify-content: space-between;
  }

  .ud-stat-value {
    font-size: 26px;
  }
}
</style>
