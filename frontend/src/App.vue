<script setup>
import { ConfigProvider } from 'ant-design-vue'

const theme = {
  token: {
    borderRadius: 2,
    colorPrimary: '#1677ff',
    wireframe: false,
  },
  components: {
    Button: { borderRadius: 2 },
    Card: { borderRadiusLG: 2, borderRadiusSM: 2 },
    Input: { borderRadius: 2 },
    InputNumber: { borderRadius: 2 },
    Select: { borderRadius: 2 },
    Modal: { borderRadiusLG: 2 },
    Table: { borderRadiusLG: 2 },
    Menu: { itemBorderRadius: 2, subMenuItemBorderRadius: 2 },
    Layout: { siderBg: '#0f172a', headerBg: '#ffffff', bodyBg: '#f5f7fa' },
  },
}
</script>

<template>
  <ConfigProvider :theme="theme">
    <router-view />
  </ConfigProvider>
</template>
