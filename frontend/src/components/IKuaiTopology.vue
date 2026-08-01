<script setup>
import { computed } from 'vue'
import {
  GlobalOutlined,
  LinkOutlined,
  PlusOutlined,
  SettingOutlined,
} from '@ant-design/icons-vue'
import { Button, Empty, Tag } from 'ant-design-vue'

const props = defineProps({
  routers: { type: Array, default: () => [] },
  accelerateIps: { type: Array, default: () => [] },
  focus: { type: String, default: 'routers' },
})

const emit = defineEmits([
  'add-accelerate',
  'test-router',
  'edit-router',
  'delete-router',
  'edit-accelerate',
  'delete-accelerate',
])

const groups = computed(() => props.routers.map((router) => ({
  router,
  accelerateIPs: props.accelerateIps.filter((item) => item.ikuai_router_id === router.id),
})))

const knownRouterIDs = computed(() => new Set(props.routers.map((router) => router.id)))
const orphanAccelerateIPs = computed(() => props.accelerateIps.filter(
  (item) => !knownRouterIDs.value.has(item.ikuai_router_id),
))
const onlineRouterCount = computed(() => props.routers.filter((router) => routerState(router).key === 'online').length)
const enabledAccelerateCount = computed(() => props.accelerateIps.filter((item) => item.enabled).length)

function routerState(router) {
  if (!router.enabled) return { key: 'disabled', label: '已停用', color: 'default' }
  if (router.last_login_error) return { key: 'error', label: '登录异常', color: 'error' }
  if (router.last_login_at) return { key: 'online', label: '在线', color: 'success' }
  return { key: 'unknown', label: '未检测', color: 'default' }
}

function routerTypeLabel(type) {
  return type === 'level2' ? '二级路由' : '一级路由'
}

function portRange(item) {
  return `${item.port_range_start || 20000}–${item.port_range_end || 60000}`
}
</script>

<template>
  <div class="it" :class="`it--focus-${focus}`">
    <div class="it-summary">
      <div class="it-summary-title">
        <span>INFRASTRUCTURE TOPOLOGY</span>
        <strong>路由与加速出口关系</strong>
      </div>
      <div class="it-summary-metrics">
        <div><strong>{{ routers.length }}</strong><span>iKuai</span></div>
        <div><strong>{{ onlineRouterCount }}</strong><span>在线</span></div>
        <div><strong>{{ accelerateIps.length }}</strong><span>加速 IP</span></div>
        <div><strong>{{ enabledAccelerateCount }}</strong><span>已启用</span></div>
      </div>
    </div>

    <div v-if="groups.length" class="it-canvas">
      <article v-for="group in groups" :key="group.router.id" class="it-lane">
        <section
          class="it-router-node"
          :class="{
            'is-error': routerState(group.router).key === 'error',
            'is-disabled': routerState(group.router).key === 'disabled',
          }"
        >
          <div class="it-node-head">
            <span class="it-node-icon"><SettingOutlined /></span>
            <div class="it-node-title">
              <small>IKUAI ROUTER</small>
              <strong>{{ group.router.name }}</strong>
            </div>
            <Tag :color="routerState(group.router).color">{{ routerState(group.router).label }}</Tag>
          </div>

          <dl class="it-router-meta">
            <div>
              <dt>路由层级</dt>
              <dd>{{ routerTypeLabel(group.router.router_type) }}</dd>
            </div>
            <div>
              <dt>管理地址</dt>
              <dd :title="group.router.base_url">{{ group.router.base_url }}</dd>
            </div>
          </dl>

          <div v-if="group.router.last_login_error" class="it-router-error" :title="group.router.last_login_error">
            {{ group.router.last_login_error }}
          </div>

          <div class="it-node-footer">
            <span><GlobalOutlined /> {{ group.accelerateIPs.length }} 个出口</span>
            <div class="it-actions">
              <Button type="text" size="small" @click="emit('test-router', group.router.id)">测试</Button>
              <Button type="text" size="small" @click="emit('edit-router', group.router)">编辑</Button>
              <Button type="text" size="small" danger @click="emit('delete-router', group.router.id)">删除</Button>
            </div>
          </div>
        </section>

        <div class="it-bridge" aria-hidden="true"><i /></div>

        <section class="it-accelerate-stack">
          <article v-for="item in group.accelerateIPs" :key="item.id" class="it-accelerate-node" :class="{ 'is-disabled': !item.enabled }">
            <div class="it-accelerate-main">
              <div class="it-node-head">
                <span class="it-node-icon it-node-icon--ip"><GlobalOutlined /></span>
                <div class="it-node-title">
                  <small>ACCELERATE IP</small>
                  <strong>{{ item.name }}</strong>
                </div>
                <span class="it-state-dot" :class="{ 'is-on': item.enabled }" :title="item.enabled ? '已启用' : '已停用'" />
              </div>

              <div class="it-address"><LinkOutlined /> {{ item.display_address }}</div>

              <dl class="it-ip-meta">
                <div><dt>线路字段</dt><dd><code>{{ item.line_field }}</code></dd></div>
                <div><dt>端口池</dt><dd>{{ portRange(item) }}</dd></div>
              </dl>

              <div class="it-ip-flags">
                <Tag v-if="item.default_visible">默认可见</Tag>
                <Tag :color="item.enabled ? 'success' : 'default'">{{ item.enabled ? '启用' : '停用' }}</Tag>
              </div>
            </div>
            <div class="it-ip-actions">
              <Button type="text" size="small" @click="emit('edit-accelerate', item)">编辑</Button>
              <Button type="text" size="small" danger @click="emit('delete-accelerate', item.id)">删除</Button>
            </div>
          </article>

          <button v-if="!group.accelerateIPs.length" class="it-empty-child" @click="emit('add-accelerate', group.router.id)">
            <PlusOutlined />
            <span>这个路由还没有加速 IP</span>
            <small>点击添加出口</small>
          </button>
          <button v-else class="it-add-child" @click="emit('add-accelerate', group.router.id)">
            <PlusOutlined /> 添加加速 IP
          </button>
        </section>
      </article>

      <article v-if="orphanAccelerateIPs.length" class="it-lane it-lane--orphan">
        <section class="it-router-node is-error">
          <div class="it-node-head">
            <span class="it-node-icon"><SettingOutlined /></span>
            <div class="it-node-title"><small>UNASSIGNED</small><strong>未找到所属路由</strong></div>
            <Tag color="error">需处理</Tag>
          </div>
          <p class="it-orphan-help">以下出口引用了不存在的 iKuai，请重新选择所属路由。</p>
        </section>
        <div class="it-bridge" aria-hidden="true"><i /></div>
        <section class="it-accelerate-stack">
          <article v-for="item in orphanAccelerateIPs" :key="item.id" class="it-accelerate-node is-error">
            <div class="it-accelerate-main">
              <div class="it-node-title"><small>ACCELERATE IP</small><strong>{{ item.name }}</strong></div>
              <div class="it-address">{{ item.display_address }}</div>
            </div>
            <div class="it-ip-actions">
              <Button type="text" size="small" @click="emit('edit-accelerate', item)">重新绑定</Button>
            </div>
          </article>
        </section>
      </article>
    </div>

    <Empty v-else description="还没有 iKuai 路由，先新增一个路由后再配置加速 IP" class="it-empty" />
  </div>
</template>

<style scoped>
.it {
  --it-bg: #f7f7f8;
  --it-panel: #fff;
  --it-line: #dedede;
  --it-line-strong: #b9b9b9;
  --it-text: #0d0d0d;
  --it-muted: #6b6b6b;
  --it-soft: #ececec;
  color: var(--it-text);
}

[data-theme='dark'] .it {
  --it-bg: #292929;
  --it-panel: #2f2f2f;
  --it-line: #4a4a4a;
  --it-line-strong: #696969;
  --it-text: #ececec;
  --it-muted: #a3a3a3;
  --it-soft: #3a3a3a;
}

.it-summary {
  min-height: 76px;
  padding: 15px 18px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  background: var(--it-bg);
  border: 1px solid var(--it-line);
  border-radius: 8px;
}

.it-summary-title { display: flex; flex-direction: column; gap: 3px; }
.it-summary-title span { color: var(--it-muted); font-family: Consolas, monospace; font-size: 9px; font-weight: 700; }
.it-summary-title strong { font-size: 15px; }
.it-summary-metrics { display: flex; align-items: center; gap: 26px; }
.it-summary-metrics div { min-width: 48px; display: flex; flex-direction: column; align-items: flex-end; }
.it-summary-metrics strong { font-size: 18px; line-height: 1.1; }
.it-summary-metrics span { color: var(--it-muted); font-size: 10px; }

.it-canvas { margin-top: 14px; display: flex; flex-direction: column; gap: 12px; }
.it-lane {
  padding: 18px;
  display: grid;
  grid-template-columns: minmax(250px, .8fr) 62px minmax(330px, 1.45fr);
  align-items: center;
  background: var(--it-bg);
  border: 1px solid var(--it-line);
  border-radius: 8px;
}

.it-router-node,
.it-accelerate-node {
  min-width: 0;
  background: var(--it-panel);
  border: 1px solid var(--it-line);
  border-radius: 8px;
  box-shadow: 0 1px 2px rgba(0,0,0,.035);
}

.it-router-node { padding: 15px; }
.it-router-node.is-error,
.it-accelerate-node.is-error { border-color: color-mix(in srgb, #d9485f 55%, var(--it-line)); }
.is-disabled { opacity: .62; }
.it-node-head { display: flex; align-items: center; gap: 10px; }
.it-node-icon { width: 34px; height: 34px; display: grid; place-items: center; flex: 0 0 auto; background: var(--it-soft); border-radius: 7px; font-size: 16px; }
.it-node-icon--ip { color: #3f5fc7; background: color-mix(in srgb, #3f5fc7 10%, var(--it-panel)); }
.it-node-title { min-width: 0; display: flex; flex: 1; flex-direction: column; }
.it-node-title small { color: var(--it-muted); font-family: Consolas, monospace; font-size: 8px; font-weight: 700; }
.it-node-title strong { overflow: hidden; font-size: 14px; text-overflow: ellipsis; white-space: nowrap; }

.it-router-meta,
.it-ip-meta { margin: 14px 0 0; display: grid; gap: 12px; }
.it-router-meta { grid-template-columns: .7fr 1.3fr; }
.it-ip-meta { grid-template-columns: 1fr 1fr; }
.it-router-meta div,
.it-ip-meta div { min-width: 0; }
.it-router-meta dt,
.it-ip-meta dt { color: var(--it-muted); font-size: 9px; }
.it-router-meta dd,
.it-ip-meta dd { margin: 2px 0 0; overflow: hidden; font-size: 11px; font-weight: 600; text-overflow: ellipsis; white-space: nowrap; }
.it-ip-meta code { padding: 2px 5px; color: var(--it-text); background: var(--it-soft); border-radius: 4px; }
.it-router-error { margin-top: 10px; overflow: hidden; color: #d9485f; font-size: 10px; text-overflow: ellipsis; white-space: nowrap; }
.it-node-footer { margin-top: 14px; padding-top: 11px; display: flex; align-items: center; justify-content: space-between; gap: 8px; border-top: 1px solid var(--it-line); }
.it-node-footer > span { color: var(--it-muted); font-size: 10px; }
.it-actions { display: flex; align-items: center; }

.it-bridge { position: relative; align-self: stretch; }
.it-bridge::before { content: ''; position: absolute; top: 50%; right: 0; left: 0; border-top: 1px solid var(--it-line-strong); }
.it-bridge i { position: absolute; top: calc(50% - 4px); right: -4px; width: 8px; height: 8px; background: var(--it-panel); border: 2px solid var(--it-line-strong); border-radius: 50%; }

.it-accelerate-stack { position: relative; display: flex; flex-direction: column; gap: 8px; }
.it-accelerate-stack::before { content: ''; position: absolute; top: 28px; bottom: 28px; left: -1px; border-left: 1px solid var(--it-line-strong); }
.it-accelerate-node { position: relative; display: flex; align-items: stretch; }
.it-accelerate-node::before { content: ''; position: absolute; top: 28px; left: -18px; width: 18px; border-top: 1px solid var(--it-line-strong); }
.it-accelerate-main { min-width: 0; padding: 13px 15px; flex: 1; }
.it-state-dot { width: 8px; height: 8px; flex: 0 0 auto; background: #a3a3a3; border-radius: 50%; }
.it-state-dot.is-on { background: #2b8a3e; box-shadow: 0 0 0 3px color-mix(in srgb, #2b8a3e 14%, transparent); }
.it-address { margin-top: 10px; overflow: hidden; color: var(--it-text); font-family: Consolas, monospace; font-size: 12px; font-weight: 700; text-overflow: ellipsis; white-space: nowrap; }
.it-address :deep(.anticon) { margin-right: 4px; color: var(--it-muted); }
.it-ip-flags { margin-top: 11px; display: flex; gap: 4px; }
.it-ip-actions { width: 66px; padding: 9px 5px; display: flex; flex-direction: column; justify-content: center; border-left: 1px solid var(--it-line); }
.it-add-child,
.it-empty-child { color: var(--it-muted); background: transparent; border: 1px dashed var(--it-line-strong); border-radius: 7px; cursor: pointer; }
.it-add-child { min-height: 34px; font-size: 11px; }
.it-empty-child { min-height: 88px; display: grid; place-content: center; justify-items: center; gap: 2px; }
.it-empty-child span { margin-top: 3px; color: var(--it-text); font-size: 11px; font-weight: 700; }
.it-empty-child small { font-size: 9px; }
.it-add-child:hover,
.it-empty-child:hover { color: var(--it-text); background: var(--it-panel); border-color: var(--it-text); }
.it-orphan-help { margin: 12px 0 0; color: var(--it-muted); font-size: 11px; line-height: 1.55; }
.it-empty { padding: 58px 0 42px; }

@media (max-width: 980px) {
  .it-lane { grid-template-columns: 1fr; gap: 12px; }
  .it-bridge { display: none; }
  .it-accelerate-stack { padding-left: 22px; }
  .it-accelerate-stack::before { left: 7px; }
  .it-accelerate-node::before { left: -15px; width: 15px; }
}

@media (max-width: 640px) {
  .it-summary { align-items: flex-start; flex-direction: column; }
  .it-summary-metrics { width: 100%; justify-content: space-between; gap: 8px; }
  .it-summary-metrics div { align-items: flex-start; }
  .it-lane { padding: 10px; }
  .it-router-meta,
  .it-ip-meta { grid-template-columns: 1fr; }
  .it-node-footer { align-items: flex-start; flex-direction: column; }
  .it-ip-actions { width: 58px; }
}
</style>
