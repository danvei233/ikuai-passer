<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ConfigProvider, theme as antTheme } from 'ant-design-vue'

const isDark = ref(false)

/* ── initial state from localStorage + system preference ── */
const STORAGE_KEY = 'ikuaipasser_theme'
const saved = localStorage.getItem(STORAGE_KEY)
const systemDark = window.matchMedia('(prefers-color-scheme: dark)').matches
if (saved === 'dark' || !saved || (saved === 'system' && systemDark)) {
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
    borderRadius: 10,
    colorPrimary: isDark.value ? '#ececec' : '#0d0d0d',
    colorInfo: '#3f5fc7',
    colorSuccess: '#2b8a3e',
    colorWarning: '#e67700',
    colorError: '#d9485f',
    colorTextBase: isDark.value ? '#ececec' : '#0d0d0d',
    colorBgBase: isDark.value ? '#000000' : '#ffffff',
    colorBgContainer: isDark.value ? '#2f2f2f' : '#ffffff',
    colorBgElevated: isDark.value ? '#2f2f2f' : '#ffffff',
    colorBorder: isDark.value ? '#424242' : '#dedede',
    colorSplit: isDark.value ? '#3a3a3a' : '#ececec',
    colorTextSecondary: isDark.value ? '#b4b4b4' : '#5d5d5d',
    fontSize: 14,
    fontWeightStrong: 600,
    controlHeight: 40,
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', 'Noto Sans', 'Helvetica Neue', Arial, 'PingFang SC', 'Microsoft YaHei', sans-serif",
    wireframe: false,
  },
  components: {
    Button: {
      borderRadius: 10,
      primaryShadow: false,
      controlHeight: 36,
      primaryColor: isDark.value ? '#0d0d0d' : '#ffffff',
    },
    Card: { borderRadiusLG: 12, borderRadiusSM: 10 },
    Input: { borderRadius: 10, controlHeight: 40 },
    InputNumber: { borderRadius: 10, controlHeight: 40 },
    Select: { borderRadius: 10, controlHeight: 40 },
    Modal: { borderRadiusLG: 16 },
    Drawer: { colorBgElevated: isDark.value ? '#212121' : '#ffffff' },
    Table: { borderRadiusLG: 12, headerBg: isDark.value ? '#292929' : '#f7f7f8' },
    Menu: { itemBorderRadius: 10, subMenuItemBorderRadius: 10, itemHeight: 44 },
    Segmented: { itemSelectedBg: isDark.value ? '#3a3a3a' : '#ffffff', trackBg: isDark.value ? '#171717' : '#ececec' },
    Layout: { siderBg: '#0d0d0d', headerBg: isDark.value ? '#000000' : '#ffffff', bodyBg: isDark.value ? '#000000' : '#f7f7f8' },
  },
}))
</script>

<template>
  <ConfigProvider :theme="themeConfig">
    <router-view />
  </ConfigProvider>
</template>
