<script setup>
import { computed, ref } from 'vue'
import {
  AppstoreOutlined,
  ClusterOutlined,
  DeploymentUnitOutlined,
  LinkOutlined,
  NodeIndexOutlined,
  PlusOutlined,
  SearchOutlined,
} from '@ant-design/icons-vue'
import { Button, Empty, Input, Tag } from 'ant-design-vue'

const props = defineProps({
  nodes: { type: Array, default: () => [] },
  instances: { type: Array, default: () => [] },
  services: { type: Array, default: () => [] },
  mappings: { type: Array, default: () => [] },
  accelerateIps: { type: Array, default: () => [] },
  focus: { type: String, default: 'nodes' },
})

const emit = defineEmits([
  'add-instance', 'edit-node', 'delete-node',
  'add-service', 'edit-instance', 'delete-instance',
  'add-mapping', 'edit-service', 'delete-service',
  'copy-mapping', 'rebuild-mapping', 'edit-mapping', 'delete-mapping',
])

const query = ref('')
const accelerateNames = computed(() => new Map(props.accelerateIps.map((item) => [item.id, item.name])))

const tree = computed(() => props.nodes.map((node) => ({
  node,
  instances: props.instances
    .filter((instance) => instance.node_id === node.id)
    .map((instance) => ({
      instance,
      services: props.services
        .filter((service) => service.instance_id === instance.id)
        .map((service) => ({
          service,
          mappings: props.mappings.filter((mapping) => mapping.service_record_id === service.id),
        })),
    })),
})))

const knownNodeIDs = computed(() => new Set(props.nodes.map((item) => item.id)))
const knownInstanceIDs = computed(() => new Set(props.instances.map((item) => item.id)))
const knownServiceIDs = computed(() => new Set(props.services.map((item) => item.id)))
const orphanCount = computed(() => (
  props.instances.filter((item) => !knownNodeIDs.value.has(item.node_id)).length
  + props.services.filter((item) => !knownInstanceIDs.value.has(item.instance_id)).length
  + props.mappings.filter((item) => !knownServiceIDs.value.has(item.service_record_id)).length
))

const filteredTree = computed(() => {
  const keyword = query.value.trim().toLowerCase()
  if (!keyword) return tree.value
  return tree.value.filter((branch) => branchSearchText(branch).includes(keyword))
})

function branchSearchText(branch) {
  const values = [branch.node.name, branch.node.host_ip, branch.node.remark]
  for (const instanceBranch of branch.instances) {
    values.push(instanceBranch.instance.name, instanceBranch.instance.natip, instanceBranch.instance.remark)
    for (const serviceBranch of instanceBranch.services) {
      values.push(serviceBranch.service.name, serviceBranch.service.protocol, serviceBranch.service.remark)
      for (const mapping of serviceBranch.mappings) {
        values.push(
          mapping.display_address,
          mapping.external_port,
          mapping.target_ip,
          mapping.target_port,
          mapping.status,
          accelerateNames.value.get(mapping.accelerate_ip_id),
        )
      }
    }
  }
  return values.filter(Boolean).join(' ').toLowerCase()
}

function mappingAddress(mapping) {
  return `${mapping.display_address || '-'}:${mapping.external_port || '-'}`
}

function mappingStatus(mapping) {
  if (mapping.status === 'active') return { label: '正常', color: 'success' }
  if (mapping.status === 'pending') return { label: '创建中', color: 'processing' }
  if (mapping.status === 'out_of_sync') return { label: '不同步', color: 'warning' }
  return { label: mapping.status || '异常', color: 'error' }
}

function servicePorts(service) {
  return service.host_mapped_port
    ? `${service.internal_port} / ${service.host_mapped_port}`
    : String(service.internal_port || '-')
}
</script>

<template>
  <div class="rt">
    <div class="rt-overview">
      <div class="rt-overview-title">
        <span>RESOURCE RELATIONSHIP</span>
        <strong>节点到公网入口链路</strong>
      </div>
      <Input v-model:value="query" allow-clear class="rt-search" placeholder="搜索节点、实例、服务或访问地址">
        <template #prefix><SearchOutlined /></template>
      </Input>
      <div class="rt-counts">
        <span><strong>{{ nodes.length }}</strong> 节点</span>
        <span><strong>{{ instances.length }}</strong> 实例</span>
        <span><strong>{{ services.length }}</strong> 服务</span>
        <span><strong>{{ mappings.length }}</strong> 映射</span>
      </div>
    </div>

    <div v-if="orphanCount" class="rt-warning">
      有 {{ orphanCount }} 条记录的上级关系已断开，请切换列表模式修正关联。
    </div>

    <div v-if="filteredTree.length" class="rt-canvas">
      <section v-for="nodeBranch in filteredTree" :key="nodeBranch.node.id" class="rt-node-lane">
        <article class="rt-card rt-node-card" :class="{ 'is-focus': focus === 'nodes', 'is-disabled': !nodeBranch.node.enabled }">
          <div class="rt-card-head">
            <span class="rt-icon"><NodeIndexOutlined /></span>
            <div><small>NODE</small><strong>{{ nodeBranch.node.name }}</strong></div>
            <i :class="{ 'is-on': nodeBranch.node.enabled }" />
          </div>
          <dl><div><dt>宿主机 IP</dt><dd>{{ nodeBranch.node.host_ip || '未设置' }}</dd></div></dl>
          <div class="rt-card-footer">
            <span>{{ nodeBranch.instances.length }} 个实例</span>
            <div>
              <Button type="text" size="small" title="添加实例" aria-label="添加实例" @click="emit('add-instance', nodeBranch.node.id)"><PlusOutlined /></Button>
              <Button type="text" size="small" @click="emit('edit-node', nodeBranch.node)">编辑</Button>
              <Button type="text" size="small" danger @click="emit('delete-node', nodeBranch.node.id)">删除</Button>
            </div>
          </div>
        </article>

        <div class="rt-link" aria-hidden="true" />

        <div class="rt-stack rt-instance-stack">
          <section v-for="instanceBranch in nodeBranch.instances" :key="instanceBranch.instance.id" class="rt-branch rt-instance-branch">
            <article class="rt-card rt-instance-card" :class="{ 'is-focus': focus === 'instances', 'is-disabled': !instanceBranch.instance.enabled }">
              <div class="rt-card-head">
                <span class="rt-icon rt-icon--instance"><ClusterOutlined /></span>
                <div><small>INSTANCE</small><strong>{{ instanceBranch.instance.name }}</strong></div>
                <i :class="{ 'is-on': instanceBranch.instance.enabled }" />
              </div>
              <dl><div><dt>natip</dt><dd>{{ instanceBranch.instance.natip || '未解析' }}</dd></div></dl>
              <div class="rt-card-footer">
                <span>{{ instanceBranch.services.length }} 个服务</span>
                <div>
                  <Button type="text" size="small" title="添加服务" aria-label="添加服务" @click="emit('add-service', instanceBranch.instance.id)"><PlusOutlined /></Button>
                  <Button type="text" size="small" @click="emit('edit-instance', instanceBranch.instance)">编辑</Button>
                  <Button type="text" size="small" danger @click="emit('delete-instance', instanceBranch.instance.id)">删除</Button>
                </div>
              </div>
            </article>

            <div class="rt-link" aria-hidden="true" />

            <div class="rt-stack rt-service-stack">
              <section v-for="serviceBranch in instanceBranch.services" :key="serviceBranch.service.id" class="rt-branch rt-service-branch">
                <article class="rt-card rt-service-card" :class="{ 'is-focus': focus === 'services', 'is-disabled': !serviceBranch.service.enabled }">
                  <div class="rt-card-head">
                    <span class="rt-icon rt-icon--service"><AppstoreOutlined /></span>
                    <div><small>SERVICE</small><strong>{{ serviceBranch.service.name }}</strong></div>
                    <Tag>{{ serviceBranch.service.protocol }}</Tag>
                  </div>
                  <dl>
                    <div><dt>内部 / 宿主端口</dt><dd>{{ servicePorts(serviceBranch.service) }}</dd></div>
                  </dl>
                  <div class="rt-card-footer">
                    <span>{{ serviceBranch.mappings.length }} 个入口</span>
                    <div>
                      <Button type="text" size="small" title="添加端口映射" aria-label="添加端口映射" @click="emit('add-mapping', serviceBranch.service)"><PlusOutlined /></Button>
                      <Button type="text" size="small" @click="emit('edit-service', serviceBranch.service)">编辑</Button>
                      <Button type="text" size="small" danger @click="emit('delete-service', serviceBranch.service.id)">删除</Button>
                    </div>
                  </div>
                </article>

                <div class="rt-link" aria-hidden="true" />

                <div class="rt-stack rt-mapping-stack">
                  <article
                    v-for="mapping in serviceBranch.mappings"
                    :key="mapping.id"
                    class="rt-card rt-mapping-card rt-branch"
                    :class="{ 'is-focus': focus === 'mappings', 'is-error': mapping.status !== 'active' }"
                  >
                    <div class="rt-card-head">
                      <span class="rt-icon rt-icon--mapping"><DeploymentUnitOutlined /></span>
                      <div><small>PORT MAPPING</small><strong>{{ accelerateNames.get(mapping.accelerate_ip_id) || '加速入口' }}</strong></div>
                      <Tag :color="mappingStatus(mapping).color">{{ mappingStatus(mapping).label }}</Tag>
                    </div>
                    <button class="rt-address" title="复制访问地址" @click="emit('copy-mapping', mappingAddress(mapping))">
                      <LinkOutlined /> {{ mappingAddress(mapping) }}
                    </button>
                    <dl class="rt-mapping-meta">
                      <div><dt>目标</dt><dd>{{ mapping.target_ip }}:{{ mapping.target_port }}</dd></div>
                      <div><dt>协议</dt><dd>{{ mapping.protocol }}</dd></div>
                    </dl>
                    <div class="rt-card-footer">
                      <span>#{{ mapping.id }}</span>
                      <div>
                        <Button type="text" size="small" @click="emit('rebuild-mapping', mapping.id)">重建</Button>
                        <Button type="text" size="small" @click="emit('edit-mapping', mapping)">编辑</Button>
                        <Button type="text" size="small" danger @click="emit('delete-mapping', mapping.id)">删除</Button>
                      </div>
                    </div>
                  </article>
                  <button v-if="!serviceBranch.mappings.length" class="rt-empty-child" @click="emit('add-mapping', serviceBranch.service)">
                    <PlusOutlined /> 添加端口映射
                  </button>
                </div>
              </section>
              <button v-if="!instanceBranch.services.length" class="rt-empty-child" @click="emit('add-service', instanceBranch.instance.id)">
                <PlusOutlined /> 添加服务
              </button>
            </div>
          </section>
          <button v-if="!nodeBranch.instances.length" class="rt-empty-child" @click="emit('add-instance', nodeBranch.node.id)">
            <PlusOutlined /> 添加实例
          </button>
        </div>
      </section>
    </div>

    <Empty v-else :description="query ? '没有匹配的业务链路' : '还没有节点，先创建或从小黑FS同步节点'" class="rt-empty" />
  </div>
</template>

<style scoped>
.rt {
  --rt-bg: #f7f7f8;
  --rt-panel: #fff;
  --rt-line: #dedede;
  --rt-line-strong: #b9b9b9;
  --rt-text: #0d0d0d;
  --rt-muted: #6b6b6b;
  --rt-soft: #ececec;
  color: var(--rt-text);
}

[data-theme='dark'] .rt {
  --rt-bg: #212121;
  --rt-panel: #2f2f2f;
  --rt-line: #4a4a4a;
  --rt-line-strong: #696969;
  --rt-text: #ececec;
  --rt-muted: #a3a3a3;
  --rt-soft: #3a3a3a;
}

.rt-overview {
  min-height: 76px;
  padding: 14px 16px;
  display: grid;
  grid-template-columns: minmax(190px, .7fr) minmax(260px, 1fr) auto;
  align-items: center;
  gap: 20px;
  background: var(--rt-bg);
  border: 1px solid var(--rt-line);
  border-radius: 8px;
}

.rt-overview-title { display: flex; flex-direction: column; gap: 2px; }
.rt-overview-title span { color: var(--rt-muted); font-family: Consolas, monospace; font-size: 8px; font-weight: 700; }
.rt-overview-title strong { font-size: 15px; }
.rt-search { width: 100%; }
.rt-counts { display: flex; align-items: center; gap: 14px; }
.rt-counts span { color: var(--rt-muted); font-size: 9px; white-space: nowrap; }
.rt-counts strong { color: var(--rt-text); font-size: 14px; }
.rt-warning { margin-top: 10px; padding: 9px 12px; color: #b54708; background: #fff6e8; border: 1px solid #f1c56b; border-radius: 6px; font-size: 11px; }
[data-theme='dark'] .rt-warning { color: #f1c56b; background: #3a2b17; border-color: #765b29; }

.rt-canvas { margin-top: 12px; display: flex; flex-direction: column; gap: 10px; }
.rt-node-lane,
.rt-instance-branch,
.rt-service-branch {
  min-width: 0;
  display: grid;
  align-items: center;
}
.rt-node-lane { padding: 14px; grid-template-columns: 190px 24px minmax(0, 1fr); background: var(--rt-bg); border: 1px solid var(--rt-line); border-radius: 8px; }
.rt-instance-branch { grid-template-columns: 185px 24px minmax(0, 1fr); }
.rt-service-branch { grid-template-columns: 185px 24px minmax(205px, 1fr); }
.rt-stack { position: relative; min-width: 0; display: flex; flex-direction: column; gap: 8px; }
.rt-stack::before { content: ''; position: absolute; top: 26px; bottom: 26px; left: 0; border-left: 1px solid var(--rt-line-strong); }
.rt-branch { position: relative; }
.rt-branch::before { content: ''; position: absolute; top: 26px; left: -12px; width: 12px; border-top: 1px solid var(--rt-line-strong); }
.rt-instance-stack,
.rt-service-stack,
.rt-mapping-stack { padding-left: 12px; }
.rt-link { align-self: stretch; position: relative; }
.rt-link::before { content: ''; position: absolute; top: 50%; right: 0; left: 0; border-top: 1px solid var(--rt-line-strong); }

.rt-card { min-width: 0; padding: 10px; background: var(--rt-panel); border: 1px solid var(--rt-line); border-radius: 7px; box-shadow: 0 1px 2px rgba(0,0,0,.03); }
.rt-card.is-focus { border-color: var(--rt-text); box-shadow: inset 3px 0 0 var(--rt-text); }
.rt-card.is-disabled { opacity: .58; }
.rt-card.is-error { border-color: color-mix(in srgb, #d9485f 45%, var(--rt-line)); }
.rt-card-head { min-width: 0; display: flex; align-items: center; gap: 7px; }
.rt-card-head > div { min-width: 0; display: flex; flex: 1; flex-direction: column; }
.rt-card-head small { color: var(--rt-muted); font-family: Consolas, monospace; font-size: 7px; font-weight: 700; }
.rt-card-head strong { overflow: hidden; font-size: 11px; text-overflow: ellipsis; white-space: nowrap; }
.rt-card-head > i { width: 7px; height: 7px; background: #a3a3a3; border-radius: 50%; }
.rt-card-head > i.is-on { background: #2b8a3e; }
.rt-icon { width: 27px; height: 27px; display: grid; place-items: center; flex: 0 0 auto; background: var(--rt-soft); border-radius: 6px; font-size: 13px; }
.rt-icon--instance { color: #3f5fc7; background: color-mix(in srgb, #3f5fc7 10%, var(--rt-panel)); }
.rt-icon--service { color: #8a5a13; background: color-mix(in srgb, #d97706 10%, var(--rt-panel)); }
.rt-icon--mapping { color: #2b8a3e; background: color-mix(in srgb, #2b8a3e 10%, var(--rt-panel)); }
.rt-card dl { margin: 9px 0 0; }
.rt-card dl div { min-width: 0; }
.rt-card dt { color: var(--rt-muted); font-size: 8px; }
.rt-card dd { margin: 1px 0 0; overflow: hidden; font-family: Consolas, monospace; font-size: 9px; font-weight: 700; text-overflow: ellipsis; white-space: nowrap; }
.rt-mapping-meta { display: grid; grid-template-columns: 1fr .45fr; gap: 7px; }
.rt-card-footer { margin-top: 9px; padding-top: 7px; display: flex; align-items: center; justify-content: space-between; gap: 4px; border-top: 1px solid var(--rt-line); }
.rt-card-footer > span { color: var(--rt-muted); font-size: 8px; white-space: nowrap; }
.rt-card-footer > div { display: flex; align-items: center; }
.rt-card :deep(.ant-btn-sm) { height: 22px; padding: 0 4px; font-size: 9px; }
.rt-card :deep(.ant-tag) { margin: 0; font-size: 8px; line-height: 17px; }
.rt-address { width: 100%; margin-top: 8px; padding: 0; overflow: hidden; color: var(--rt-text); background: transparent; border: 0; cursor: pointer; font-family: Consolas, monospace; font-size: 10px; font-weight: 700; text-align: left; text-overflow: ellipsis; white-space: nowrap; }
.rt-address:hover { text-decoration: underline; }
.rt-empty-child { min-height: 44px; color: var(--rt-muted); background: transparent; border: 1px dashed var(--rt-line-strong); border-radius: 6px; cursor: pointer; font-size: 9px; }
.rt-empty-child:hover { color: var(--rt-text); background: var(--rt-panel); border-color: var(--rt-text); }
.rt-empty { padding: 55px 0 35px; }

@media (max-width: 1250px) {
  .rt-overview { grid-template-columns: minmax(0, .7fr) minmax(220px, 1fr); }
  .rt-counts { grid-column: 1 / -1; justify-content: flex-end; }
  .rt-node-lane,
  .rt-instance-branch,
  .rt-service-branch { display: block; }
  .rt-link { display: none; }
  .rt-node-lane { padding: 12px; }
  .rt-instance-stack,
  .rt-service-stack,
  .rt-mapping-stack { margin-top: 8px; padding-left: 22px; }
  .rt-stack::before { left: 8px; }
  .rt-branch::before { left: -14px; width: 14px; }
}

@media (max-width: 760px) {
  .rt-overview { grid-template-columns: 1fr; gap: 10px; }
  .rt-counts { grid-column: auto; justify-content: space-between; }
  .rt-instance-stack,
  .rt-service-stack,
  .rt-mapping-stack { padding-left: 14px; }
  .rt-stack::before { left: 4px; }
  .rt-branch::before { left: -10px; width: 10px; }
}
</style>
