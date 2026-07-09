<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from './api'
import type { Dashboard, Employee, MonthlyDetail, MonthlyReport, RuleGroup, Statistic } from './types'

type TabKey = 'reports' | 'statistics' | 'special' | 'roster' | 'rules'

const tabs: Array<{ key: TabKey; label: string }> = [
  { key: 'reports', label: '月报数据' },
  { key: 'statistics', label: '考勤统计' },
  { key: 'special', label: '直播/特殊考勤' },
  { key: 'roster', label: '花名册维护' },
  { key: 'rules', label: '考勤规则' },
]

const activeTab = ref<TabKey>('reports')
const loading = ref(false)
const error = ref('')
const notice = ref('')
const dashboard = ref<Dashboard | null>(null)
const reports = ref<MonthlyReport[]>([])
const details = ref<MonthlyDetail[]>([])
const detailReport = ref<MonthlyReport | null>(null)
const statistics = ref<Statistic[]>([])
const roster = ref<Employee[]>([])
const groups = ref<RuleGroup[]>([])
const editingEmployee = ref<Employee | null>(null)
const editingGroup = ref<RuleGroup | null>(null)

const employeeForm = reactive<Employee>({
  id: '',
  name: '',
  account: '',
  department: '人力行政部',
  position: '',
  personType: '普通员工',
  attendanceGroup: 'standard',
  noStats: false,
  joinDate: '',
  leaveDate: '',
  status: '在职',
})

const groupForm = reactive<RuleGroup>({
  id: '',
  name: '',
  kind: 'standard',
  requiredDays: 22,
  workdays: [],
  holidays: [],
  memberCount: 0,
})

const specialDetails = computed(() => details.value.filter(item => item.personType === '直播/特殊人工' || item.attendanceGroup === 'special_live'))
const sortedRoster = computed(() => [...roster.value].sort((a, b) => {
  const aRank = leaveRank(a.leaveDate)
  const bRank = leaveRank(b.leaveDate)
  if (aRank !== bRank) return aRank - bRank
  return a.name.localeCompare(b.name, 'zh-Hans-CN')
}))

function leaveRank(leaveDate: string) {
  if (!leaveDate) return 1
  const left = new Date(leaveDate).getTime()
  const now = new Date('2026-07-09').getTime()
  const days = (now - left) / 86400000
  if (days <= 62) return 0
  return 2
}

async function loadAll() {
  loading.value = true
  error.value = ''
  try {
    const [dash, reportList, statList, rosterList, groupList] = await Promise.all([
      api.dashboard(),
      api.monthlyReports.list(),
      api.statistics.list(),
      api.roster.list(),
      api.ruleGroups.list(),
    ])
    dashboard.value = dash
    reports.value = reportList
    statistics.value = statList
    roster.value = rosterList
    groups.value = groupList
    if (reportList[0] && details.value.length === 0) {
      await openDetails(reportList[0])
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载失败'
  } finally {
    loading.value = false
  }
}

async function openDetails(report: MonthlyReport) {
  detailReport.value = report
  details.value = await api.monthlyReports.details(report.id)
}

async function generate(report: MonthlyReport) {
  statistics.value = await api.monthlyReports.generate(report.id)
  notice.value = `${report.month} 考勤统计已生成`
  activeTab.value = 'statistics'
  await loadAll()
}

function startCreateEmployee() {
  editingEmployee.value = null
  Object.assign(employeeForm, {
    id: '',
    name: '',
    account: '',
    department: '人力行政部',
    position: '',
    personType: '普通员工',
    attendanceGroup: groups.value[0]?.id || 'standard',
    noStats: false,
    joinDate: '',
    leaveDate: '',
    status: '在职',
  })
}

function startEditEmployee(employee: Employee) {
  editingEmployee.value = employee
  Object.assign(employeeForm, employee)
}

async function saveEmployee() {
  const payload = { ...employeeForm, noStats: employeeForm.attendanceGroup === 'no_stats' || employeeForm.noStats }
  if (!payload.name || !payload.account) {
    error.value = '请填写姓名和账号'
    return
  }
  if (editingEmployee.value) {
    await api.roster.update(payload)
    notice.value = '员工信息已更新'
  } else {
    await api.roster.create(payload)
    notice.value = '员工已新增'
  }
  editingEmployee.value = null
  await loadAll()
}

function startCreateGroup() {
  editingGroup.value = null
  Object.assign(groupForm, { id: '', name: '', kind: 'standard', requiredDays: 22, workdays: [], holidays: [], memberCount: 0 })
}

function startEditGroup(group: RuleGroup) {
  editingGroup.value = group
  Object.assign(groupForm, group)
}

async function saveGroup() {
  if (!groupForm.name) {
    error.value = '请填写分组名称'
    return
  }
  if (editingGroup.value) {
    await api.ruleGroups.update({ ...groupForm })
    notice.value = '考勤分组已更新'
  } else {
    await api.ruleGroups.create({ ...groupForm })
    notice.value = '考勤分组已新增'
  }
  editingGroup.value = null
  await loadAll()
}

function groupName(id: string) {
  return groups.value.find(group => group.id === id)?.name || id || '未分组'
}

function formatDate(value: string) {
  if (!value) return '—'
  return value.slice(0, 10)
}

onMounted(loadAll)
</script>

<template>
  <div class="appShell">
    <aside class="sidebar">
      <div>
        <div class="logo">江湖考勤</div>
        <div class="logoSub">HR attendance workspace</div>
      </div>
      <nav class="toolNav">
        <button class="toolBtn active">
          <span class="navIcon">勤</span>
          <span><strong>人事考勤</strong><small>月报、统计、花名册</small></span>
        </button>
        <button class="toolBtn ghost" disabled>
          <span class="navIcon">财</span>
          <span><strong>财务小工具</strong><small>待接入</small></span>
        </button>
      </nav>
      <div class="sideMeta">当前用户：陈丽钦<br />权限：人力行政部 / 管理员</div>
    </aside>

    <main class="main">
      <header class="topbar">
        <div>
          <h1>人事考勤</h1>
          <p>按月导入、调整、生成和归档。数据已从单页原型迁移到前后端接口。</p>
        </div>
        <button class="primary" type="button" @click="loadAll">刷新数据</button>
      </header>

      <section class="metrics">
        <article class="metric blue"><span>月报月份</span><strong>{{ dashboard?.monthCount ?? 0 }}</strong></article>
        <article class="metric orange"><span>普通统计人数</span><strong>{{ dashboard?.regularPeople ?? 0 }}</strong></article>
        <article class="metric yellow"><span>直播/特殊人工</span><strong>{{ dashboard?.specialPeople ?? 0 }}</strong></article>
        <article class="metric lavender"><span>无需统计</span><strong>{{ dashboard?.noStatsPeople ?? 0 }}</strong></article>
      </section>

      <div v-if="error" class="alert error">{{ error }}</div>
      <div v-if="notice" class="alert success">{{ notice }}</div>
      <div v-if="loading" class="alert">加载中...</div>

      <div class="tabs">
        <button v-for="tab in tabs" :key="tab.key" :class="{ active: activeTab === tab.key }" type="button" @click="activeTab = tab.key">
          {{ tab.label }}
        </button>
      </div>

      <section v-if="activeTab === 'reports'" class="panel">
        <div class="panelHead">
          <div>
            <h2>月报数据</h2>
            <p>每月一条导入记录，详情中展示人员月报明细。</p>
          </div>
          <button type="button" @click="detailReport && openDetails(detailReport)">查看当前明细</button>
        </div>
        <div class="monthList">
          <article v-for="report in reports" :key="report.id" class="monthRow">
            <div>
              <strong>{{ report.month }} 总部打卡月报</strong>
              <span>{{ report.fileName }} · {{ formatDate(report.importedAt) }}</span>
            </div>
            <div><small>月报人数</small><b>{{ report.people }}</b></div>
            <div><small>迟到次数</small><b>{{ report.lateCount }}</b></div>
            <div><small>缺卡次数</small><b>{{ report.missingCount }}</b></div>
            <div><small>补卡次数</small><b>{{ report.patchCount }}</b></div>
            <div class="rowActions">
              <button class="primary" type="button" @click="generate(report)">生成统计</button>
              <button type="button" @click="openDetails(report)">查看详情</button>
            </div>
          </article>
        </div>

        <div v-if="detailReport" class="detailBlock">
          <h3>{{ detailReport.month }} 月报明细</h3>
          <div class="tableWrap">
            <table>
              <thead>
                <tr><th>姓名</th><th>账号</th><th>所属规则</th><th>应出勤</th><th>实际出勤</th><th>迟到</th><th>缺卡</th><th>补卡</th><th>扣款天数</th></tr>
              </thead>
              <tbody>
                <tr v-for="item in details" :key="item.id">
                  <td>{{ item.name }}</td><td>{{ item.account }}</td><td>{{ item.rule }}</td><td>{{ item.requiredDays }}</td><td>{{ item.actualDays }}</td><td>{{ item.lateCount }}</td><td>{{ item.missingPunch }}</td><td>{{ item.patchCount }}</td><td>{{ item.deductDays }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </section>

      <section v-if="activeTab === 'statistics'" class="panel">
        <div class="panelHead"><div><h2>考勤统计</h2><p>按月按考勤分组生成统计，一组一条数据。</p></div></div>
        <div class="tableWrap">
          <table>
            <thead><tr><th>月份</th><th>分组</th><th>人数</th><th>满勤</th><th>迟到</th><th>缺卡</th><th>扣款天数</th><th>生成时间</th></tr></thead>
            <tbody>
              <tr v-for="item in statistics" :key="item.id">
                <td>{{ item.month }}</td><td>{{ item.groupName }}</td><td>{{ item.people }}</td><td>{{ item.fullPeople }}</td><td>{{ item.lateCount }}</td><td>{{ item.missingCount }}</td><td>{{ item.deductDays }}</td><td>{{ formatDate(item.generatedAt) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section v-if="activeTab === 'special'" class="panel">
        <div class="panelHead"><div><h2>直播/特殊考勤</h2><p>直播和特殊人工独立成池，不混入普通考勤统计。</p></div></div>
        <div class="tableWrap">
          <table>
            <thead><tr><th>姓名</th><th>账号</th><th>所属规则</th><th>应出勤</th><th>实际出勤</th><th>迟到</th><th>缺卡</th><th>扣款天数</th></tr></thead>
            <tbody>
              <tr v-for="item in specialDetails" :key="item.id">
                <td>{{ item.name }}</td><td>{{ item.account }}</td><td>{{ item.rule }}</td><td>{{ item.requiredDays }}</td><td>{{ item.actualDays }}</td><td>{{ item.lateCount }}</td><td>{{ item.missingPunch }}</td><td>{{ item.deductDays }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section v-if="activeTab === 'roster'" class="panel">
        <div class="panelHead">
          <div><h2>花名册维护</h2><p>可维护离职时间、无需统计、人员类型和考勤分组。</p></div>
          <button class="primary" type="button" @click="startCreateEmployee">新增员工</button>
        </div>
        <form class="formGrid" @submit.prevent="saveEmployee">
          <input v-model="employeeForm.name" placeholder="姓名" />
          <input v-model="employeeForm.account" placeholder="账号" />
          <input v-model="employeeForm.department" placeholder="部门" />
          <input v-model="employeeForm.position" placeholder="职位" />
          <select v-model="employeeForm.personType"><option>普通员工</option><option>领导层</option><option>直播/特殊人工</option></select>
          <select v-model="employeeForm.attendanceGroup">
            <option v-for="group in groups" :key="group.id" :value="group.id">{{ group.name }}</option>
          </select>
          <input v-model="employeeForm.joinDate" type="date" />
          <input v-model="employeeForm.leaveDate" type="date" />
          <label class="check"><input v-model="employeeForm.noStats" type="checkbox" /> 无需统计</label>
          <button class="primary" type="submit">{{ editingEmployee ? '保存员工' : '新增员工' }}</button>
        </form>
        <div class="tableWrap">
          <table>
            <thead><tr><th>姓名</th><th>账号</th><th>状态</th><th>人员类型</th><th>考勤分组</th><th>无需统计</th><th>部门</th><th>离职日期</th><th>操作</th></tr></thead>
            <tbody>
              <tr v-for="item in sortedRoster" :key="item.id">
                <td>{{ item.name }}</td><td>{{ item.account }}</td><td>{{ item.status }}</td><td>{{ item.personType }}</td><td>{{ groupName(item.attendanceGroup) }}</td><td>{{ item.noStats ? '是' : '否' }}</td><td>{{ item.department }}</td><td>{{ item.leaveDate || '—' }}</td><td><button type="button" @click="startEditEmployee(item)">编辑</button></td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section v-if="activeTab === 'rules'" class="panel">
        <div class="panelHead">
          <div><h2>考勤规则</h2><p>先管理分组，再在花名册中选择人员归属分组。</p></div>
          <button class="primary" type="button" @click="startCreateGroup">新增分组</button>
        </div>
        <form class="formGrid compact" @submit.prevent="saveGroup">
          <input v-model="groupForm.name" placeholder="分组名称" />
          <select v-model="groupForm.kind"><option value="standard">普通</option><option value="leadership">领导层</option><option value="special">直播/特殊</option><option value="excluded">无需统计</option></select>
          <input v-model.number="groupForm.requiredDays" type="number" min="0" step="0.5" placeholder="应上班天数" />
          <button class="primary" type="submit">{{ editingGroup ? '保存分组' : '新增分组' }}</button>
        </form>
        <div class="groupGrid">
          <article v-for="group in groups" :key="group.id" class="groupCard">
            <span>{{ group.kind }}</span>
            <strong>{{ group.name }}</strong>
            <p>{{ group.memberCount }} 人 · 应出勤 {{ group.requiredDays }} 天</p>
            <button type="button" @click="startEditGroup(group)">编辑分组</button>
          </article>
        </div>
      </section>
    </main>
  </div>
</template>
