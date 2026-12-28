<template>
    <el-menu :default-active="activeIndex" class="el-menu-demo menu" mode="horizontal" :ellipsis="false"
        @select="handleSelect">

        <el-sub-menu index="#menu" v-if="global.currentPage.value != '#login' ? true : false">
            <template #title>
                <el-icon>
                    <Menu />
                </el-icon>
                <span>菜单</span>
            </template>

            <el-menu-item index="#status">
                <el-icon>
                    <DataAnalysis />
                </el-icon>
                <template #title>总览</template>
            </el-menu-item>
            <el-menu-item index="#log">
                <el-icon>
                    <document />
                </el-icon>
                <template #title>程序日志</template>
            </el-menu-item>

            <el-divider style="margin-top: 0px;margin-bottom: 0px;" />

            <el-sub-menu index="#reverseproxy">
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
                    <template #title>反向代理规则列表</template>
                </el-menu-item>
            </el-sub-menu>

            <el-sub-menu index="#ddns">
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
                    <template #title>动态域名任务列表</template>
                </el-menu-item>

                <el-menu-item index="#ddnsset">
                    <el-icon>
                        <Setting />
                    </el-icon>
                    <template #title>动态域名设置</template>
                </el-menu-item>
            </el-sub-menu>

            <el-menu-item index="#acmelist">
                <el-icon>
                    <Lock />
                </el-icon>
                <template #title>证书管理</template>
            </el-menu-item>

            <el-divider style="margin-top: 0px;margin-bottom: 0px;" />

            <el-menu-item index="#set">
                <el-icon>
                    <setting />
                </el-icon>
                <template #title>设置</template>
            </el-menu-item>

            <el-menu-item index="#about">
                <el-icon>
                    <Pointer />
                </el-icon>
                <template #title>关于</template>
            </el-menu-item>

            <el-divider style="margin-top: 0px;margin-bottom: 0px;" />

            <el-menu-item index="#logout">
                <el-icon>
                    <Close />
                </el-icon>
                <template #title>退出登录</template>
            </el-menu-item>
        </el-sub-menu>

        <div class="flex-grow" />

        <el-menu-item index="#logo">edgekit {{ version }}</el-menu-item>

    </el-menu>
</template>


<script setup lang="ts">
import { inject, ref, onMounted } from 'vue';
import { SetHash, apiGetVersion } from '../apis/utils.js'
import { ElMessageBox } from 'element-plus'
const global: any = inject("global")


const activeIndex = ref('#set')
const version = ref("")

console.log("currentPage[menu]:" + global.currentPage.value)

const queryVersion = () => {
    apiGetVersion().then((res) => {
        if (res.ret == 0) {
            version.value = res.version
            return
        }

    }).catch((error) => {

    })
}

function handleSelect(key, keyPath, item, routeResult) {
    switch (key) {
        case "#logout":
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
            break;
        case "#logo":
            location.hash = "#about"
            break;
        default:
            SetHash(key)
            break;
    }

}

onMounted(() => {
    queryVersion()
})

</script>
<style>
.menu {
    background-color: #d9ecff;
}


.flex-grow {
    flex-grow: 1;
}
</style>
