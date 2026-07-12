<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import AppIcon from '../components/ui/AppIcon.vue'
import AppInput from '../components/ui/AppInput.vue'
import AppButton from '../components/ui/AppButton.vue'

const auth = useAuthStore()
const router = useRouter()

const email = ref('')
const password = ref('')
const error = ref('')

async function submit() {
  error.value = ''
  try {
    await auth.login(email.value.trim(), password.value)
    router.push('/')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось войти'
  }
}

const DEMO = [
  { label: 'Студент', email: 'applicant@teenteched.test', password: 'Applicant1234!' },
  { label: 'Ментор', email: 'mentor@teenteched.test', password: 'Mentor1234!' },
  { label: 'Админ', email: 'admin@teenteched.test', password: 'Admin1234!' },
]

function fill(d: { email: string; password: string }) {
  email.value = d.email
  password.value = d.password
}
</script>

<template>
  <div class="relative grid min-h-screen place-items-center overflow-hidden px-4">
    <!-- фоновые акценты -->
    <div class="pointer-events-none absolute -left-40 -top-40 h-96 w-96 rounded-full bg-accent/5 blur-3xl" />
    <div class="pointer-events-none absolute -bottom-40 -right-40 h-96 w-96 rounded-full bg-accent/5 blur-3xl" />

    <div class="fade-in w-full max-w-md">
      <div class="mb-8 flex items-center justify-center gap-3">
        <div class="grid h-11 w-11 place-items-center rounded-xl bg-accent">
          <AppIcon name="grad" :size="26" :stroke-width="2.2" class="text-black" />
        </div>
        <div>
          <h1 class="font-display text-xl font-black tracking-wider">TEENTECHED</h1>
          <span class="block text-[10px] uppercase tracking-[.22em] text-muted">Education Hub</span>
        </div>
      </div>

      <div class="rounded-card border border-line bg-panel p-7">
        <div class="mb-1 font-display text-[11px] uppercase tracking-[.24em] text-accent">Рабочее пространство</div>
        <h2 class="mb-6 font-display text-3xl font-black leading-tight">
          Вход в <span class="text-accent">платформу</span>
        </h2>

        <form class="flex flex-col gap-4" @submit.prevent="submit">
          <AppInput v-model="email" label="Email" type="email" placeholder="you@teenteched.test" required autocomplete="username" />
          <AppInput v-model="password" label="Пароль" type="password" placeholder="••••••••" required autocomplete="current-password" />
          <p v-if="error" class="rounded-xl border border-danger/40 bg-danger/10 px-4 py-2.5 text-[12.5px] text-danger">
            {{ error }}
          </p>
          <AppButton type="submit" :disabled="auth.loading" class="mt-1 w-full">
            {{ auth.loading ? 'Входим…' : 'Войти' }}
            <AppIcon name="arrowRight" :size="16" />
          </AppButton>
        </form>
      </div>

      <div class="mt-5 rounded-card border border-line bg-panel/60 p-4">
        <div class="mb-2.5 text-center text-[10px] uppercase tracking-[.2em] text-muted2">Демо-аккаунты</div>
        <div class="flex gap-2">
          <button
            v-for="d in DEMO"
            :key="d.email"
            class="flex-1 rounded-lg border border-line bg-panel px-2 py-2 text-[11px] font-bold text-muted transition hover:border-accent-dim hover:text-accent"
            @click="fill(d)"
          >
            {{ d.label }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
