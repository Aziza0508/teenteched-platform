import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '../stores/auth'

// meta.roles — кому доступен маршрут; отсутствие — всем авторизованным.
const routes: RouteRecordRaw[] = [
  { path: '/login', name: 'login', component: () => import('../pages/LoginPage.vue'), meta: { public: true } },
  {
    path: '/',
    component: () => import('../layouts/AppLayout.vue'),
    children: [
      { path: '', name: 'dashboard', component: () => import('../pages/DashboardPage.vue') },
      { path: 'roadmap', name: 'roadmap', component: () => import('../pages/RoadmapPage.vue') },
      { path: 'tasks', name: 'tasks', component: () => import('../pages/TasksPage.vue') },
      { path: 'meetings', name: 'meetings', component: () => import('../pages/MeetingsPage.vue') },
      { path: 'attachments', name: 'attachments', component: () => import('../pages/AttachmentsPage.vue') },
      { path: 'chat', name: 'chat', component: () => import('../pages/ChatPage.vue') },
      { path: 'universities', name: 'universities', component: () => import('../pages/UniversitiesPage.vue') },
      { path: 'profile', name: 'profile', component: () => import('../pages/ProfilePage.vue') },
      { path: 'notifications', name: 'notifications', component: () => import('../pages/NotificationsPage.vue') },
      {
        path: 'students', name: 'students',
        component: () => import('../pages/mentor/StudentsPage.vue'),
        meta: { roles: ['mentor'] },
      },
      {
        path: 'students/:id', name: 'student-detail',
        component: () => import('../pages/mentor/StudentDetailPage.vue'),
        meta: { roles: ['mentor', 'admin', 'super_admin'] },
      },
      {
        path: 'admin/users', name: 'admin-users',
        component: () => import('../pages/admin/UsersPage.vue'),
        meta: { roles: ['admin', 'super_admin'] },
      },
      {
        path: 'admin/templates', name: 'admin-templates',
        component: () => import('../pages/admin/TemplatesPage.vue'),
        meta: { roles: ['admin', 'super_admin'] },
      },
    ],
  },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

export const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  await auth.restore()
  if (to.meta.public) {
    return auth.isAuthed ? '/' : true
  }
  if (!auth.isAuthed) return '/login'
  const roles = to.meta.roles as string[] | undefined
  if (roles && !roles.includes(auth.role!)) return '/'
  return true
})
