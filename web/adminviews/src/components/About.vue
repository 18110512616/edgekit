<template>
    <div class="PageRadius" :style="{ borderRadius: 'base' }">
        <div class="InfoDivRadius">
            <div class="line">
                {{Info.AppName}}&nbsp;&nbsp;&nbsp;version:{{Info.Version}}&nbsp; {{Info.OS}}({{Info.ARCH}})
            </div>
            <div class="line">
                {{Info.GoVersion}}&nbsp;编译时间:{{Info.Date}}
            </div>
            <div class="line">
                轻量 DDNS / 反向代理 / ACME 证书工具
            </div>
            <div>
                本项目基于 <el-link type="primary" href="https://github.com/gdy666/lucky" target="_blank">Lucky v1.4.10</el-link>（MIT）精简二次开发，仅保留 Cloudflare DDNS、域名反向代理（IP 名单 + 负载均衡）、ACME（Cloudflare DNS-01）三项功能。
            </div>
        </div>
    </div>
</template>


<script lang="ts" setup>

import { onMounted, ref } from 'vue'
import { apiGetAPPInfo } from '../apis/utils'
import { MessageShow } from '../utils/ui'

var Info = ref({
    AppName: "edgekit",
    Version: "0.0.0",
    OS: "unknow",
    ARCH: "unknow",
    Date: "",
    GoVersion: ""
})

const queryAPPInfo = () => {
    apiGetAPPInfo().then((res) => {
        if (res.ret == 0) {
            Info.value = res.info
            return
        }
        MessageShow("error", "获取App信息出错")
    }).catch((error) => {
        console.log("获取App信息出错:" + error)
        MessageShow("error", "获取App信息出错")
    })
}

onMounted(() => {
    queryAPPInfo()
})

</script>


<style scoped>
.InfoDivRadius {
    border: 2px solid var(--el-border-color);
    border-radius: 10px;
    margin: auto;
    margin-top: 50px;
    width: 495px;
    height: fit-content;
    padding: auto;
    padding-top: 20px;
    padding-bottom: 30px;
}

.line {
    margin-bottom: 5px;
}
</style>
