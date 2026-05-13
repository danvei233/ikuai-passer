<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { CopyOutlined, HomeOutlined } from '@ant-design/icons-vue'
import { Alert, Button, Card, Col, Empty, List, Row, Skeleton, Space, Tag, message } from 'ant-design-vue'
import api, { apiError } from '../api'

const route = useRoute()
const router = useRouter()

const loading = ref(false)
const errorText = ref('')
const items = ref([])

const pageTitle = computed(() => {
  const type = route.params.type
  if (type === 'node') return '节点访问地址'
  if (type === 'instance') return '实例访问地址'
  return '服务访问地址'
})

const path = computed(() => {
  const { type, id } = route.params
  if (type === 'node') return `/api/access/nodes/${id}`
  if (type === 'instance') return `/api/access/instances/${id}`
  return `/api/access/services/${id}`
})

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const response = await api.get(path.value)
    items.value = response.data.items || []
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

watch(() => route.fullPath, load)
onMounted(load)
</script>

<template>
  <div class="public-shell">
    <div class="public-container">
      <div class="public-header-bar">
        <div class="public-brand">
          <strong>ikuaipasser 用户入口</strong>
          <span>只展示访问地址，不暴露 NAT、目标 IP、转发细节</span>
        </div>
        <Space>
          <Button @click="router.push('/')">
            <template #icon><HomeOutlined /></template>
            返回首页
          </Button>
          <Button type="primary" @click="router.push('/admin/login')">管理员入口</Button>
        </Space>
      </div>

      <Card class="hero-block">
        <a-typography-title :level="2" style="margin-top: 0; margin-bottom: 8px">
          {{ pageTitle }}
        </a-typography-title>
        <a-typography-paragraph type="secondary" style="margin-bottom: 0">
          当前页面只保留最终可访问地址和协议，适合直接给用户使用。
        </a-typography-paragraph>
      </Card>

      <Alert v-if="errorText" type="error" show-icon :message="errorText" style="margin-bottom: 16px" />

      <Card class="access-list-card">
        <Skeleton v-if="loading" active :paragraph="{ rows: 6 }" />
        <Empty v-else-if="!items.length" description="当前没有可展示的访问地址" />
        <List v-else :data-source="items" item-layout="vertical">
          <template #renderItem="{ item }">
            <List.Item>
              <Row :gutter="[16, 16]" align="middle">
                <Col :xs="24" :md="14">
                  <Space direction="vertical" size="small">
                    <a-typography-text strong>{{ item.name }}</a-typography-text>
                    <a-typography-text class="user-address">{{ item.address }}</a-typography-text>
                  </Space>
                </Col>
                <Col :xs="24" :md="10" style="text-align: right">
                  <Space wrap>
                    <Tag color="blue">{{ item.protocol }}</Tag>
                    <Button @click="copyAddress(item.address)">
                      <template #icon><CopyOutlined /></template>
                      复制地址
                    </Button>
                  </Space>
                </Col>
              </Row>
            </List.Item>
          </template>
        </List>
      </Card>
    </div>
  </div>
</template>
