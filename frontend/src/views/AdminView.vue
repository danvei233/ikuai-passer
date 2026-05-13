<script setup>
import { computed, h, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ApiOutlined,
  AppstoreOutlined,
  ClusterOutlined,
  DashboardOutlined,
  DeploymentUnitOutlined,
  DisconnectOutlined,
  LinkOutlined,
  NodeIndexOutlined,
  ReloadOutlined,
  SettingOutlined,
} from '@ant-design/icons-vue'
import {
  Alert,
  Button,
  Card,
  Checkbox,
  Descriptions,
  Divider,
  Drawer,
  Empty,
  Form,
  Input,
  InputNumber,
  Layout,
  List,
  Menu,
  Modal,
  Select,
  Space,
  Spin,
  Switch,
  Table,
  Tag,
  message,
} from 'ant-design-vue'
import api, { apiError, extractData } from '../api'

const { Header, Sider, Content } = Layout
const route = useRoute()
const router = useRouter()

const sectionMeta = [
  { key: 'dashboard', label: '仪表盘', icon: DashboardOutlined },
  { key: 'xiaohei', label: '小黑FS 对接', icon: ApiOutlined },
  { key: 'routers', label: 'iKuai 管理', icon: SettingOutlined },
  { key: 'accelerate-ips', label: '加速 IP', icon: GlobalOutlinedCompat },
  { key: 'nodes', label: '节点', icon: NodeIndexOutlined },
  { key: 'instances', label: '实例', icon: ClusterOutlined },
  { key: 'services', label: '服务', icon: AppstoreOutlined },
  { key: 'mappings', label: '端口映射', icon: DeploymentUnitOutlined },
]

function GlobalOutlinedCompat() {
  return h('span', { class: 'anticon' }, '🌐')
}

function renderMenuIcon(iconComponent) {
  return h(iconComponent)
}

const menuItems = sectionMeta.map((item) => ({
  key: item.key,
  icon: renderMenuIcon(item.icon),
  label: item.label,
}))

const state = reactive({
  me: { username: 'admin' },
  summary: {},
  routers: [],
  accelerateIPs: [],
  nodes: [],
  instances: [],
  serviceRecords: [],
  portMappings: [],
  xiaoheiPreview: [],
  xiaoheiFailures: [],
})

const ui = reactive({
  pageLoading: false,
  sectionLoading: false,
  saving: false,
  xiaoheiSyncing: false,
  errorText: '',
  successText: '',
  drawerOpen: false,
  drawerType: '',
  editingId: null,
  xiaoheiTest: null,
  suggestPorts: [],
})

const xiaoheiForm = reactive({
  base_url: '',
  api_key: '',
  timeout_sec: 15,
  preview_limit: 20,
  sync_services: true,
})

const accountForm = reactive({
  username: 'admin',
  password: '',
})

const routerForm = reactive({
  name: '',
  router_type: 'level1',
  base_url: '',
  username: 'admin',
  password: '',
  enabled: true,
  remark: '',
})

const accelerateForm = reactive({
  ikuai_router_id: undefined,
  name: '',
  line_field: '',
  display_address: '',
  port_range_start: 20000,
  port_range_end: 60000,
  enabled: true,
  default_visible: true,
  remark: '',
})

const nodeForm = reactive({
  name: '',
  host_ip: '',
  enabled: true,
  remark: '',
})

const instanceForm = reactive({
  node_id: undefined,
  name: '',
  natip: '',
  enabled: true,
  remark: '',
})

const serviceForm = reactive({
  instance_id: undefined,
  name: '',
  protocol: 'tcp',
  internal_port: undefined,
  host_mapped_port: undefined,
  enabled: true,
  remark: '',
})

const mappingForm = reactive({
  service_record_id: undefined,
  accelerate_ip_id: undefined,
  protocol: 'tcp',
  preferred_external_port: undefined,
  external_port: undefined,
})

const nodeDrawerLinks = ref([])

const currentSection = computed(() => route.params.section || 'dashboard')
const drawerTitle = computed(() => {
  const map = {
    router: 'iKuai 配置',
    accelerate: '加速 IP',
    node: '节点',
    instance: '实例',
    service: '服务记录',
    mapping: '端口映射',
  }
  return `${ui.editingId ? '编辑' : '新增'} ${map[ui.drawerType] || ''}`.trim()
})

const nodeOptions = computed(() => state.nodes.filter((item) => item.enabled))
const routerOptions = computed(() => state.routers.filter((item) => item.enabled))
const instanceOptions = computed(() => state.instances.filter((item) => item.enabled))
const serviceOptions = computed(() => state.serviceRecords.filter((item) => item.enabled))
const accelerateOptions = computed(() => state.accelerateIPs.filter((item) => item.enabled))
const routerSelectOptions = computed(() => state.routers.map((item) => ({
  label: `${item.name} / ${item.router_type}`,
  value: item.id,
})))
const dashboardMetrics = computed(() => [
  {
    label: 'iKuai',
    value: state.summary.ikuai_routers || 0,
    detail: `${state.routers.filter((item) => routerStatus(item) === '在线').length} 在线`,
    icon: SettingOutlined,
    tone: 'blue',
  },
  {
    label: '加速 IP',
    value: state.summary.accelerate_ips || 0,
    detail: `${state.accelerateIPs.filter((item) => item.enabled).length} 启用`,
    icon: GlobalOutlinedCompat,
    tone: 'cyan',
  },
  {
    label: '节点',
    value: state.summary.nodes || 0,
    detail: `${state.nodes.filter((item) => item.enabled).length} 启用`,
    icon: NodeIndexOutlined,
    tone: 'green',
  },
  {
    label: '实例',
    value: state.summary.instances || 0,
    detail: `${state.instances.filter((item) => item.enabled).length} 启用`,
    icon: ClusterOutlined,
    tone: 'orange',
  },
  {
    label: '服务记录',
    value: state.summary.service_records || 0,
    detail: `${state.serviceRecords.filter((item) => item.enabled).length} 启用`,
    icon: AppstoreOutlined,
    tone: 'slate',
  },
  {
    label: '端口映射',
    value: state.summary.active_mappings || 0,
    detail: `${state.summary.problem_mappings || 0} 异常`,
    icon: DeploymentUnitOutlined,
    tone: (state.summary.problem_mappings || 0) > 0 ? 'red' : 'green',
  },
])
const routerHealth = computed(() => {
  const online = state.routers.filter((item) => routerStatus(item) === '在线').length
  const failed = state.routers.filter((item) => routerStatus(item) === '异常').length
  const unknown = Math.max((state.summary.ikuai_routers || 0) - online - failed, 0)
  return { online, failed, unknown }
})
const mappingHealth = computed(() => ({
  active: state.summary.active_mappings || 0,
  problem: state.summary.problem_mappings || 0,
}))

function setMessage(type, text) {
  ui.errorText = type === 'error' ? text : ''
  ui.successText = type === 'success' ? text : ''
}

function routeTo(section) {
  router.push(`/admin/${section}`)
}

function logout() {
  localStorage.removeItem('ikuaipasser_admin_token')
  router.push('/admin/login')
}

function boolText(value) {
  return value ? '是' : '否'
}

function statusTag(status) {
  if (status === 'active' || status === '在线') return 'success'
  if (status === 'failed' || status === '异常' || status === 'out_of_sync') return 'error'
  if (status === 'pending') return 'processing'
  return 'default'
}

function routerStatus(item) {
  if (item.last_login_error) return '异常'
  if (item.last_login_at) return '在线'
  return '未知'
}

function routerNameById(routerId) {
  const router = state.routers.find((item) => item.id === routerId)
  if (!router) return '-'
  return `${router.name} / ${router.router_type}`
}

function mappingPortValue() {
  return ui.editingId ? mappingForm.external_port : mappingForm.preferred_external_port
}

function setMappingPortValue(value) {
  if (ui.editingId) {
    mappingForm.external_port = value
  } else {
    mappingForm.preferred_external_port = value
  }
}

function resetForms() {
  Object.assign(routerForm, {
    name: '',
    router_type: 'level1',
    base_url: '',
    username: 'admin',
    password: '',
    enabled: true,
    remark: '',
  })
  Object.assign(accelerateForm, {
    ikuai_router_id: routerOptions.value[0]?.id,
    name: '',
    line_field: '',
    display_address: '',
    port_range_start: 20000,
    port_range_end: 60000,
    enabled: true,
    default_visible: true,
    remark: '',
  })
  Object.assign(nodeForm, {
    name: '',
    host_ip: '',
    enabled: true,
    remark: '',
  })
  Object.assign(instanceForm, {
    node_id: nodeOptions.value[0]?.id,
    name: '',
    natip: '',
    enabled: true,
    remark: '',
  })
  Object.assign(serviceForm, {
    instance_id: instanceOptions.value[0]?.id,
    name: '',
    protocol: 'tcp',
    internal_port: undefined,
    host_mapped_port: undefined,
    enabled: true,
    remark: '',
  })
  Object.assign(mappingForm, {
    service_record_id: serviceOptions.value[0]?.id,
    accelerate_ip_id: accelerateOptions.value[0]?.id,
    protocol: 'tcp',
    preferred_external_port: undefined,
    external_port: undefined,
  })
  ui.suggestPorts = []
  nodeDrawerLinks.value = []
}

async function openDrawer(type, item) {
  ui.drawerType = type
  ui.editingId = item?.id || null
  resetForms()
  if (!item) {
    ui.drawerOpen = true
    return
  }

  if (type === 'router') Object.assign(routerForm, item)
  if (type === 'accelerate') {
    if (!state.routers.length) {
      try {
        await fetchRouters()
        accelerateForm.ikuai_router_id = routerOptions.value[0]?.id
      } catch (error) {
        setMessage('error', apiError(error))
      }
    }
    if (item) Object.assign(accelerateForm, item)
  }
  if (type === 'node') {
    Object.assign(nodeForm, item)
    try {
      await loadNodeDrawerLinks(item.id)
    } catch (error) {
      setMessage('error', apiError(error))
    }
  }
  if (type === 'instance') Object.assign(instanceForm, item, { node_id: item.node_id })
  if (type === 'service') Object.assign(serviceForm, item, {
    instance_id: item.instance_id,
    internal_port: item.internal_port,
    host_mapped_port: item.host_mapped_port || undefined,
  })
  if (type === 'mapping') Object.assign(mappingForm, {
    service_record_id: item.service_record_id,
    accelerate_ip_id: item.accelerate_ip_id,
    protocol: item.protocol,
    preferred_external_port: item.external_port,
    external_port: item.external_port,
  })

  ui.drawerOpen = true
}

function closeDrawer() {
  ui.drawerOpen = false
  ui.drawerType = ''
  ui.editingId = null
}

async function fetchMe() {
  const response = await api.get('/api/auth/me')
  state.me = extractData(response)
  accountForm.username = state.me.username
}

async function fetchDashboard() {
  state.summary = extractData(await api.get('/api/admin/dashboard'))
}

async function fetchRouters() {
  state.routers = extractData(await api.get('/api/admin/ikuai-routers')).items || []
}

async function fetchAccelerateIPs() {
  state.accelerateIPs = extractData(await api.get('/api/admin/accelerate-ips')).items || []
}

async function fetchNodes() {
  state.nodes = extractData(await api.get('/api/admin/nodes')).items || []
}

async function fetchInstances() {
  state.instances = extractData(await api.get('/api/admin/instances')).items || []
}

async function fetchServices() {
  state.serviceRecords = extractData(await api.get('/api/admin/service-records')).items || []
}

async function fetchMappings() {
  state.portMappings = extractData(await api.get('/api/admin/port-mappings')).items || []
}

async function loadNodeDrawerLinks(nodeId) {
  if (!nodeId) {
    nodeDrawerLinks.value = []
    return
  }
  const response = await api.get(`/api/admin/nodes/${nodeId}/accelerate-ips`)
  nodeDrawerLinks.value = (extractData(response).items || []).map((item) => ({ ...item }))
}

async function fetchXiaoheiConfig() {
  const response = await api.get('/api/admin/integrations/xiaohei-admin')
  const data = extractData(response)
  Object.assign(xiaoheiForm, {
    base_url: data.base_url || '',
    api_key: data.api_key || '',
    timeout_sec: data.timeout_sec || 15,
  })
}

async function loadSection(section) {
  ui.sectionLoading = true
  try {
    if (section === 'dashboard') {
      await Promise.all([fetchDashboard(), fetchRouters(), fetchAccelerateIPs(), fetchNodes(), fetchInstances(), fetchServices(), fetchMappings()])
    } else if (section === 'xiaohei') {
      await fetchXiaoheiConfig()
    } else if (section === 'routers') {
      await fetchRouters()
    } else if (section === 'accelerate-ips') {
      await Promise.all([fetchRouters(), fetchAccelerateIPs()])
    } else if (section === 'nodes') {
      await fetchNodes()
    } else if (section === 'instances') {
      await Promise.all([fetchNodes(), fetchInstances()])
    } else if (section === 'services') {
      await Promise.all([fetchInstances(), fetchServices()])
    } else if (section === 'mappings') {
      await Promise.all([fetchServices(), fetchAccelerateIPs(), fetchMappings(), fetchNodes(), fetchInstances()])
    }
  } catch (error) {
    setMessage('error', apiError(error))
  } finally {
    ui.sectionLoading = false
  }
}

async function submitAccount() {
  try {
    await api.put('/api/admin/account', accountForm)
    message.success('管理员账号已更新')
  } catch (error) {
    setMessage('error', apiError(error))
  }
}

function normalizeAcceleratePayload() {
  if (!accelerateForm.ikuai_router_id) {
    throw new Error('请选择所属 iKuai')
  }
  return {
    ...accelerateForm,
    ikuai_router_id: Number(accelerateForm.ikuai_router_id),
    port_range_start: Number(accelerateForm.port_range_start || 20000),
    port_range_end: Number(accelerateForm.port_range_end || 60000),
  }
}

function normalizeInstancePayload() {
  return {
    ...instanceForm,
    node_id: Number(instanceForm.node_id),
  }
}

function normalizeServicePayload() {
  return {
    ...serviceForm,
    instance_id: Number(serviceForm.instance_id),
    internal_port: Number(serviceForm.internal_port),
    host_mapped_port: serviceForm.host_mapped_port ? Number(serviceForm.host_mapped_port) : null,
  }
}

function normalizeCreateMappingPayload() {
  return {
    service_record_id: Number(mappingForm.service_record_id),
    accelerate_ip_id: Number(mappingForm.accelerate_ip_id),
    protocol: mappingForm.protocol,
    preferred_external_port: mappingForm.preferred_external_port
      ? Number(mappingForm.preferred_external_port)
      : null,
  }
}

function normalizeUpdateMappingPayload() {
  return {
    service_record_id: Number(mappingForm.service_record_id),
    accelerate_ip_id: Number(mappingForm.accelerate_ip_id),
    protocol: mappingForm.protocol,
    external_port: Number(mappingForm.external_port || mappingForm.preferred_external_port),
  }
}

async function submitDrawer() {
  ui.saving = true
  try {
    const configs = {
      router: {
        create: () => api.post('/api/admin/ikuai-routers', routerForm),
        update: () => api.put(`/api/admin/ikuai-routers/${ui.editingId}`, routerForm),
        refresh: fetchRouters,
      },
      accelerate: {
        create: () => api.post('/api/admin/accelerate-ips', normalizeAcceleratePayload()),
        update: () => api.put(`/api/admin/accelerate-ips/${ui.editingId}`, normalizeAcceleratePayload()),
        refresh: async () => Promise.all([fetchRouters(), fetchAccelerateIPs()]),
      },
      node: {
        create: () => api.post('/api/admin/nodes', nodeForm),
        update: () => api.put(`/api/admin/nodes/${ui.editingId}`, nodeForm),
        refresh: fetchNodes,
      },
      instance: {
        create: () => api.post('/api/admin/instances', normalizeInstancePayload()),
        update: () => api.put(`/api/admin/instances/${ui.editingId}`, normalizeInstancePayload()),
        refresh: async () => Promise.all([fetchNodes(), fetchInstances()]),
      },
      service: {
        create: () => api.post('/api/admin/service-records', normalizeServicePayload()),
        update: () => api.put(`/api/admin/service-records/${ui.editingId}`, normalizeServicePayload()),
        refresh: async () => Promise.all([fetchInstances(), fetchServices()]),
      },
      mapping: {
        create: () => api.post('/api/admin/port-mappings', normalizeCreateMappingPayload()),
        update: () => api.put(`/api/admin/port-mappings/${ui.editingId}`, normalizeUpdateMappingPayload()),
        refresh: async () => Promise.all([fetchMappings(), fetchServices(), fetchAccelerateIPs()]),
      },
    }

    const action = configs[ui.drawerType]
    await (ui.editingId ? action.update() : action.create())
    if (ui.drawerType === 'node' && ui.editingId) {
      await api.put(`/api/admin/nodes/${ui.editingId}/accelerate-ips`, {
        items: nodeDrawerLinks.value.map((item) => ({
          accelerate_ip_id: item.accelerate_ip_id,
          enabled: item.enabled,
          visible: item.visible,
        })),
      })
    }
    await action.refresh()
    closeDrawer()
    message.success('保存成功')
  } catch (error) {
    setMessage('error', apiError(error))
  } finally {
    ui.saving = false
  }
}

async function deleteResource(type, id) {
  const endpointMap = {
    router: `/api/admin/ikuai-routers/${id}`,
    accelerate: `/api/admin/accelerate-ips/${id}`,
    node: `/api/admin/nodes/${id}`,
    instance: `/api/admin/instances/${id}`,
    service: `/api/admin/service-records/${id}`,
    mapping: `/api/admin/port-mappings/${id}`,
  }
  Modal.confirm({
    title: '确认删除',
    content: '该操作不可撤销，确认继续？',
    okText: '删除',
    cancelText: '取消',
    async onOk() {
      try {
        await api.delete(endpointMap[type])
        await loadSection(currentSection.value)
        message.success('删除成功')
      } catch (error) {
        setMessage('error', apiError(error))
      }
    },
  })
}

async function testRouter(id) {
  try {
    await api.post(`/api/admin/ikuai-routers/${id}/test-login`)
    await fetchRouters()
    message.success('测试登录成功')
  } catch (error) {
    setMessage('error', apiError(error))
  }
}

async function rebuildAll() {
  try {
    await api.post('/api/admin/port-mappings/rebuild', {})
    await fetchMappings()
    message.success('一键重建已执行')
  } catch (error) {
    setMessage('error', apiError(error))
  }
}

async function syncMappings() {
  try {
    await api.post('/api/admin/port-mappings/sync', {})
    await fetchMappings()
    message.success('同步检测已执行')
  } catch (error) {
    setMessage('error', apiError(error))
  }
}

async function rebuildOne(id) {
  try {
    await api.post(`/api/admin/port-mappings/${id}/rebuild`)
    await fetchMappings()
    message.success('映射已重建')
  } catch (error) {
    setMessage('error', apiError(error))
  }
}

async function suggestPorts() {
  try {
    const params = new URLSearchParams({
      accelerate_ip_id: String(mappingForm.accelerate_ip_id),
      protocol: mappingForm.protocol,
      count: '6',
    })
    if (mappingForm.preferred_external_port) {
      params.set('preferred_external_port', String(mappingForm.preferred_external_port))
    }
    const response = await api.get(`/api/admin/ports/suggest?${params}`)
    ui.suggestPorts = extractData(response).items || []
  } catch (error) {
    setMessage('error', apiError(error))
  }
}

async function copyText(value) {
  await navigator.clipboard.writeText(value)
  message.success('已复制')
}

async function saveXiaoheiConfig() {
  try {
    await api.put('/api/admin/integrations/xiaohei-admin', {
      base_url: xiaoheiForm.base_url,
      api_key: xiaoheiForm.api_key,
      timeout_sec: Number(xiaoheiForm.timeout_sec || 15),
    })
    message.success('配置已保存')
  } catch (error) {
    setMessage('error', apiError(error))
  }
}

async function testXiaoheiConfig() {
  try {
    const response = await api.post('/api/admin/integrations/xiaohei-admin/test')
    ui.xiaoheiTest = extractData(response)
    message.success('测试成功')
  } catch (error) {
    setMessage('error', apiError(error))
  }
}

async function previewXiaoheiSync() {
  try {
    const params = new URLSearchParams({
      limit: String(Number(xiaoheiForm.preview_limit || 20)),
      sync_services: String(Boolean(xiaoheiForm.sync_services)),
    })
    const response = await api.get(`/api/admin/integrations/xiaohei-admin/preview?${params}`)
    const data = extractData(response)
    state.xiaoheiPreview = data.items || []
    state.xiaoheiFailures = data.failures || []
    if (state.xiaoheiFailures.length) {
      message.warning(`预览完成，${state.xiaoheiFailures.length} 台轻舟数据读取失败`)
    } else {
      message.success('预览已更新')
    }
  } catch (error) {
    setMessage('error', apiError(error))
  }
}

async function syncXiaoheiData() {
  try {
    const response = await api.post('/api/admin/integrations/xiaohei-admin/sync', {
      limit: Number(xiaoheiForm.preview_limit || 20),
      sync_services: Boolean(xiaoheiForm.sync_services),
    })
    const data = extractData(response)
    state.xiaoheiPreview = data.items || []
    state.xiaoheiFailures = data.failures || []
    await Promise.all([fetchNodes(), fetchInstances(), fetchServices()])
    if (state.xiaoheiFailures.length) {
      message.warning(`同步完成，检查 ${data.checked} 条，${state.xiaoheiFailures.length} 条失败`)
    } else {
      message.success(`同步完成，检查 ${data.checked} 条数据`)
    }
  } catch (error) {
    setMessage('error', apiError(error))
  }
}

async function syncXiaoheiNodes() {
  ui.xiaoheiSyncing = true
  try {
    const response = await api.post('/api/admin/integrations/xiaohei-admin/sync', {
      sync_services: false,
    })
    const data = extractData(response)
    state.xiaoheiPreview = data.items || []
    state.xiaoheiFailures = data.failures || []
    await Promise.all([fetchNodes(), fetchInstances(), fetchDashboard()])
    if (state.xiaoheiFailures.length) {
      message.warning(`节点同步完成，创建 ${data.node_created || 0}，更新 ${data.node_updated || 0}，${state.xiaoheiFailures.length} 条失败`)
    } else {
      message.success(`节点同步完成，创建 ${data.node_created || 0}，更新 ${data.node_updated || 0}`)
    }
  } catch (error) {
    setMessage('error', apiError(error))
  } finally {
    ui.xiaoheiSyncing = false
  }
}

watch(
  () => route.params.section,
  (value) => loadSection(value || 'dashboard'),
  { immediate: true },
)

onMounted(async () => {
  ui.pageLoading = true
  try {
    await fetchMe()
    await Promise.all([fetchRouters(), fetchAccelerateIPs(), fetchNodes(), fetchInstances(), fetchServices(), fetchMappings()])
    resetForms()
  } catch (error) {
    setMessage('error', apiError(error))
  } finally {
    ui.pageLoading = false
  }
})

const routerColumns = [
  { title: '名称', dataIndex: 'name', key: 'name' },
  { title: '类型', dataIndex: 'router_type', key: 'router_type' },
  { title: '管理地址', dataIndex: 'base_url', key: 'base_url' },
  { title: '状态', key: 'status' },
  { title: '操作', key: 'actions', width: 220 },
]

const accelerateColumns = [
  { title: '名称', dataIndex: 'name', key: 'name' },
  { title: '所属 iKuai', key: 'router' },
  { title: '显示地址', dataIndex: 'display_address', key: 'display_address' },
  { title: '线路字段', dataIndex: 'line_field', key: 'line_field' },
  { title: '端口范围', key: 'port_range' },
  { title: '启用', key: 'enabled' },
  { title: '操作', key: 'actions', width: 160 },
]

const nodeColumns = [
  { title: '节点', dataIndex: 'name', key: 'name' },
  { title: '宿主机 IP', dataIndex: 'host_ip', key: 'host_ip' },
  { title: '启用', key: 'enabled' },
  { title: '操作', key: 'actions', width: 200 },
]

const instanceColumns = [
  { title: '实例', dataIndex: 'name', key: 'name' },
  { title: '所属节点', key: 'node' },
  { title: 'natip', dataIndex: 'natip', key: 'natip' },
  { title: '操作', key: 'actions', width: 160 },
]

const serviceColumns = [
  { title: '服务', dataIndex: 'name', key: 'name' },
  { title: '所属实例', key: 'instance' },
  { title: '协议', dataIndex: 'protocol', key: 'protocol' },
  { title: '端口', key: 'ports' },
  { title: '操作', key: 'actions', width: 160 },
]

const mappingColumns = [
  { title: '服务', key: 'service' },
  { title: '线路', key: 'line' },
  { title: '访问地址', key: 'address' },
  { title: '状态', key: 'status' },
  { title: '操作', key: 'actions', width: 220 },
]

const xiaoheiColumns = [
  { title: '小黑 VPS ID', dataIndex: 'xiaohei_vps_id', key: 'xiaohei_vps_id' },
  { title: '实例', dataIndex: 'host_name', key: 'host_name' },
  { title: '节点', dataIndex: 'node_name', key: 'node_name' },
  { title: 'natip', dataIndex: 'natip', key: 'natip' },
  { title: '端口数', dataIndex: 'port_mapping_count', key: 'port_mapping_count' },
]

function nodeNameById(nodeId) {
  return state.nodes.find((item) => item.id === nodeId)?.name || '-'
}

function instanceNameById(instanceId) {
  return state.instances.find((item) => item.id === instanceId)?.name || '-'
}

function serviceNameById(serviceRecordId) {
  return state.serviceRecords.find((item) => item.id === serviceRecordId)?.name || '-'
}

function accelerateNameById(accelerateIpId) {
  return state.accelerateIPs.find((item) => item.id === accelerateIpId)?.name || '-'
}
</script>

<template>
  <Layout class="admin-shell">
    <Sider :width="244" :breakpoint="'lg'" :collapsed-width="0">
      <div style="padding: 18px 16px; color: #fff; border-bottom: 1px solid rgba(255,255,255,0.08)">
        <div style="font-size: 18px; font-weight: 700">ikuaipasser</div>
        <div style="margin-top: 4px; color: rgba(255,255,255,0.72); font-size: 12px">Ant Design 管理后台</div>
      </div>
      <Menu
        theme="dark"
        mode="inline"
        :selected-keys="[currentSection]"
        :items="menuItems"
        @click="({ key }) => routeTo(key)"
      />
    </Sider>

    <Layout class="app-shell">
      <Header class="admin-header">
        <div class="admin-header-title">
          <strong>{{ sectionMeta.find((item) => item.key === currentSection)?.label || '管理后台' }}</strong>
          <span>管理员入口已固定挂载到 /admin，用户入口独立在 /</span>
        </div>
        <Space>
          <Tag color="blue">{{ state.me.username }}</Tag>
          <Button @click="logout">
            <template #icon><DisconnectOutlined /></template>
            退出登录
          </Button>
        </Space>
      </Header>

      <Content class="admin-content">
        <Alert v-if="ui.errorText" type="error" show-icon :message="ui.errorText" style="margin-bottom: 16px" />
        <Alert v-else-if="ui.successText" type="success" show-icon :message="ui.successText" style="margin-bottom: 16px" />

        <Spin :spinning="ui.pageLoading || ui.sectionLoading">
          <template v-if="currentSection === 'dashboard'">
            <div class="dashboard-page">
              <div class="dashboard-metrics">
                <div
                  v-for="item in dashboardMetrics"
                  :key="item.label"
                  class="metric-card"
                  :class="`metric-${item.tone}`"
                >
                  <div class="metric-icon"><component :is="item.icon" /></div>
                  <div class="metric-main">
                    <span>{{ item.label }}</span>
                    <strong>{{ item.value }}</strong>
                    <small>{{ item.detail }}</small>
                  </div>
                </div>
              </div>

              <div class="dashboard-panels">
                <section class="dashboard-panel status-panel">
                  <div class="panel-head">
                    <div>
                      <h2>运行概览</h2>
                      <p>端口范围按加速 IP 单独配置</p>
                    </div>
                    <Button @click="loadSection('dashboard')">
                      <template #icon><ReloadOutlined /></template>
                      刷新
                    </Button>
                  </div>
                  <div class="status-rows">
                    <div class="status-row">
                      <span>iKuai 登录</span>
                      <div class="status-tags">
                        <Tag color="success">在线 {{ routerHealth.online }}</Tag>
                        <Tag color="error">异常 {{ routerHealth.failed }}</Tag>
                        <Tag>未知 {{ routerHealth.unknown }}</Tag>
                      </div>
                    </div>
                    <div class="status-row">
                      <span>映射状态</span>
                      <div class="status-tags">
                        <Tag color="success">active {{ mappingHealth.active }}</Tag>
                        <Tag :color="mappingHealth.problem ? 'error' : 'default'">异常 {{ mappingHealth.problem }}</Tag>
                      </div>
                    </div>
                    <div class="status-row">
                      <span>数据对象</span>
                      <div class="status-tags">
                        <Tag>节点 {{ state.summary.nodes || 0 }}</Tag>
                        <Tag>实例 {{ state.summary.instances || 0 }}</Tag>
                        <Tag>服务 {{ state.summary.service_records || 0 }}</Tag>
                      </div>
                    </div>
                  </div>
                </section>

                <section class="dashboard-panel account-panel">
                  <div class="panel-head">
                    <div>
                      <h2>管理员账号</h2>
                      <p>{{ state.me.username }}</p>
                    </div>
                  </div>
                  <Form :model="accountForm" layout="vertical" @finish="submitAccount">
                    <div class="account-form-grid">
                      <Form.Item label="用户名" name="username">
                        <Input v-model:value="accountForm.username" />
                      </Form.Item>
                      <Form.Item label="新密码" name="password">
                        <Input.Password v-model:value="accountForm.password" />
                      </Form.Item>
                    </div>
                    <Button type="primary" html-type="submit">保存账号</Button>
                  </Form>
                </section>
              </div>
            </div>
          </template>

          <template v-if="currentSection === 'xiaohei'">
            <Card class="section-card">
              <div class="section-toolbar">
                <div class="section-toolbar-left">
                  <h2>小黑FS 管理后台对接</h2>
                  <p>通过管理后台 API key 找到 goods type 绑定的 lightboat 实例，再继续读取 hostinfo.ip 作为 natip。</p>
                </div>
                <div class="toolbar-actions">
                  <Button type="primary" @click="saveXiaoheiConfig">保存配置</Button>
                  <Button @click="testXiaoheiConfig">测试连接</Button>
                </div>
              </div>

              <Form layout="vertical">
                <div class="compact-form-grid">
                  <Form.Item label="管理后台地址"><Input v-model:value="xiaoheiForm.base_url" placeholder="https://panel.example.com" /></Form.Item>
                  <Form.Item label="管理后台 API Key"><Input.Password v-model:value="xiaoheiForm.api_key" /></Form.Item>
                  <Form.Item label="超时秒数"><InputNumber v-model:value="xiaoheiForm.timeout_sec" :min="1" :max="120" style="width: 100%" /></Form.Item>
                </div>
                <div class="compact-form-grid">
                  <Form.Item label="预览数量"><InputNumber v-model:value="xiaoheiForm.preview_limit" :min="1" :max="500" style="width: 100%" /></Form.Item>
                  <Form.Item label="同步轻舟现有端口到服务记录">
                    <Switch v-model:checked="xiaoheiForm.sync_services" />
                  </Form.Item>
                </div>
              </Form>

              <Space wrap>
                <Button @click="previewXiaoheiSync">
                  <template #icon><ReloadOutlined /></template>
                  读取预览
                </Button>
                <Button type="primary" @click="syncXiaoheiData">
                  <template #icon><LinkOutlined /></template>
                  同步到本地
                </Button>
              </Space>

              <Descriptions v-if="ui.xiaoheiTest" bordered size="small" style="margin-top: 16px">
                <Descriptions.Item label="VPS 总数">{{ ui.xiaoheiTest.vps_total || 0 }}</Descriptions.Item>
                <Descriptions.Item label="商品类型">{{ ui.xiaoheiTest.goods_type_count || 0 }}</Descriptions.Item>
                <Descriptions.Item label="样本条数">{{ ui.xiaoheiTest.vps_sample_count || 0 }}</Descriptions.Item>
              </Descriptions>
            </Card>

            <Card class="section-card" title="预览结果">
              <Alert
                v-if="state.xiaoheiFailures.length"
                type="warning"
                show-icon
                style="margin-bottom: 16px"
                :message="`${state.xiaoheiFailures.length} 台 VPS 未能从轻舟读取 hostinfo 或端口列表`"
              />
              <List
                v-if="state.xiaoheiFailures.length"
                class="integration-failure-list"
                size="small"
                :data-source="state.xiaoheiFailures"
              >
                <template #renderItem="{ item }">
                  <List.Item>
                    <a-typography-text strong>VPS {{ item.xiaohei_vps_id }}</a-typography-text>
                    <a-typography-text type="secondary">{{ item.reason }}</a-typography-text>
                  </List.Item>
                </template>
              </List>
              <Table :columns="xiaoheiColumns" :data-source="state.xiaoheiPreview" row-key="xiaohei_vps_id" :pagination="false" :scroll="{ x: 980 }">
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'natip'">
                    <a-typography-text class="user-address">{{ record.natip || '未解析到' }}</a-typography-text>
                  </template>
                </template>
              </Table>
              <Empty v-if="!state.xiaoheiPreview.length" description="先读取预览，确认 natip 是否解析正确" />
            </Card>
          </template>

          <template v-if="currentSection === 'routers'">
            <Card class="section-card">
              <div class="section-toolbar">
                <div class="section-toolbar-left">
                  <h2>iKuai 管理</h2>
                  <p>管理本地 iKuai 路由配置，端口映射下发直接走这里。</p>
                </div>
                <Button type="primary" @click="openDrawer('router')">新增 iKuai</Button>
              </div>
              <Table :columns="routerColumns" :data-source="state.routers" row-key="id" :pagination="false" :scroll="{ x: 980 }">
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'status'">
                    <Tag :color="statusTag(routerStatus(record))">{{ routerStatus(record) }}</Tag>
                  </template>
                  <template v-if="column.key === 'actions'">
                    <Space wrap>
                      <Button size="small" @click="testRouter(record.id)">测试登录</Button>
                      <Button size="small" @click="openDrawer('router', record)">编辑</Button>
                      <Button size="small" danger @click="deleteResource('router', record.id)">删除</Button>
                    </Space>
                  </template>
                </template>
              </Table>
            </Card>
          </template>

          <template v-if="currentSection === 'accelerate-ips'">
            <Card class="section-card">
              <div class="section-toolbar">
                <div class="section-toolbar-left">
                  <h2>加速 IP</h2>
                  <p>显示地址给用户看，线路字段给 iKuai 规则用。</p>
                </div>
                <Button type="primary" @click="openDrawer('accelerate')">新增加速 IP</Button>
              </div>
              <Table :columns="accelerateColumns" :data-source="state.accelerateIPs" row-key="id" :pagination="false" :scroll="{ x: 900 }">
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'router'">
                    <Tag>{{ routerNameById(record.ikuai_router_id) }}</Tag>
                  </template>
                  <template v-if="column.key === 'port_range'">
                    <span>{{ record.port_range_start || 20000 }}-{{ record.port_range_end || 60000 }}</span>
                  </template>
                  <template v-if="column.key === 'enabled'">
                    <Tag :color="record.enabled ? 'success' : 'default'">{{ boolText(record.enabled) }}</Tag>
                  </template>
                  <template v-if="column.key === 'actions'">
                    <Space wrap>
                      <Button size="small" @click="openDrawer('accelerate', record)">编辑</Button>
                      <Button size="small" danger @click="deleteResource('accelerate', record.id)">删除</Button>
                    </Space>
                  </template>
                </template>
              </Table>
            </Card>
          </template>

          <template v-if="currentSection === 'nodes'">
            <Card class="section-card">
              <div class="section-toolbar">
                <div class="section-toolbar-left">
                  <h2>节点</h2>
                  <p>可从小黑FS同步轻舟节点；一级路由场景需要维护宿主机 IP。</p>
                </div>
                <Space wrap>
                  <Button :loading="ui.xiaoheiSyncing" @click="syncXiaoheiNodes">
                    <template #icon><ReloadOutlined /></template>
                    从小黑FS同步
                  </Button>
                  <Button type="primary" @click="openDrawer('node')">新增节点</Button>
                </Space>
              </div>
              <Table :columns="nodeColumns" :data-source="state.nodes" row-key="id" :pagination="false" :scroll="{ x: 780 }">
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'enabled'">
                    <Tag :color="record.enabled ? 'success' : 'default'">{{ boolText(record.enabled) }}</Tag>
                  </template>
                  <template v-if="column.key === 'actions'">
                    <Space wrap>
                      <Button size="small" @click="openDrawer('node', record)">编辑</Button>
                      <Button size="small" danger @click="deleteResource('node', record.id)">删除</Button>
                    </Space>
                  </template>
                </template>
              </Table>
            </Card>
          </template>

          <template v-if="currentSection === 'instances'">
            <Card class="section-card">
              <div class="section-toolbar">
                <div class="section-toolbar-left">
                  <h2>实例</h2>
                  <p>二级路由场景下，natip 必须从这里取，不放在节点里。</p>
                </div>
                <Button type="primary" @click="openDrawer('instance')">新增实例</Button>
              </div>
              <Table :columns="instanceColumns" :data-source="state.instances" row-key="id" :pagination="false" :scroll="{ x: 840 }">
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'node'">{{ nodeNameById(record.node_id) }}</template>
                  <template v-if="column.key === 'actions'">
                    <Space wrap>
                      <Button size="small" @click="openDrawer('instance', record)">编辑</Button>
                      <Button size="small" danger @click="deleteResource('instance', record.id)">删除</Button>
                    </Space>
                  </template>
                </template>
              </Table>
            </Card>
          </template>

          <template v-if="currentSection === 'services'">
            <Card class="section-card">
              <div class="section-toolbar">
                <div class="section-toolbar-left">
                  <h2>服务记录</h2>
                  <p>内部端口给二级路由用，宿主机映射端口给一级路由用。</p>
                </div>
                <Button type="primary" @click="openDrawer('service')">新增服务记录</Button>
              </div>
              <Table :columns="serviceColumns" :data-source="state.serviceRecords" row-key="id" :pagination="false" :scroll="{ x: 860 }">
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'instance'">{{ instanceNameById(record.instance_id) }}</template>
                  <template v-if="column.key === 'ports'">
                    <span>{{ record.internal_port }} / {{ record.host_mapped_port || '-' }}</span>
                  </template>
                  <template v-if="column.key === 'actions'">
                    <Space wrap>
                      <Button size="small" @click="openDrawer('service', record)">编辑</Button>
                      <Button size="small" danger @click="deleteResource('service', record.id)">删除</Button>
                    </Space>
                  </template>
                </template>
              </Table>
            </Card>
          </template>

          <template v-if="currentSection === 'mappings'">
            <Card class="section-card">
              <div class="section-toolbar">
                <div class="section-toolbar-left">
                  <h2>端口映射</h2>
                  <p>这里展示最终给用户看的访问地址，同时支持同步、重建和删除。</p>
                </div>
                <Space wrap>
                  <Button type="primary" @click="openDrawer('mapping')">新增映射</Button>
                  <Button @click="rebuildAll">一键重建</Button>
                  <Button @click="syncMappings">同步检测</Button>
                </Space>
              </div>
              <Table :columns="mappingColumns" :data-source="state.portMappings" row-key="id" :pagination="false" :scroll="{ x: 980 }">
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'service'">{{ serviceNameById(record.service_record_id) }}</template>
                  <template v-if="column.key === 'line'">{{ accelerateNameById(record.accelerate_ip_id) }}</template>
                  <template v-if="column.key === 'address'">
                    <a-typography-text class="user-address">{{ `${record.display_address}:${record.external_port}` }}</a-typography-text>
                  </template>
                  <template v-if="column.key === 'status'">
                    <Tag :color="statusTag(record.status)">{{ record.status }}</Tag>
                  </template>
                  <template v-if="column.key === 'actions'">
                    <Space wrap>
                      <Button size="small" @click="copyText(`${record.display_address}:${record.external_port}`)">复制</Button>
                      <Button size="small" @click="rebuildOne(record.id)">重建</Button>
                      <Button size="small" @click="openDrawer('mapping', record)">编辑</Button>
                      <Button size="small" danger @click="deleteResource('mapping', record.id)">删除</Button>
                    </Space>
                  </template>
                </template>
              </Table>
            </Card>
          </template>
        </Spin>
      </Content>
    </Layout>

    <Drawer :open="ui.drawerOpen" :title="drawerTitle" :width="620" @close="closeDrawer">
      <Form layout="vertical">
        <template v-if="ui.drawerType === 'router'">
          <div class="compact-form-grid two">
            <Form.Item label="名称"><Input v-model:value="routerForm.name" /></Form.Item>
            <Form.Item label="类型">
              <Select v-model:value="routerForm.router_type" :options="[{ label: '一级路由', value: 'level1' }, { label: '二级路由', value: 'level2' }]" />
            </Form.Item>
          </div>
          <Form.Item label="管理地址"><Input v-model:value="routerForm.base_url" /></Form.Item>
          <div class="compact-form-grid two">
            <Form.Item label="用户名"><Input v-model:value="routerForm.username" /></Form.Item>
            <Form.Item label="密码"><Input.Password v-model:value="routerForm.password" /></Form.Item>
          </div>
          <Form.Item label="备注"><Input v-model:value="routerForm.remark" /></Form.Item>
          <Form.Item label="启用"><Switch v-model:checked="routerForm.enabled" /></Form.Item>
        </template>

        <template v-if="ui.drawerType === 'accelerate'">
          <Alert
            v-if="!state.routers.length"
            type="warning"
            show-icon
            message="请先创建 iKuai 路由，再配置加速 IP"
            style="margin-bottom: 16px"
          />
          <Form.Item label="所属 iKuai" required>
            <Select
              v-model:value="accelerateForm.ikuai_router_id"
              :options="routerSelectOptions"
              placeholder="选择这个加速 IP 归属的 iKuai"
            />
          </Form.Item>
          <div class="compact-form-grid two">
            <Form.Item label="名称"><Input v-model:value="accelerateForm.name" /></Form.Item>
            <Form.Item label="目的线路字段"><Input v-model:value="accelerateForm.line_field" placeholder="wan1" /></Form.Item>
          </div>
          <Form.Item label="显示地址"><Input v-model:value="accelerateForm.display_address" placeholder="speed.example.com" /></Form.Item>
          <div class="compact-form-grid two">
            <Form.Item label="端口范围起始">
              <InputNumber v-model:value="accelerateForm.port_range_start" :min="1" :max="65535" :precision="0" style="width: 100%" />
            </Form.Item>
            <Form.Item label="端口范围结束">
              <InputNumber v-model:value="accelerateForm.port_range_end" :min="1" :max="65535" :precision="0" style="width: 100%" />
            </Form.Item>
          </div>
          <Form.Item label="备注"><Input v-model:value="accelerateForm.remark" /></Form.Item>
          <Space>
            <span>启用</span><Switch v-model:checked="accelerateForm.enabled" />
            <span>默认可见</span><Switch v-model:checked="accelerateForm.default_visible" />
          </Space>
        </template>

        <template v-if="ui.drawerType === 'node'">
          <Form.Item label="节点名称"><Input v-model:value="nodeForm.name" /></Form.Item>
          <Form.Item label="宿主机 IP"><Input v-model:value="nodeForm.host_ip" placeholder="二级路由节点可为空" /></Form.Item>
          <Form.Item label="备注"><Input v-model:value="nodeForm.remark" /></Form.Item>
          <Form.Item label="启用"><Switch v-model:checked="nodeForm.enabled" /></Form.Item>
          <Divider />
          <div class="drawer-subsection">
            <div class="drawer-subsection-head">
              <h3>加速 IP</h3>
              <span>配置这个节点启用哪些加速地址，以及是否展示给用户。</span>
            </div>
            <Alert
              v-if="!ui.editingId"
              type="info"
              show-icon
              message="新增节点保存后即可配置加速 IP"
            />
            <List
              v-else-if="nodeDrawerLinks.length"
              class="node-accelerate-editor"
              :data-source="nodeDrawerLinks"
              bordered
            >
              <template #renderItem="{ item }">
                <List.Item>
                  <div class="node-accelerate-row">
                    <div class="node-accelerate-main">
                      <a-typography-text strong>{{ item.name }}</a-typography-text>
                      <span>{{ item.display_address }} / {{ item.line_field }}</span>
                    </div>
                    <div class="node-accelerate-actions">
                      <Space>
                        <span>启用</span>
                        <Switch v-model:checked="item.enabled" size="small" />
                      </Space>
                      <Space>
                        <span>可见</span>
                        <Switch v-model:checked="item.visible" size="small" :disabled="!item.enabled" />
                      </Space>
                    </div>
                  </div>
                </List.Item>
              </template>
            </List>
            <Empty v-else description="暂无可配置的加速 IP" />
          </div>
        </template>

        <template v-if="ui.drawerType === 'instance'">
          <Form.Item label="所属节点"><Select v-model:value="instanceForm.node_id" :options="nodeOptions.map((item) => ({ label: item.name, value: item.id }))" /></Form.Item>
          <Form.Item label="实例名称"><Input v-model:value="instanceForm.name" /></Form.Item>
          <Form.Item label="natip"><Input v-model:value="instanceForm.natip" /></Form.Item>
          <Form.Item label="备注"><Input v-model:value="instanceForm.remark" /></Form.Item>
          <Form.Item label="启用"><Switch v-model:checked="instanceForm.enabled" /></Form.Item>
        </template>

        <template v-if="ui.drawerType === 'service'">
          <Form.Item label="所属实例"><Select v-model:value="serviceForm.instance_id" :options="instanceOptions.map((item) => ({ label: item.name, value: item.id }))" /></Form.Item>
          <Form.Item label="服务名称"><Input v-model:value="serviceForm.name" /></Form.Item>
          <div class="compact-form-grid two">
            <Form.Item label="协议"><Select v-model:value="serviceForm.protocol" :options="[{ label: 'tcp', value: 'tcp' }, { label: 'udp', value: 'udp' }, { label: 'tcp_udp', value: 'tcp_udp' }]" /></Form.Item>
            <Form.Item label="内网端口"><InputNumber v-model:value="serviceForm.internal_port" :min="1" :max="65535" style="width: 100%" /></Form.Item>
          </div>
          <Form.Item label="宿主机映射端口"><InputNumber v-model:value="serviceForm.host_mapped_port" :min="1" :max="65535" style="width: 100%" /></Form.Item>
          <Form.Item label="备注"><Input v-model:value="serviceForm.remark" /></Form.Item>
          <Form.Item label="启用"><Switch v-model:checked="serviceForm.enabled" /></Form.Item>
        </template>

        <template v-if="ui.drawerType === 'mapping'">
          <Form.Item label="服务记录"><Select v-model:value="mappingForm.service_record_id" :options="serviceOptions.map((item) => ({ label: item.name, value: item.id }))" /></Form.Item>
          <Form.Item label="加速 IP"><Select v-model:value="mappingForm.accelerate_ip_id" :options="accelerateOptions.map((item) => ({ label: item.name, value: item.id }))" /></Form.Item>
          <div class="compact-form-grid two">
            <Form.Item label="协议"><Select v-model:value="mappingForm.protocol" :options="[{ label: 'tcp', value: 'tcp' }, { label: 'udp', value: 'udp' }, { label: 'tcp_udp', value: 'tcp_udp' }]" /></Form.Item>
            <Form.Item :label="ui.editingId ? '公网端口' : '期望公网端口'">
                <InputNumber :value="mappingPortValue()" :min="1" :max="65535" style="width: 100%" @update:value="setMappingPortValue" />
            </Form.Item>
          </div>
          <Space wrap>
            <Button @click="suggestPorts">推荐端口</Button>
            <Tag v-for="port in ui.suggestPorts" :key="port" color="blue" @click="mappingForm.preferred_external_port = port">{{ port }}</Tag>
          </Space>
        </template>
      </Form>

      <Divider />
      <Space>
        <Button @click="closeDrawer">取消</Button>
        <Button type="primary" :loading="ui.saving" @click="submitDrawer">保存</Button>
      </Space>
    </Drawer>
  </Layout>
</template>
