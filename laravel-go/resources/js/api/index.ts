import { get, post } from './http'
import type {
  DashboardData,
  Host,
  LoginResult,
  PageData,
  Process,
  Project,
  Task,
  TaskLog,
  User,
} from './types'

export const userApi = {
  login: (username: string, password: string) =>
    post<LoginResult>('/user/login', { username, password }),
  list: (params: Record<string, any>) => get<PageData<User>>('/user', params),
  detail: (id: number) => get<User | null>(`/user/${id}`),
  store: (data: Record<string, any>) => post<void>('/user/store', data),
  remove: (id: number) => post<void>(`/user/remove/${id}`),
  enable: (id: number) => post<void>(`/user/enable/${id}`),
  disable: (id: number) => post<void>(`/user/disable/${id}`),
  editPassword: (id: number, data: Record<string, any>) =>
    post<void>(`/user/editPassword/${id}`, data),
  editMyPassword: (data: Record<string, any>) => post<void>('/user/editMyPassword', data),
}

export const taskApi = {
  list: (params: Record<string, any>) => get<PageData<Task>>('/task', params),
  detail: (id: number) => get<Task | null>(`/task/${id}`),
  store: (data: Record<string, any>) => post<void>('/task/store', data),
  remove: (id: number) => post<void>(`/task/remove/${id}`),
  enable: (id: number) => post<void>(`/task/enable/${id}`),
  disable: (id: number) => post<void>(`/task/disable/${id}`),
  run: (id: number) => get<void>(`/task/run/${id}`),
  logs: (params: Record<string, any>) => get<PageData<TaskLog>>('/task/log', params),
  clearLogs: (data: Record<string, any>) => post<void>('/task/log/clear', data),
  stopLog: (id: number, taskId: number) => post<void>(`/task/log/stop?id=${id}&task_id=${taskId}`),
}

export const hostApi = {
  list: (params: Record<string, any>) => get<PageData<Host>>('/host', params),
  all: () => get<Host[]>('/host/all'),
  detail: (id: number) => get<Host | null>(`/host/${id}`),
  store: (data: Record<string, any>) => post<void>('/host/store', data),
  remove: (id: number) => post<void>(`/host/remove/${id}`),
  ping: (id: number) => get<void>(`/host/ping/${id}`),
}

export const projectApi = {
  list: (params: Record<string, any>) =>
    get<{ total: number; projects: Project[] }>('/project', params),
  all: () => get<{ projects: Project[] }>('/project/all'),
  store: (data: Record<string, any>) => post<void>('/project', data),
}

export const processApi = {
  list: (params: Record<string, any>) => get<PageData<Process>>('/process', params),
  detail: (id: number) => get<Process>(`/process/${id}`),
  store: (data: Record<string, any>) => post<void>('/process/store', data),
  start: (id: number) => post<void>(`/process/start/${id}`),
  stop: (id: number) => post<void>(`/process/stop/${id}`),
  restart: (id: number) => post<void>(`/process/restart/${id}`),
  enable: (id: number) => post<void>(`/process/enable/${id}`),
  disable: (id: number) => post<void>(`/process/disable/${id}`),
}

export const systemApi = {
  setting: () => get<Record<string, string>>('/system/setting'),
  updateSetting: (data: Record<string, any>) => post<void>('/system/setting', data),
  loginLogs: (params: Record<string, any>) => get<PageData<any>>('/system/login-log', params),
  mail: () => get<Record<string, any>>('/system/mail'),
  updateMail: (data: Record<string, any>) => post<void>('/system/mail/update', data),
  ldap: () => get<Record<string, string>>('/system/ldap'),
  updateLdap: (data: Record<string, any>) => post<void>('/system/ldap/update', data),
}

export const dashboardApi = {
  index: () => get<DashboardData>('/dashboard'),
}

export const installApi = {
  status: () => get<boolean>('/install/status'),
}
