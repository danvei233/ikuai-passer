<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { LockOutlined, UserOutlined } from '@ant-design/icons-vue'
import { Alert, Button, Card, Form, Input, message } from 'ant-design-vue'
import api, { ADMIN_TOKEN_KEY, apiError } from '../api'

const router = useRouter()
const loading = ref(false)
const errorText = ref('')
const form = reactive({
  username: 'admin',
  password: 'admin',
})
const rules = {
  username: [{ required: true, message: '请输入管理员账号', trigger: 'blur' }],
  password: [{ required: true, message: '请输入管理员密码', trigger: 'blur' }],
}

async function submit() {
  loading.value = true
  errorText.value = ''
  try {
    const response = await api.post('/api/auth/login', form)
    localStorage.setItem(ADMIN_TOKEN_KEY, response.data?.data?.token || '')
    message.success('登录成功')
    router.push('/admin/dashboard')
  } catch (error) {
    errorText.value = apiError(error)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="admin-login-shell">
    <div class="admin-login-card">
      <h1 class="admin-login-title">ikuaipasser 管理后台</h1>
      <p class="admin-login-subtitle">
        管理入口固定挂在 <code>/admin</code>，用户入口与管理入口完全分离。
      </p>

      <Card :bordered="false">
        <Alert
          v-if="errorText"
          type="error"
          show-icon
          :message="errorText"
          style="margin-bottom: 16px"
        />

        <Form :model="form" :rules="rules" layout="vertical" @finish="submit">
          <Form.Item label="管理员账号" name="username">
            <Input v-model:value="form.username" size="large">
              <template #prefix><UserOutlined /></template>
            </Input>
          </Form.Item>
          <Form.Item label="管理员密码" name="password">
            <Input.Password v-model:value="form.password" size="large">
              <template #prefix><LockOutlined /></template>
            </Input.Password>
          </Form.Item>
          <Button type="primary" block size="large" html-type="submit" :loading="loading">
            登录管理后台
          </Button>
        </Form>

        <a-typography-paragraph type="secondary" style="margin-top: 12px; margin-bottom: 0">
          默认账号：admin / 默认密码：admin
        </a-typography-paragraph>
      </Card>
    </div>
  </div>
</template>
