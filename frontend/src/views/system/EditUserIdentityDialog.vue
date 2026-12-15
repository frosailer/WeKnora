<!--
  EditUserIdentityDialog: SystemAdmin "edit username / phone" in-place popup
  for a user row.

  Username and phone are both login identifiers: changing them affects the next
  login only (existing sessions are resolved by user id and stay valid). The
  form submits only the fields the administrator actually changed, so an
  untouched legacy username never trips the username format rule.
-->
<template>
  <t-popup :visible="visible && active" trigger="click" placement="left-top" destroy-on-close
    overlay-class-name="wk-popover wk-popover--form system-admin-action-popup-overlay" @visible-change="onVisibleChange">
    <span class="system-admin-action-popup-anchor">
      <slot />
    </span>
    <template #content>
      <div class="system-admin-action-popup-inner" @click.stop>
        <div class="system-admin-action-popup-title">
          {{ t('system.globalSettings.editUser.dialogTitle') }}
        </div>
        <p class="system-admin-action-popup-hint">
          {{ t('system.globalSettings.editUser.warning') }}
        </p>
        <t-form ref="formRef" :data="form" :rules="rules" label-align="top" class="system-admin-action-popup-form">
          <t-form-item :label="t('system.globalSettings.editUser.usernameLabel')" name="username">
            <t-input v-model="form.username" type="text" clearable autocomplete="off" :disabled="submitting"
              :placeholder="t('system.globalSettings.editUser.usernamePlaceholder')" />
          </t-form-item>
          <t-form-item :label="t('system.globalSettings.editUser.emailLabel')" name="email">
            <t-input v-model="form.email" type="text" clearable autocomplete="off" :disabled="submitting"
              :placeholder="t('system.globalSettings.editUser.emailPlaceholder')" @enter="submit" />
          </t-form-item>
        </t-form>
        <div class="system-admin-action-popup-footer">
          <t-button variant="outline" :disabled="submitting" @click="emit('update:visible', false)">
            {{ t('common.cancel') }}
          </t-button>
          <t-button theme="primary" :loading="submitting" :disabled="!changed" @click="submit">
            {{ t('system.globalSettings.editUser.confirmBtn') }}
          </t-button>
        </div>
      </div>
    </template>
  </t-popup>
</template>

<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { MessagePlugin } from 'tdesign-vue-next'
import type { FormInstanceFunctions, FormRule } from 'tdesign-vue-next'
import { useI18n } from 'vue-i18n'
import { updateSystemUserIdentity, type SystemAdminUser } from '@/api/system'

const props = defineProps<{ visible: boolean; active: boolean; user: SystemAdminUser }>()
const emit = defineEmits<{
  'update:visible': [boolean]
  announced: [string]
  'busy-change': [boolean]
  updated: [SystemAdminUser]
}>()

const { t } = useI18n()

const submitting = ref(false)
watch(submitting, value => emit('busy-change', value), { flush: 'sync' })
const formRef = ref<FormInstanceFunctions>()
const form = reactive({
  username: '',
  email: '',
})

const originalUsername = computed(() => (props.user?.username || '').trim())
const originalEmail = computed(() => (props.user?.email || '').trim())
const nextUsername = computed(() => form.username.trim().toLowerCase())
const nextEmail = computed(() => form.email.trim())
const usernameChanged = computed(() => nextUsername.value !== originalUsername.value.toLowerCase())
const emailChanged = computed(() => nextEmail.value !== originalEmail.value)
const changed = computed(() => usernameChanged.value || emailChanged.value)

const rules = computed<Record<string, FormRule[]>>(() => ({
  username: [
    { required: true, message: t('system.globalSettings.editUser.validation.usernameRequired'), trigger: 'blur' },
    {
      validator: (value: string) => {
        // An untouched legacy username is kept as-is; only a new value has to
        // satisfy the login form's contract.
        if (value.trim().toLowerCase() === originalUsername.value.toLowerCase()) return true
        const next = value.trim().toLowerCase()
        return next.length >= 2 && next.length <= 50
      },
      message: t('system.globalSettings.editUser.validation.usernameLength'),
      trigger: 'blur',
    },
    {
      validator: (value: string) => {
        if (value.trim().toLowerCase() === originalUsername.value.toLowerCase()) return true
        return /^[a-z0-9]+$/.test(value.trim().toLowerCase())
      },
      message: t('system.globalSettings.editUser.validation.usernameFormat'),
      trigger: 'blur',
    },
  ],
  // 复用 email 字段承载手机号
  email: [
    { required: true, message: t('system.globalSettings.editUser.validation.emailRequired'), trigger: 'blur' },
    {
      validator: (value: string) => {
        if (value.trim() === originalEmail.value) return true
        return /^1[3-9]\d{9}$/.test(value.trim())
      },
      message: t('system.globalSettings.editUser.validation.emailInvalid'),
      trigger: 'blur',
    },
  ],
}))

function resetFormFields() {
  form.username = originalUsername.value
  form.email = originalEmail.value
  formRef.value?.clearValidate?.()
}

watch(() => props.visible, async (visible) => {
  if (!visible) {
    resetFormFields()
    return
  }
  resetFormFields()
  await nextTick()
  formRef.value?.clearValidate?.()
})

function onVisibleChange(visible: boolean) {
  // Keep the popup open while a write is in flight so it cannot be orphaned.
  if (!visible && submitting.value) return
  emit('update:visible', visible)
}

async function submit() {
  if (submitting.value) return
  if (!changed.value) {
    MessagePlugin.info(t('system.globalSettings.editUser.unchanged'))
    return
  }
  submitting.value = true
  try {
    const valid = await formRef.value?.validate?.()
    if (valid !== true) return
    const payload: { user_id: string; username?: string; email?: string } = { user_id: props.user.id }
    if (usernameChanged.value) payload.username = nextUsername.value
    if (emailChanged.value) payload.email = nextEmail.value
    const response = await updateSystemUserIdentity(payload)
    const success = t('system.globalSettings.editUser.success')
    emit('updated', response.user)
    emit('announced', success)
    MessagePlugin.success(success)
    emit('update:visible', false)
  } catch (err: any) {
    const msg = err?.response?.data?.error || err?.message || t('system.globalSettings.editUser.failed')
    emit('announced', msg)
    MessagePlugin.error(msg)
  } finally {
    submitting.value = false
  }
}
</script>

<style lang="less">
@import './systemAdminDialog.less';
</style>
