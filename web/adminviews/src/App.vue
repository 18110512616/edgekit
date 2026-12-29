<template>

  <!-- 登录页：独立全屏，不带导航外壳 -->
  <div v-if="page === '#login'" class="ek-login-wrap">
    <div class="ek-login-brand">
      <span class="ek-logo-mark">M</span>
      <span class="ek-logo-text">Mdns</span>
    </div>
    <Login></Login>
  </div>

  <!-- 主界面：左侧导航 + 顶部标题栏 + 内容区 -->
  <div v-else class="ek-layout">
    <aside class="ek-aside" :style="{ width: collapsed ? '64px' : '210px' }">
      <div class="ek-logo">
        <span class="ek-logo-mark">M</span>
        <span v-show="!collapsed" class="ek-logo-text">Mdns</span>
      </div>
      <Pmenu :collapse="collapsed"></Pmenu>
    </aside>

    <div class="ek-right">
      <header class="ek-topbar">
        <div class="ek-topbar-left">
          <span class="ek-collapse" @click="collapsed = !collapsed">
            <el-icon>
              <Expand v-if="collapsed" />
              <Fold v-else />
            </el-icon>
          </span>
          <div class="ek-crumb">
            <span class="group">{{ crumb.group }}</span>
            <span class="sep">/</span>
            <span>{{ crumb.title }}</span>
          </div>
        </div>
        <div class="ek-topbar-right">Mdns {{ version }}</div>
      </header>

      <main class="ek-main">
        <Status v-if="page == '#status'"></Status>
        <Log v-if="page == '#log'"></Log>
        <Pset v-if="page == '#set'"></Pset>
        <DDNS v-if="page == '#ddnstasklist'"></DDNS>
        <DDNSSet v-if="page == '#ddnsset'"></DDNSSet>
        <ReverseProxy v-if="page == '#reverseproxylist'"></ReverseProxy>
        <ACMECert v-if="page == '#acmelist'"></ACMECert>
        <About v-if="page == '#about'"></About>
      </main>
    </div>
  </div>
</template>



<script setup lang="ts">
import { computed, inject, onMounted, ref } from 'vue'
import Status from './components/Status.vue'
import Log from './components/Log.vue';
import Pmenu from './components/Pmenu.vue';
import Pset from './components/PSet.vue';
import Login from './components/Login.vue';
import DDNS from './components/DDNS.vue';
import ReverseProxy from './components/ReverseProxy.vue';
import ACMECert from './components/ACMECert.vue';
import DDNSSet from './components/DDNSSet.vue';
import About from './components/About.vue';
import { apiGetVersion } from './apis/utils.js'

const global: any = inject("global")

// 左侧导航默认展开
const collapsed = ref(false)
const version = ref("")

const page = computed(() => global.currentPage.value)

const pageMap = {
  '#status': { group: '总览', title: '运行状态' },
  '#log': { group: '日志中心', title: '程序日志' },
  '#ddnstasklist': { group: '动态域名', title: '任务列表' },
  '#ddnsset': { group: '动态域名', title: '服务设置' },
  '#reverseproxylist': { group: '反向代理', title: '规则列表' },
  '#acmelist': { group: '证书管理', title: '证书列表' },
  '#set': { group: '设置', title: '基础设置' },
  '#about': { group: '关于', title: '版本信息' },
}

const crumb = computed(() => pageMap[page.value] || { group: '总览', title: '运行状态' })

onMounted(() => {
  apiGetVersion().then((res) => {
    if (res.ret == 0) {
      version.value = res.version
    }
  }).catch(() => { })
})
</script>
