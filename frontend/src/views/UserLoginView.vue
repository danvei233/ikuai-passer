<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { LockOutlined, UserOutlined } from '@ant-design/icons-vue'
import { Alert, Button, Card, Form, Input, Space, Typography, message } from 'ant-design-vue'
import { USER_TOKEN_KEY, apiError, userApi } from '../api'

const router = useRouter()
const loading = ref(false)
const errorText = ref('')
const form = reactive({
  username: '',
  password: '',
})
const rules = {
  username: [{ required: true, message: '请输入用户名或邮箱', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

async function submit() {
  loading.value = true
  errorText.value = ''
  try {
    const response = await userApi.post('/api/user/auth/login', form)
    const token = response.data?.data?.access_token || ''
    if (!token) {
      throw new Error('登录响应缺少 access_token')
    }
    localStorage.setItem(USER_TOKEN_KEY, token)
    message.success('用户登录成功')
    router.push('/user')
  } catch (error) {
    errorText.value = apiError(error)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="public-shell">
    <div class="public-container" style="max-width: 520px">
      <div class="public-header-bar">
        <div class="public-brand">
          <strong>ikuaipasser 用户入口</strong>
          <span>用户登录后只看到自己的访问地址，不接触后台配置术语。</span>
        </div>
        <Button @click="router.push('/admin/login')">管理员入口</Button>
      </div>

      <Card>
        <template #title>
          <Space direction="vertical" size="small">
            <Typography.Title :level="2" style="margin: 0">用户登录</Typography.Title>
            <Typography.Text type="secondary">使用小黑FS用户账号登录，登录后展示你自己的机器访问地址。</Typography.Text>
          </Space>
        </template>

        <Alert v-if="errorText" type="error" show-icon :message="errorText" style="margin-bottom: 16px" />

        <Form :model="form" :rules="rules" layout="vertical" @finish="submit">
          <Form.Item label="用户名 / 邮箱" name="username">
            <Input v-model:value="form.username" size="large" autocomplete="username">
              <template #prefix><UserOutlined /></template>
            </Input>
          </Form.Item>
          <Form.Item label="密码" name="password">
            <Input.Password v-model:value="form.password" size="large" autocomplete="current-password">
              <template #prefix><LockOutlined /></template>
            </Input.Password>
          </Form.Item>
          <Button type="primary" html-type="submit" size="large" block :loading="loading">
            登录查看我的地址
          </Button>
        </Form>
      </Card>
    </div>
  </div>
</template>
