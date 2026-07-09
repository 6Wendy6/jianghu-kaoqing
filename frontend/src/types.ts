export interface Dashboard {
  monthCount: number
  regularPeople: number
  specialPeople: number
  noStatsPeople: number
  statisticsCount: number
  ruleGroupCount: number
  lastStateUpdated: string
}

export interface Employee {
  id: string
  name: string
  account: string
  department: string
  position: string
  personType: string
  attendanceGroup: string
  noStats: boolean
  joinDate: string
  leaveDate: string
  status: string
}

export interface MonthlyReport {
  id: string
  month: string
  fileName: string
  importedAt: string
  people: number
  lateCount: number
  missingCount: number
  patchCount: number
  summary: {
    fullAttendance: number
    deductDays: number
    specialPeople: number
    noStatsPeople: number
  }
}

export interface MonthlyDetail {
  id: string
  name: string
  account: string
  rule: string
  requiredDays: number
  actualDays: number
  lateCount: number
  missingPunch: number
  patchCount: number
  personalLeave: number
  deductDays: number
  fullAttendance: boolean
  personType: string
  attendanceGroup: string
}

export interface RuleGroup {
  id: string
  name: string
  kind: string
  requiredDays: number
  workdays: string[]
  holidays: string[]
  memberCount: number
}

export interface Statistic {
  id: string
  month: string
  generatedAt: string
  groupId: string
  groupName: string
  people: number
  fullPeople: number
  lateCount: number
  missingCount: number
  deductDays: number
}
