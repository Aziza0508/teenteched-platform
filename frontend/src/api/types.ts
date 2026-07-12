// Типы данных платформы. КОНТРАКТ: backend возвращает JSON ровно в этих формах
// (camelCase). Даты — ISO-строки; дата без времени — 'YYYY-MM-DD'.

export type Role = 'super_admin' | 'admin' | 'mentor' | 'applicant'
export type TaskStatus = 'planned' | 'in_progress' | 'done'
export type TaskPriority = 'required' | 'recommended' | 'optional'
export type TaskAudience = 'applicant' | 'coordinator'
export type Degree = 'bachelors' | 'masters'

export interface User {
  id: string
  email: string
  role: Role
  firstName: string
  lastName: string
  phone: string
  birthDate: string | null
  address: string
  avatarColor: string
  isActive: boolean
  createdAt: string
}

export interface Country {
  id: string
  code: string
  name: string
  flagEmoji: string
  flagUrl: string
}

export interface University {
  id: string
  countryId: string
  name: string
  city: string
  description: string
  website: string
  worldRanking: number | null
  tuitionRange: string
  hasGrants: boolean
}

export interface Progress {
  total: number
  done: number
  percent: number
}

export interface Roadmap {
  id: string
  applicantId: string
  applicantName: string
  mentorId: string | null
  mentorName: string
  name: string
  degree: Degree
  year: number
  status: 'active' | 'archived'
  country: Country
  progress: Progress
  createdAt: string
}

export interface Subtask {
  id: string
  taskId: string
  title: string
  isDone: boolean
  position: number
}

export interface Task {
  id: string
  stageId: string
  roadmapId: string
  title: string
  description: string
  assigneeId: string | null
  assigneeName: string
  priority: TaskPriority
  audience: TaskAudience
  status: TaskStatus
  dueDate: string | null
  position: number
  subtasks: Subtask[]
  stageName: string
  createdAt: string
}

export interface Stage {
  id: string
  roadmapId: string
  name: string
  description: string
  position: number
  status: TaskStatus
  tasks: Task[]
}

export interface RoadmapDetail {
  roadmap: Roadmap
  stages: Stage[]
}

export interface Meeting {
  id: string
  applicantId: string
  applicantName: string
  mentorId: string
  mentorName: string
  title: string
  description: string
  startsAt: string
  endsAt: string
  meetingLink: string
  recordingUrl: string
  transcriptUrl: string
  status: 'scheduled' | 'completed' | 'cancelled'
}

export type AttachmentCategory =
  | 'essay' | 'passport' | 'transcript' | 'motivation' | 'recommendation' | 'link' | 'other'

export interface Attachment {
  id: string
  ownerId: string
  uploadedBy: string | null
  uploadedByName: string
  kind: 'file' | 'link'
  title: string
  category: AttachmentCategory
  url: string
  mimeType: string
  sizeBytes: number
  createdAt: string
}

// Пароль никогда не приходит в списке — только через reveal().
export interface Credential {
  id: string
  applicantId: string
  universityId: string | null
  universityName: string
  portalName: string
  login: string
  notes: string
  createdAt: string
}

export interface ConversationMember {
  id: string
  name: string
  avatarColor: string
  role: Role
}

export interface Message {
  id: string
  conversationId: string
  senderId: string
  senderName: string
  body: string
  createdAt: string
}

export interface Conversation {
  id: string
  type: 'direct' | 'group'
  title: string
  members: ConversationMember[]
  lastMessage: Message | null
  unreadCount: number
}

export interface Notification {
  id: string
  kind: string
  title: string
  body: string
  link: string
  isRead: boolean
  createdAt: string
}

export interface Contact {
  id: string
  name: string
  role: Role
  avatarColor: string
}

// Дашборд: универсальная форма под все роли.
export interface StatItem {
  key: string
  icon: 'task' | 'cal' | 'users' | 'bell' | 'map' | 'file' | 'chat'
  label: string
  value: string
  sub: string
  warn?: boolean
}

export interface DashboardData {
  stats: StatItem[]
  upcomingTasks: Task[]
  upcomingMeetings: Meeting[]
}

export interface StudentSummary {
  student: User
  roadmap: Roadmap | null
  openTasks: number
  nextMeeting: Meeting | null
}

export interface TemplateTask {
  id: string
  stageId: string
  title: string
  description: string
  priority: TaskPriority
  audience: TaskAudience
  dueOffsetDays: number | null
  position: number
}

export interface TemplateStage {
  id: string
  templateId: string
  name: string
  description: string
  position: number
  tasks: TemplateTask[]
}

export interface RoadmapTemplate {
  id: string
  name: string
  country: Country
  degree: Degree
  year: number
  description: string
  stagesCount: number
  tasksCount: number
  createdAt: string
}

export interface TemplateDetail {
  template: RoadmapTemplate
  stages: TemplateStage[]
}

// События WebSocket
export interface WsEvent {
  event: 'message.new' | 'notification.new'
  payload: unknown
}
