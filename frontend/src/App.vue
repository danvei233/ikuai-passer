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
    borderRadius: 2,
    colorPrimary: '#7c3aed',
    wireframe: false,
  },
  components: {
    Button: { borderRadius: 2, primaryShadow: false },
    Card: { borderRadiusLG: 2, borderRadiusSM: 2 },
    Input: { borderRadius: 2 },
    InputNumber: { borderRadius: 2 },
    Select: { borderRadius: 2 },
    Modal: { borderRadiusLG: 2 },
    Table: { borderRadiusLG: 2 },
    Menu: { itemBorderRadius: 2, subMenuItemBorderRadius: 2 },
    Layout: { siderBg: '#0f172a', headerBg: '#ffffff', bodyBg: '#f5f7fa' },
  },
}))
</script>

<template>
  <ConfigProvider :theme="themeConfig">
    <router-view />
  </ConfigProvider>
</template>
