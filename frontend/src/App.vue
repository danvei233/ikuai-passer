<script setup>
import { ref, computed, watchEffect } from 'vue'
import { ConfigProvider, theme as antTheme } from 'ant-design-vue'

const STORAGE_KEY = 'ikuaipasser_theme'
const saved = localStorage.getItem(STORAGE_KEY)
const mode = ref(saved === 'light' || saved === 'dark' ? saved : 'system')

const systemDark = ref(false)
if (typeof window !== 'undefined') {
  const mq = window.matchMedia('(prefers-color-scheme: dark)')
  systemDark.value = mq.matches
  mq.addEventListener('change', (e) => { systemDark.value = e.matches })
}

const isDark = computed(() => mode.value === 'dark' || (mode.value === 'system' && systemDark.value))

watchEffect(() => {
  document.documentElement.setAttribute('data-theme', isDark.value ? 'dark' : 'light')
})

const themeConfig = computed(() => ({
  algorithm: isDark.value ? antTheme.darkAlgorithm : antTheme.defaultAlgorithm,
  token: {
    borderRadius: 8,
    colorPrimary: '#7c3aed',
    wireframe: false,
  },
  components: {
    Button: { borderRadius: 8, primaryShadow: false },
    Card: { borderRadiusLG: 14, borderRadiusSM: 10 },
    Input: { borderRadius: 8 },
    InputNumber: { borderRadius: 8 },
    Select: { borderRadius: 8 },
    Modal: { borderRadiusLG: 14 },
    Table: { borderRadiusLG: 14 },
    Menu: { itemBorderRadius: 8, subMenuItemBorderRadius: 8 },
    Layout: { siderBg: '#0f172a', headerBg: '#ffffff', bodyBg: '#f5f7fa' },
  },
}))
</script>

<template>
  <ConfigProvider :theme="themeConfig">
    <router-view />
  </ConfigProvider>
</template>
