export interface Host {
  id: number
  name: string
  alias: string
  port: number
  remark: string
}

export interface Project {
  id: number
  name: string
  code: string
  remark: string
  hosts?: Host[]
  created_at?: string
  updated_at?: string
}

export interface Task {
  id: number
  name: string
  level: number
  dependency_task_id: string
  dependency_status: number
  spec: string
  protocol: number
  command: string
  http_method: number
  timeout: number
  multi: number
  retry_times: number
  retry_interval: number
  notify_status: number
  notify_type: number
  notify_receiver_id: string
  notify_keyword: string
  tag: string
  remark: string
  status: number
  project_id: number
  created: string
  hosts: Host[]
  next_run_time: string
}

export interface TaskLog {
  id: number
  task_id: number
  name: string
  spec: string
  protocol: number
  command: string
  timeout: number
  retry_times: number
  hostname: string
  start_time: string
  end_time: string
  status: number
  result: string
  total_time: number
}

export interface ProcessWorker {
  id: number
  host_id: number
  process_id: number
  pid: number
  is_valid: number
  state: number
  created_at: string
  start_at: string
  last_check_at: string
}

export interface Process {
  id: number
  name: string
  command: string
  status: number
  tag: string
  project_id: number
  num_proc: number
  auto_start: number
  auth_restart: number
  enable: number
  log_file: string
  created: string
  workers: ProcessWorker[]
  hosts: Host[]
}

export interface User {
  id: number
  name: string
  email: string
  source: string
  created: string
  updated: string
  is_admin: number
  status: number
}

export interface PageData<T> {
  total: number
  data: T[]
}

export interface DashboardData {
  totalGroup: Record<string, number>
  activeUsers: { username: string; count: number }[]
  projectTasks: { name: string; value: number }[]
  projectNewX: string[]
  projectNewCharts: any[]
}

export interface LoginResult {
  token: string
  uid: number
  username: string
  is_admin: number
}
