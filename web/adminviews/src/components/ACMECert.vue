<template>
    <div class="PageRadius" v-loading="loading" element-loading-background="transparent">
        <div class="toolbar">
            <el-button type="primary" @click="openAdd">添加证书任务</el-button>
            <el-button @click="refresh">刷新</el-button>
        </div>

        <el-table :data="certList" border stripe>
            <el-table-column label="名称" prop="CertName" min-width="120" />
            <el-table-column label="域名" min-width="180">
                <template #default="{ row }">
                    {{ row.Domains.join('、') }}
                </template>
            </el-table-column>
            <el-table-column label="ACME 目录" prop="Directory" width="120" />
            <el-table-column label="状态" width="100">
                <template #default="{ row }">
                    <el-tag :type="statusType(row.Status)">{{ row.Status || '空闲' }}</el-tag>
                </template>
            </el-table-column>
            <el-table-column label="到期时间" prop="NotAfter" width="170" />
            <el-table-column label="消息" prop="StatusMsg" min-width="160" show-overflow-tooltip />
            <el-table-column label="操作" width="240" fixed="right">
                <template #default="{ row }">
                    <el-button size="small" @click="openEdit(row)">编辑</el-button>
                    <el-button size="small" type="success" @click="issue(row)">申请</el-button>
                    <el-button size="small" type="danger" @click="remove(row)">删除</el-button>
                </template>
            </el-table-column>
        </el-table>

        <el-dialog v-model="dialogVisible" :title="editingKey ? '编辑证书任务' : '添加证书任务'" width="520px">
            <el-form :model="form" label-width="110px">
                <el-form-item label="显示名称">
                    <el-input v-model="form.CertName" placeholder="例如：主站证书" />
                </el-form-item>
                <el-form-item label="启用">
                    <el-switch v-model="form.Enable" />
                </el-form-item>
                <el-form-item label="账号邮箱">
                    <el-input v-model="form.Email" placeholder="ACME 账号邮箱" />
                </el-form-item>
                <el-form-item label="ACME 目录">
                    <el-select v-model="form.Directory" style="width:100%">
                        <el-option label="Let's Encrypt" value="letsencrypt" />
                        <el-option label="ZeroSSL" value="zerossl" />
                        <el-option label="LE 测试环境" value="staging" />
                    </el-select>
                </el-form-item>
                <el-form-item label="域名">
                    <el-input v-model="domainsTextarea" type="textarea" :rows="3"
                        placeholder="每行一个域名，例如：example.com&#10;www.example.com" />
                </el-form-item>
                <el-form-item label="CF API Token">
                    <el-input v-model="form.DNS.Secret" show-password
                        placeholder="Cloudflare 区域 DNS 编辑权限 Token" />
                </el-form-item>
                <el-form-item v-if="editingKey" label="当前状态">
                    <span>{{ form.Status || '空闲' }} {{ form.NotAfter ? '到期：' + form.NotAfter : '' }}</span>
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="dialogVisible = false">取消</el-button>
                <el-button type="primary" @click="save">保存</el-button>
            </template>
        </el-dialog>
    </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
    apiGetACMECertList, apiAddACMECert, apiAlterACMECert,
    apiDeleteACMECert, apiIssueACMECert
} from '../apis/utils.js'

const loading = ref(false)
const certList = ref<any[]>([])
const dialogVisible = ref(false)
const editingKey = ref('')
const domainsTextarea = ref('')

const defaultForm = () => ({
    CertKey: '',
    CertName: '',
    Enable: true,
    Email: '',
    Directory: 'letsencrypt',
    Domains: [] as string[],
    DNS: { Name: 'cloudflare', Secret: '' },
    Status: '',
    StatusMsg: '',
    NotAfter: ''
})
const form = ref<any>(defaultForm())

function statusType(status: string) {
    switch (status) {
        case '有效': return 'success'
        case '申请中': return 'warning'
        case '失败': return 'danger'
        default: return 'info'
    }
}

function refresh() {
    loading.value = true
    apiGetACMECertList().then((res: any) => {
        certList.value = res.acmelist || []
    }).finally(() => { loading.value = false })
}

function openAdd() {
    form.value = defaultForm()
    domainsTextarea.value = ''
    editingKey.value = ''
    dialogVisible.value = true
}

function openEdit(row: any) {
    form.value = JSON.parse(JSON.stringify(row))
    domainsTextarea.value = (row.Domains || []).join('\n')
    editingKey.value = row.CertKey
    dialogVisible.value = true
}

function collectDomains(): string[] {
    return domainsTextarea.value.split('\n').map(s => s.trim()).filter(Boolean)
}

function save() {
    form.value.Domains = collectDomains()
    if (!form.value.CertName.trim()) { ElMessage.warning('请填写显示名称'); return }
    if (!form.value.Email.trim()) { ElMessage.warning('请填写账号邮箱'); return }
    if (form.value.Domains.length === 0) { ElMessage.warning('请填写域名'); return }
    if (!form.value.DNS.Secret.trim()) { ElMessage.warning('请填写 Cloudflare API Token'); return }

    const req = { ...form.value, Domains: form.value.Domains }
    const done = (res: any) => {
        if (res.ret === 0) {
            ElMessage.success('保存成功')
            dialogVisible.value = false
            refresh()
        } else {
            ElMessage.error(res.msg || '保存失败')
        }
    }
    if (editingKey.value) {
        apiAlterACMECert(editingKey.value, req).then(done)
    } else {
        apiAddACMECert(req).then(done)
    }
}

function issue(row: any) {
    apiIssueACMECert(row.CertKey).then((res: any) => {
        if (res.ret === 0) { ElMessage.success('已触发证书申请'); setTimeout(refresh, 1500) }
        else { ElMessage.error(res.msg || '触发失败') }
    })
}

function remove(row: any) {
    ElMessageBox.confirm(`确定删除证书任务[${row.CertName}]?`, '警告', {
        type: 'warning', confirmButtonText: '确认', cancelButtonText: '取消'
    }).then(() => {
        apiDeleteACMECert(row.CertKey).then((res: any) => {
            if (res.ret === 0) { ElMessage.success('已删除'); refresh() }
            else { ElMessage.error(res.msg || '删除失败') }
        })
    }).catch(() => {})
}

onMounted(() => { refresh() })
</script>

<style scoped>
.toolbar { margin-bottom: 12px; }
</style>
