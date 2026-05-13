<script setup>
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowRightOutlined, LinkOutlined, SafetyCertificateOutlined } from '@ant-design/icons-vue'
import { Button, Card, Col, Form, InputNumber, Row, Select, Space, Statistic } from 'ant-design-vue'

const router = useRouter()
const form = reactive({
  type: 'service',
  id: null,
})

function openAccess() {
  if (!form.id) {
    return
  }
  router.push(`/access/${form.type}/${form.id}`)
}
</script>

<template>
  <div class="public-shell">
    <div class="public-container">
      <div class="public-header-bar">
        <div class="public-brand">
          <strong>ikuaipasser</strong>
          <span>用户入口与管理员后台彻底分离，管理入口固定在 /admin</span>
        </div>
        <Button type="primary" @click="router.push('/admin/login')">进入管理后台</Button>
      </div>

      <Card class="hero-block">
        <a-typography-title class="hero-title" :level="1">
          用户只需要看到可访问地址，后台才处理映射和路由。
        </a-typography-title>
        <a-typography-paragraph class="hero-subtitle">
          在这里输入节点、实例或服务编号，直接读取最终展示给用户的地址列表。
        </a-typography-paragraph>
        <Form layout="vertical" @finish="openAccess">
          <Row :gutter="[16, 16]">
            <Col :xs="24" :md="8">
              <Form.Item label="查询类型">
                <Select
                  v-model:value="form.type"
                  :options="[
                    { label: '服务', value: 'service' },
                    { label: '实例', value: 'instance' },
                    { label: '节点', value: 'node' },
                  ]"
                />
              </Form.Item>
            </Col>
            <Col :xs="24" :md="8">
              <Form.Item label="编号">
                <InputNumber v-model:value="form.id" :min="1" style="width: 100%" />
              </Form.Item>
            </Col>
            <Col :xs="24" :md="8">
              <Form.Item label="操作">
                <Button type="primary" block size="large" @click="openAccess">
                  <template #icon><ArrowRightOutlined /></template>
                  查看访问地址
                </Button>
              </Form.Item>
            </Col>
          </Row>
        </Form>
      </Card>

      <Row :gutter="[16, 16]">
        <Col :xs="24" :md="8">
          <Card>
            <Statistic title="公开地址形式" value="地址:端口" />
          </Card>
        </Col>
        <Col :xs="24" :md="8">
          <Card>
            <Space direction="vertical">
              <a-typography-text strong>用户侧不展示</a-typography-text>
              <a-typography-text type="secondary">NAT、目标 IP、内部端口、二级路由细节</a-typography-text>
            </Space>
          </Card>
        </Col>
        <Col :xs="24" :md="8">
          <Card>
            <Space direction="vertical">
              <a-typography-text strong>管理员入口</a-typography-text>
              <a-typography-text type="secondary">/admin/login</a-typography-text>
            </Space>
          </Card>
        </Col>
      </Row>

      <Row :gutter="[16, 16]" style="margin-top: 16px">
        <Col :xs="24" :md="12">
          <Card title="用户视角">
            <Space direction="vertical" size="middle">
              <Space>
                <LinkOutlined />
                <a-typography-text>只看访问地址和协议</a-typography-text>
              </Space>
              <a-typography-text type="secondary">
                页面会直接返回可用线路名、最终访问地址和复制按钮，不出现后台术语。
              </a-typography-text>
            </Space>
          </Card>
        </Col>
        <Col :xs="24" :md="12">
          <Card title="后台视角">
            <Space direction="vertical" size="middle">
              <Space>
                <SafetyCertificateOutlined />
                <a-typography-text>管理路由、节点、实例、服务和同步链路</a-typography-text>
              </Space>
              <a-typography-text type="secondary">
                需要维护 iKuai、xiaoheifs 管理后台与轻舟三层关系时，从管理员入口进入。
              </a-typography-text>
            </Space>
          </Card>
        </Col>
      </Row>
    </div>
  </div>
</template>
