<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { CopyOutlined, DeleteOutlined, EditOutlined, LogoutOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons-vue'
import { Alert, Button, Form, Input, Modal, Popconfirm, Select, Space, Spin, Tag, message } from 'ant-design-vue'
import { USER_TOKEN_KEY, apiError, userApi } from '../api'

const router = useRouter()
const loading = ref(false)
const errorText = ref('')
const overview = ref(null)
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

onMounted(load)
</script>

<template>
  <div class="user-console">
    <header class="user-topbar">
      <div class="user-topbar-inner">
        <div class="user-identity">
          <span class="user-eyebrow">ikuaipasser</span>
          <strong>{{ overview?.user?.username || '用户面板' }}</strong>
        </div>
        <Space wrap>
          <Button :loading="loading" @click="load">
            <template #icon><ReloadOutlined /></template>
            刷新
          </Button>
          <Button @click="logout">
            <template #icon><LogoutOutlined /></template>
            退出登录
          </Button>
        </Space>
      </div>
    </header>

    <main class="user-main">
      <Alert v-if="errorText" type="error" show-icon :message="errorText" style="margin-bottom: 16px" />

      <Spin :spinning="loading">
        <section class="user-summary">
          <div>
            <span>机器</span>
            <strong>{{ machines.length }}</strong>
          </div>
          <div>
            <span>可用地址</span>
            <strong>{{ addressCount }}</strong>
          </div>
        </section>

        <section v-if="machines.length" class="machine-list">
          <article v-for="item in machines" :key="item.vps_id" class="machine-card">
            <div class="machine-head">
              <div class="machine-title">
                <strong>{{ item.name }}</strong>
                <span v-if="item.remote_ip">{{ item.remote_ip }}</span>
              </div>
              <div class="machine-tools">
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
                  添加访问地址
                </Button>
              </div>
            </div>

            <div v-if="item.addresses?.length" class="address-list">
              <div v-for="addressItem in item.addresses" :key="`${item.vps_id}-${addressItem.address}-${addressItem.protocol}`" class="address-row">
                <div class="address-copy">
                  <span>{{ addressItem.name }}</span>
                  <strong>{{ addressItem.address }}</strong>
                </div>
                <div class="address-actions">
                  <Tag color="blue">{{ addressItem.protocol }}</Tag>
                  <Button type="primary" @click="copyAddress(addressItem.address)">
                    <template #icon><CopyOutlined /></template>
                    复制
                  </Button>
                  <Button @click="openEdit(item, addressItem)">
                    <template #icon><EditOutlined /></template>
                    编辑
                  </Button>
                  <Popconfirm
                    title="删除这个访问地址？"
                    ok-text="删除"
                    cancel-text="取消"
                    placement="topRight"
                    @confirm="deleteAddress(addressItem)"
                  >
                    <Button danger :loading="!!deletingIDs[addressItem.mapping_id]">
                      <template #icon><DeleteOutlined /></template>
                      删除
                    </Button>
                  </Popconfirm>
                </div>
              </div>
            </div>

            <div v-else class="machine-empty">
              <span>当前机器暂无可展示的访问地址</span>
              <small v-if="item.unavailable_reason">{{ item.unavailable_reason }}</small>
            </div>
          </article>
        </section>

        <section v-else class="user-empty-state">
          登录后没有查询到机器
        </section>
      </Spin>

      <Modal
        v-model:open="createOpen"
        :title="dialogTitle"
        :confirm-loading="createLoading"
        :ok-text="dialogOkText"
        cancel-text="取消"
        @ok="submitAddress"
      >
        <div class="user-create-context">
          <span>机器</span>
          <strong>{{ selectedMachine?.name }}</strong>
        </div>
        <Form layout="vertical" class="user-create-form">
          <Form.Item label="加速出口" required>
            <Select v-model:value="createForm.accelerate_ip_id" placeholder="选择展示给你的加速地址">
              <Select.Option
                v-for="option in selectedAccelerateOptions"
                :key="option.accelerate_ip_id"
                :value="option.accelerate_ip_id"
              >
                {{ option.name }} / {{ option.display_address }}
              </Select.Option>
            </Select>
          </Form.Item>
          <Form.Item label="要加速的线路 / 服务" required>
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
    </main>
  </div>
</template>
