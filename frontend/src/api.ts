import type { Dashboard, Employee, MonthlyDetail, MonthlyReport, RuleGroup, Statistic } from './types'

const API_BASE = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api'

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers)
  if (!headers.has('Content-Type') && options.body) {
    headers.set('Content-Type', 'application/json')
  }
  const response = await fetch(`${API_BASE}${path}`, { ...options, headers })
  if (!response.ok) {
    const message = await response.text()
    throw new Error(message || `Request failed: ${response.status}`)
  }
  return response.json() as Promise<T>
}

export const api = {
  dashboard: () => request<Dashboard>('/dashboard'),
  roster: {
    list: () => request<Employee[]>('/roster'),
    create: (employee: Employee) => request<Employee>('/roster', { method: 'POST', body: JSON.stringify(employee) }),
    update: (employee: Employee) => request<Employee>(`/roster/${encodeURIComponent(employee.id)}`, { method: 'PUT', body: JSON.stringify(employee) }),
  },
  monthlyReports: {
    list: () => request<MonthlyReport[]>('/monthly-reports'),
    details: (id: string) => request<MonthlyDetail[]>(`/monthly-reports/${encodeURIComponent(id)}/details`),
    generate: (id: string) => request<Statistic[]>(`/monthly-reports/${encodeURIComponent(id)}/generate`, { method: 'POST' }),
  },
  statistics: {
    list: () => request<Statistic[]>('/statistics'),
  },
  ruleGroups: {
    list: () => request<RuleGroup[]>('/rule-groups'),
    create: (group: RuleGroup) => request<RuleGroup>('/rule-groups', { method: 'POST', body: JSON.stringify(group) }),
    update: (group: RuleGroup) => request<RuleGroup>(`/rule-groups/${encodeURIComponent(group.id)}`, { method: 'PUT', body: JSON.stringify(group) }),
  },
}
