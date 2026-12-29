<template>
    <div class="PageRadius" v-loading="loading" element-loading-background="transparent">
        <div class="ek-page-head">
            <div class="tt">证书任务
                <span class="sub">共 {{ certList ? certList.length : 0 }} 个 · 到期前自动续签</span>
            </div>
            <div class="ops">
                <el-button @click="refresh">刷新</el-button>
                <el-button type="primary" @click="openAdd">添加证书任务</el-button>
            </div>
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
            <el-table-column label="自动续签" width="92" align="center">
                <template #default="{ row }">
                    <el-switch v-model="row.AutoRenew" @change="toggleAutoRenew(row)" />
                </template>
            </el-table-column>
            <el-table-column label="剩余" width="86" align="center">
                <template #default="{ row }">
                    <span>{{ remainText(row) }}</span>
                </template>
            </el-table-column>
            <el-table-column label="到期时间" prop="NotAfter" width="160" />
            <el-table-column label="下次巡检" prop="NextCheck" width="160" />
            <el-table-column label="消息" prop="StatusMsg" min-width="150" show-overflow-tooltip />
            <el-table-column label="操作" width="190" fixed="right">
                <template #default="{ row }">
                    <el-button size="small" @click="openEdit(row)">编辑</el-button>
                    <el-button size="small" type="success" @click="issue(row)">续签</el-button>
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
                <el-form-item label="自动续签">
                    <el-switch v-model="form.AutoRenew" />
                    <span class="tip">到期前自动向 ACME 申请续签</span>
                </el-form-item>
                <el-form-item label="提前续签">
                    <el-input-number v-model="form.RenewDays" :min="1" :max="90" />
                    <span class="tip">天（默认 30）</span>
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
    AutoRenew: true,
    RenewDays: 30,
    Status: '',
    StatusMsg: '',
    NotAfter: ''
})
const form = ref<any>(defaultForm())

function statusType(status: string) {
    switch (status) {
        case '有效': return 'success'
        case '申请中': return 'warning'
        case '待续签': return 'warning'
        case '失败': return 'danger'
        default: return 'info'
    }
}

function remainText(row: any) {
    if (!row.NotAfter) return '—'
    const t = new Date(row.NotAfter.replace(/-/g, '/')).getTime()
    if (!t) return '—'
    const days = Math.floor((t - Date.now()) / 86400000)
    if (days < 0) return '已过期'
    return days + ' 天'
}

function toggleAutoRenew(row: any) {
    const req = JSON.parse(JSON.stringify(row))
    apiAlterACMECert(row.CertKey, req).then((res: any) => {
        if (res.ret === 0) { ElMessage.success(row.AutoRenew ? '已开启自动续签' : '已关闭自动续签'); refresh() }
        else { ElMessage.error(res.msg || '保存失败'); refresh() }
    })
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

.tip { margin-left: 8px; color: #8a8a8a; font-size: 12px; }
</style>
