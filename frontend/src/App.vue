<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ConfigProvider, theme as antTheme } from 'ant-design-vue'

const isDark = ref(false)

/* ── initial state from localStorage + system preference ── */
const STORAGE_KEY = 'ikuaipasser_theme'
const saved = localStorage.getItem(STORAGE_KEY)
const systemDark = window.matchMedia('(prefers-color-scheme: dark)').matches
if (saved === 'dark' || (saved !== 'light' && systemDark)) {
  isDark.value = true
}
document.documentElement.setAttribute('data-theme', isDark.value ? 'dark' : 'light')

/* ── watch data-theme attribute changes from child components ── */
let observer = null

onMounted(() => {
  observer = new MutationObserver(() => {
    isDark.value = document.documentElement.getAttribute('data-theme') === 'dark'
  })
  observer.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['data-theme'],
  })
})

onUnmounted(() => {
  if (observer) observer.disconnect()
})

const themeConfig = computed(() => ({
  algorithm: isDark.value ? antTheme.darkAlgorithm : antTheme.defaultAlgorithm,
  token: {
    borderRadius: 6,
    colorPrimary: isDark.value ? '#ececec' : '#0d0d0d',
    colorInfo: '#3f5fc7',
    colorSuccess: '#2b8a3e',
    colorWarning: '#e67700',
    colorError: '#d9485f',
    colorTextBase: isDark.value ? '#ececec' : '#0d0d0d',
    colorBgBase: isDark.value ? '#212121' : '#ffffff',
    fontFamily: "Inter, ui-sans-serif, -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif",
    wireframe: false,
  },
  components: {
    Button: {
      borderRadius: 6,
      primaryShadow: false,
      controlHeight: 36,
      primaryColor: isDark.value ? '#0d0d0d' : '#ffffff',
    },
    Card: { borderRadiusLG: 8, borderRadiusSM: 6 },
    Input: { borderRadius: 6, controlHeight: 38 },
    InputNumber: { borderRadius: 6, controlHeight: 38 },
    Select: { borderRadius: 6, controlHeight: 38 },
    Modal: { borderRadiusLG: 8 },
    Table: { borderRadiusLG: 8, headerBg: isDark.value ? '#292929' : '#f7f7f8' },
    Menu: { itemBorderRadius: 6, subMenuItemBorderRadius: 6 },
    Layout: { siderBg: '#171717', headerBg: '#ffffff', bodyBg: '#f7f7f8' },
  },
}))
</script>

<template>
  <ConfigProvider :theme="themeConfig">
    <router-view />
  </ConfigProvider>
</template>
