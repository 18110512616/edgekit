<template>
    <div id="status" v-loading="logLoading" element-loading-background="transparent">

        <div class="ek-card">
            <div class="ek-card-title">运行状态</div>

            <div class="ek-grid">
                <div class="ek-item">
                    <span class="ek-item-label">总内存</span>
                    <span class="ek-item-value">{{ status.totleMem }}</span>
                </div>
                <div class="ek-item">
                    <span class="ek-item-label">已用内存</span>
                    <span class="ek-item-value">{{ status.usedMem }}</span>
                </div>
                <div class="ek-item">
                    <span class="ek-item-label">空闲内存</span>
                    <span class="ek-item-value">{{ status.unusedMem }}</span>
                </div>
                <div class="ek-item">
                    <span class="ek-item-label">CPU 全局使用率</span>
                    <span class="ek-item-value">{{ status.usedCPU }}</span>
                </div>
                <div class="ek-item">
                    <span class="ek-item-label">本进程 CPU 使用率</span>
                    <span class="ek-item-value">{{ status.currentProcessUsedCPU }}</span>
                </div>
                <div class="ek-item">
                    <span class="ek-item-label">本进程协程数</span>
                    <span class="ek-item-value">{{ status.goroutine }}</span>
                </div>
                <div class="ek-item">
                    <span class="ek-item-label">本进程占用内存</span>
                    <span class="ek-item-value">{{ status.processUsedMem }}</span>
                </div>
                <div class="ek-item">
                    <span class="ek-item-label">全局连接数</span>
                    <span class="ek-item-value">{{ status.currentConnections }}</span>
                </div>
                <div class="ek-item">
                    <span class="ek-item-label">全局限制连接数</span>
                    <span class="ek-item-value">{{ status.maxConnections }}</span>
                </div>
            </div>
        </div>

        <div class="ek-card" style="margin-top: 12px;">
            <div class="ek-card-title">启动信息</div>
            <div class="ek-grid">
                <div class="ek-item">
                    <span class="ek-item-label">启动时间</span>
                    <span class="ek-item-value">{{ status.runTime }}</span>
                </div>
            </div>
        </div>

    </div>
</template>


<style scoped>
.ek-card {
    background: #ffffff;
    border: 1px solid #e5e5e5;
    border-radius: 8px;
    padding: 2px 16px 8px;
}

.ek-card-title {
    font-size: 13px;
    font-weight: 600;
    color: #1b1b1b;
    padding: 12px 0;
    border-bottom: 1px solid #ededed;
}

.ek-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
    gap: 0 28px;
}

.ek-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 11px 0;
    border-bottom: 1px solid #f5f5f5;
    font-size: 13px;
}

.ek-item-label {
    color: #616161;
}

.ek-item-value {
    color: #1b1b1b;
    font-weight: 600;
}
</style>

<script setup lang="ts">

import { apiGetStatus } from '../apis/utils'
import { onMounted, onUnmounted, ref, inject } from 'vue'

const global: any = inject("global")

var logLoading = ref(true)

var status = ref({
    totleMem: '0m',
    usedMem: '0m',
    unusedMem: '0m',
    usedCPU: "0%",
    currentProcessUsedCPU: "0%",
    goroutine: "0",
    processUsedMem: "0m",
    currentConnections: 0,
    maxConnections: 0,
    proxysStatus: "",
    runTime: ""
})

var timerID: any

function flushStatus() {
    if (global.currentPage.value != "#status") {
        return;
    }

    apiGetStatus().then((res) => {
        logLoading.value = false
        status.value = res.data
    })
}



onMounted(() => {
    flushStatus();
    timerID = setInterval(() => {
        flushStatus();
    }, 3000);
});

onUnmounted(() => {
    clearInterval(timerID)
});

</script>
