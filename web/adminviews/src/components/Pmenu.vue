<template>
    <el-menu :default-active="activeIndex" :collapse="collapse" :collapse-transition="false"
        :default-openeds="['ddns', 'reverseproxy']" :unique-opened="false" class="ek-menu" mode="vertical"
        @select="handleSelect">

        <el-menu-item index="#status">
            <el-icon>
                <DataAnalysis />
            </el-icon>
            <template #title>总览</template>
        </el-menu-item>

        <el-menu-item index="#log">
            <el-icon>
                <Document />
            </el-icon>
            <template #title>日志中心</template>
        </el-menu-item>

        <el-sub-menu index="ddns">
            <template #title>
                <el-icon>
                    <Promotion />
                </el-icon>
                <span>动态域名</span>
            </template>

            <el-menu-item index="#ddnstasklist">
                <el-icon>
                    <List />
                </el-icon>
                <template #title>任务列表</template>
            </el-menu-item>

            <el-menu-item index="#ddnsset">
                <el-icon>
                    <Setting />
                </el-icon>
                <template #title>服务设置</template>
            </el-menu-item>
        </el-sub-menu>

        <el-sub-menu index="reverseproxy">
            <template #title>
                <el-icon>
                    <Position />
                </el-icon>
                <span>反向代理</span>
            </template>

            <el-menu-item index="#reverseproxylist">
                <el-icon>
                    <List />
                </el-icon>
                <template #title>规则列表</template>
            </el-menu-item>
        </el-sub-menu>

        <el-menu-item index="#acmelist">
            <el-icon>
                <Lock />
            </el-icon>
            <template #title>证书管理</template>
        </el-menu-item>

        <el-divider style="margin: 6px 12px;" />

        <el-menu-item index="#set">
            <el-icon>
                <Setting />
            </el-icon>
            <template #title>设置</template>
        </el-menu-item>

        <el-menu-item index="#about">
            <el-icon>
                <InfoFilled />
            </el-icon>
            <template #title>关于</template>
        </el-menu-item>

        <el-menu-item index="#logout">
            <el-icon>
                <SwitchButton />
            </el-icon>
            <template #title>退出登录</template>
        </el-menu-item>
    </el-menu>
</template>


<script setup lang="ts">
import { computed, inject } from 'vue';
import { SetHash } from '../apis/utils.js'
import { ElMessageBox } from 'element-plus'

const props = defineProps({
    collapse: {
        type: Boolean,
        default: false
    }
})

const global: any = inject("global")

const activeIndex = computed(() => {
    const page = global.currentPage.value
    if (page == '#ddnsset' || page == '#ddnstasklist' || page == '#reverseproxylist'
        || page == '#acmelist' || page == '#set' || page == '#about' || page == '#status' || page == '#log') {
        return page
    }
    return '#status'
})

function handleSelect(key) {
    if (key === "#logout") {
        ElMessageBox.confirm(
            '确定要注销登录?',
            'Warning',
            {
                confirmButtonText: '确认',
                cancelButtonText: '点错了',
                type: 'warning',
            }
        )
            .then(() => {
                SetHash(key)
            })
            .catch(() => {

            })
        return
    }
    SetHash(key)
}

</script>
