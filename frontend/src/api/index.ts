// Типизированные вызовы API. КОНТРАКТ: пути и формы тел должны совпадать с backend.
import { get, post, patch, put, del, requestForm, downloadFile } from './http'
import type {
  User, Country, University, Roadmap, RoadmapDetail, Task, Subtask, Stage,
  Meeting, Attachment, Credential, Conversation, Message, Notification,
  Contact, DashboardData, StudentSummary, RoadmapTemplate, TemplateDetail,
  TaskStatus, TaskPriority, TaskAudience, Degree, AttachmentCategory,
} from './types'

export const api = {
  // --- auth / профиль ---
  login: (email: string, password: string) =>
    post<{ token: string; user: User }>('/api/auth/login', { email, password }),
  me: () => get<User>('/api/auth/me'),
  updateProfile: (data: Partial<Pick<User, 'firstName' | 'lastName' | 'phone' | 'birthDate' | 'address' | 'email'>>) =>
    patch<User>('/api/profile', data),

  // --- общее ---
  dashboard: () => get<DashboardData>('/api/dashboard'),
  countries: () => get<Country[]>('/api/countries'),
  universities: (params?: { countryId?: string; q?: string; grants?: boolean }) => {
    const qs = new URLSearchParams()
    if (params?.countryId) qs.set('countryId', params.countryId)
    if (params?.q) qs.set('q', params.q)
    if (params?.grants) qs.set('grants', 'true')
    const s = qs.toString()
    return get<University[]>(`/api/universities${s ? '?' + s : ''}`)
  },
  contacts: () => get<Contact[]>('/api/contacts'),

  // --- roadmap ---
  roadmaps: () => get<Roadmap[]>('/api/roadmaps'),
  roadmap: (id: string) => get<RoadmapDetail>(`/api/roadmaps/${id}`),
  updateStage: (id: string, data: { status: TaskStatus }) =>
    patch<Stage>(`/api/stages/${id}`, data),

  // --- задачи ---
  tasks: (params?: { roadmapId?: string; audience?: TaskAudience; assignee?: 'me' }) => {
    const qs = new URLSearchParams()
    if (params?.roadmapId) qs.set('roadmapId', params.roadmapId)
    if (params?.audience) qs.set('audience', params.audience)
    if (params?.assignee) qs.set('assignee', params.assignee)
    const s = qs.toString()
    return get<Task[]>(`/api/tasks${s ? '?' + s : ''}`)
  },
  createTask: (data: {
    stageId: string; title: string; description?: string; assigneeId?: string
    priority?: TaskPriority; audience?: TaskAudience; dueDate?: string | null
  }) => post<Task>('/api/tasks', data),
  updateTask: (id: string, data: Partial<{
    title: string; description: string; assigneeId: string | null
    priority: TaskPriority; audience: TaskAudience; status: TaskStatus; dueDate: string | null
  }>) => patch<Task>(`/api/tasks/${id}`, data),
  deleteTask: (id: string) => del<void>(`/api/tasks/${id}`),
  createSubtask: (taskId: string, title: string) =>
    post<Subtask>(`/api/tasks/${taskId}/subtasks`, { title }),
  updateSubtask: (id: string, data: Partial<{ title: string; isDone: boolean }>) =>
    patch<Subtask>(`/api/subtasks/${id}`, data),
  deleteSubtask: (id: string) => del<void>(`/api/subtasks/${id}`),

  // --- встречи ---
  meetings: (params?: { from?: string; to?: string }) => {
    const qs = new URLSearchParams()
    if (params?.from) qs.set('from', params.from)
    if (params?.to) qs.set('to', params.to)
    const s = qs.toString()
    return get<Meeting[]>(`/api/meetings${s ? '?' + s : ''}`)
  },
  createMeeting: (data: {
    applicantId: string; title: string; description?: string
    startsAt: string; endsAt: string; meetingLink?: string
  }) => post<Meeting>('/api/meetings', data),
  updateMeeting: (id: string, data: Partial<{
    title: string; description: string; startsAt: string; endsAt: string
    meetingLink: string; recordingUrl: string; transcriptUrl: string
    status: 'scheduled' | 'completed' | 'cancelled'
  }>) => patch<Meeting>(`/api/meetings/${id}`, data),
  deleteMeeting: (id: string) => del<void>(`/api/meetings/${id}`),

  // --- вложения ---
  attachments: (ownerId?: string) =>
    get<Attachment[]>(`/api/attachments${ownerId ? '?ownerId=' + ownerId : ''}`),
  uploadAttachment: (file: File, opts: { title?: string; category?: AttachmentCategory; ownerId?: string }) => {
    const form = new FormData()
    form.set('file', file)
    if (opts.title) form.set('title', opts.title)
    if (opts.category) form.set('category', opts.category)
    if (opts.ownerId) form.set('ownerId', opts.ownerId)
    return requestForm<Attachment>('/api/attachments', form)
  },
  addLink: (data: { title: string; url: string; ownerId?: string }) =>
    post<Attachment>('/api/attachments', { kind: 'link', category: 'link', ...data }),
  downloadAttachment: (a: { id: string; title: string }) =>
    downloadFile(`/api/attachments/${a.id}/download`, a.title),
  deleteAttachment: (id: string) => del<void>(`/api/attachments/${id}`),

  // --- учётные данные вузов ---
  credentials: (applicantId?: string) =>
    get<Credential[]>(`/api/credentials${applicantId ? '?applicantId=' + applicantId : ''}`),
  createCredential: (data: {
    applicantId?: string; universityId?: string | null
    portalName: string; login: string; password: string; notes?: string
  }) => post<Credential>('/api/credentials', data),
  updateCredential: (id: string, data: Partial<{
    universityId: string | null; portalName: string; login: string; password: string; notes: string
  }>) => patch<Credential>(`/api/credentials/${id}`, data),
  deleteCredential: (id: string) => del<void>(`/api/credentials/${id}`),
  revealCredential: (id: string) => get<{ password: string }>(`/api/credentials/${id}/reveal`),

  // --- чаты ---
  conversations: () => get<Conversation[]>('/api/conversations'),
  createConversation: (data: { type: 'direct' | 'group'; memberIds: string[]; title?: string }) =>
    post<Conversation>('/api/conversations', data),
  messages: (conversationId: string, before?: string) =>
    get<Message[]>(`/api/conversations/${conversationId}/messages${before ? '?before=' + encodeURIComponent(before) : ''}`),
  sendMessage: (conversationId: string, body: string) =>
    post<Message>(`/api/conversations/${conversationId}/messages`, { body }),
  markRead: (conversationId: string) =>
    post<void>(`/api/conversations/${conversationId}/read`),

  // --- уведомления ---
  notifications: () => get<Notification[]>('/api/notifications'),
  markAllNotificationsRead: () => post<void>('/api/notifications/read-all'),

  // --- ментор ---
  mentorStudents: () => get<StudentSummary[]>('/api/mentor/students'),

  // --- админ ---
  users: (params?: { role?: string; q?: string; active?: 'true' | 'false' }) => {
    const qs = new URLSearchParams()
    if (params?.role) qs.set('role', params.role)
    if (params?.q) qs.set('q', params.q)
    if (params?.active) qs.set('active', params.active)
    const s = qs.toString()
    return get<User[]>(`/api/users${s ? '?' + s : ''}`)
  },
  createUser: (data: {
    email: string; password: string; role: string
    firstName: string; lastName: string; phone?: string
  }) => post<User>('/api/users', data),
  updateUser: (id: string, data: Partial<{
    firstName: string; lastName: string; phone: string; role: string; isActive: boolean
  }>) => patch<User>(`/api/users/${id}`, data),
  assignMentor: (applicantId: string, mentorId: string) =>
    post<void>(`/api/users/${applicantId}/assign-mentor`, { mentorId }),

  templates: () => get<RoadmapTemplate[]>('/api/templates'),
  template: (id: string) => get<TemplateDetail>(`/api/templates/${id}`),
  createTemplate: (data: { name: string; countryId: string; degree: Degree; year: number; description?: string }) =>
    post<RoadmapTemplate>('/api/templates', data),
  updateTemplate: (id: string, data: Partial<{ name: string; countryId: string; degree: Degree; year: number; description: string }>) =>
    patch<RoadmapTemplate>(`/api/templates/${id}`, data),
  deleteTemplate: (id: string) => del<void>(`/api/templates/${id}`),
  putTemplateStructure: (id: string, stages: Array<{
    name: string; description?: string
    tasks: Array<{ title: string; description?: string; priority: TaskPriority; audience: TaskAudience; dueOffsetDays?: number | null }>
  }>) => put<TemplateDetail>(`/api/templates/${id}/structure`, { stages }),
  assignTemplate: (id: string, data: { applicantId: string; mentorId?: string }) =>
    post<Roadmap>(`/api/templates/${id}/assign`, data),
}
