<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { api } from '../api'
import { useAuthStore } from '../stores/auth'
import AppButton from '../components/ui/AppButton.vue'
import AppIcon from '../components/ui/AppIcon.vue'
import AppInput from '../components/ui/AppInput.vue'
import Avatar from '../components/ui/Avatar.vue'
import { fmtDate } from '../utils/format'

const auth = useAuthStore()

const firstName = ref('')
const lastName = ref('')
const email = ref('')
const phone = ref('')
const birthDate = ref('') // input type=date не принимает null — приводим к ''
const address = ref('')

const saving = ref(false)
const saved = ref(false)
const error = ref('')
let savedTimer: ReturnType<typeof setTimeout> | undefined

function fillFromUser() {
  const u = auth.user
  if (!u) return
  firstName.value = u.firstName
  lastName.value = u.lastName
  email.value = u.email
  phone.value = u.phone
  birthDate.value = u.birthDate ?? ''
  address.value = u.address
}

onMounted(fillFromUser)
onBeforeUnmount(() => clearTimeout(savedTimer))

async function save() {
  saving.value = true
  saved.value = false
  error.value = ''
  clearTimeout(savedTimer)
  try {
    const updated = await api.updateProfile({
      firstName: firstName.value.trim(),
      lastName: lastName.value.trim(),
      email: email.value.trim(),
      phone: phone.value.trim(),
      birthDate: birthDate.value || null,
      address: address.value.trim(),
    })
    auth.user = updated
    saved.value = true
    savedTimer = setTimeout(() => (saved.value = false), 4000)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось сохранить профиль'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="fade-in">
    <!-- Заголовок -->
    <div class="mb-6">
      <div class="mb-2 font-display text-[11px] uppercase tracking-[.24em] text-accent">Аккаунт</div>
      <h2 class="font-display text-3xl font-black">Профиль</h2>
    </div>

    <div v-if="auth.user" class="grid grid-cols-1 items-start gap-4 lg:grid-cols-[300px_1fr]">
      <!-- Карточка пользователя -->
      <div class="rounded-card border border-line bg-panel p-6 text-center">
        <Avatar :name="auth.fullName || '?'" :color="auth.user.avatarColor" :size="72" class="mx-auto" />
        <div class="mt-4 font-display text-lg font-extrabold leading-snug">{{ auth.fullName }}</div>
        <span class="mt-2.5 inline-block rounded-full bg-accent/15 px-3.5 py-1 text-[11px] font-bold text-accent">
          {{ auth.roleTitle }}
        </span>
        <div class="mt-3 break-all text-xs text-muted">{{ auth.user.email }}</div>
        <div class="mt-4 border-t border-line pt-3.5 text-[11px] text-muted2">
          В системе с {{ fmtDate(auth.user.createdAt) }}
        </div>
      </div>

      <!-- Форма -->
      <form class="rounded-card border border-line bg-panel p-6" @submit.prevent="save">
        <h3 class="flex items-center gap-2 font-display text-base font-extrabold">
          <AppIcon name="user" :size="17" class="text-accent" />
          Личные данные
        </h3>
        <div class="mb-5 mt-1 text-xs text-muted">Эти данные видят твой ментор и администратор</div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <AppInput v-model="firstName" label="Имя" required autocomplete="given-name" />
          <AppInput v-model="lastName" label="Фамилия" required autocomplete="family-name" />
          <AppInput v-model="email" label="Email" type="email" required autocomplete="email" />
          <AppInput v-model="phone" label="Телефон" type="tel" placeholder="+7 700 000 00 00" autocomplete="tel" />
          <AppInput v-model="birthDate" label="Дата рождения" type="date" />
          <AppInput v-model="address" label="Адрес" placeholder="Город, улица, дом" autocomplete="street-address" />
        </div>

        <!-- Плашка успеха -->
        <div
          v-if="saved"
          class="fade-in mt-4 flex items-center gap-2.5 rounded-xl border border-good/50 bg-good/10 px-4 py-3 text-[13px] text-good"
        >
          <AppIcon name="check" :size="16" :stroke-width="2.4" class="flex-none" />
          <span><b class="font-bold">Сохранено.</b> Данные профиля обновлены.</span>
        </div>

        <!-- Плашка ошибки -->
        <div
          v-if="error"
          class="fade-in mt-4 flex items-center gap-2.5 rounded-xl border border-danger/50 bg-danger/10 px-4 py-3 text-[13px] text-danger"
        >
          <AppIcon name="x" :size="16" class="flex-none" />
          <span><b class="font-bold">Не удалось сохранить.</b> {{ error }}</span>
        </div>

        <div class="mt-5 flex justify-end">
          <AppButton type="submit" :disabled="saving">
            {{ saving ? 'Сохраняем…' : 'Сохранить' }}
          </AppButton>
        </div>
      </form>
    </div>
  </div>
</template>
