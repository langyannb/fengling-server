<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { fetchCreateNotification, fetchGetUsers } from '@/service/api';

defineOptions({ name: 'NotificationForm' });

const show = defineModel<boolean>('show', { required: true });

const emit = defineEmits<{ saved: [] }>();

const isMobile = useMediaQuery('(max-width: 767px)');
const modalWidth = computed(() => (isMobile.value ? 'calc(100vw - 24px)' : '640px'));

const form = ref<Api.Social.NotificationPayload>({
  title: '',
  content: '',
  type: 'system',
  link: '',
  target: 'user',
  user_id: null
});

const saving = ref(false);
const users = ref<{ label: string; value: number }[]>([]);

const typeOptions = [
  { label: '系统消息', value: 'system' },
  { label: '活动通知', value: 'activity' },
  { label: '版本更新', value: 'update' }
];

const userOptions = computed(() => users.value);

watch(show, async value => {
  if (!value) return;

  form.value = { title: '', content: '', type: 'system', link: '', target: 'user', user_id: null };

  if (!users.value.length) {
    const { data } = await fetchGetUsers({ page: 1, pageSize: 100 });
    if (data) {
      users.value = data.items.map(user => ({
        label: `${user.username}${user.nickname ? `（${user.nickname}）` : ''}`,
        value: user.id
      }));
    }
  }
});

async function handleSave() {
  if (!form.value.title.trim() || !form.value.content.trim()) {
    window.$message?.error('标题和内容不能为空');
    return;
  }

  if (form.value.target === 'user' && !form.value.user_id) {
    window.$message?.error('请选择目标用户');
    return;
  }

  if (form.value.target === 'all') {
    window.$dialog?.warning({
      title: '发送给全部用户',
      content: '这将给所有用户各发一条通知，确定继续？',
      positiveText: '确定发送',
      negativeText: '取消',
      onPositiveClick: () => submit()
    });
    return;
  }

  await submit();
}

async function submit() {
  saving.value = true;
  const { data, error } = await fetchCreateNotification({ ...form.value });
  saving.value = false;

  if (error || !data) {
    window.$message?.error('发送失败');
    return;
  }

  window.$message?.success(`已发送 ${data.inserted} 条`);
  show.value = false;
  emit('saved');
}
</script>

<template>
  <NModal v-model:show="show" preset="card" title="新建通知" :style="{ width: modalWidth }">
    <NForm label-placement="top">
      <NFormItem label="标题" required>
        <NInput v-model:value="form.title" placeholder="通知标题" maxlength="100" />
      </NFormItem>

      <NFormItem label="内容" required>
        <NInput v-model:value="form.content" type="textarea" :rows="5" placeholder="通知内容" />
      </NFormItem>

      <NFormItem label="跳转链接">
        <NInput
          v-model:value="form.link"
          placeholder="可留空；支持 msg:<群ID>:<消息ID>、pm:<会话ID>:<消息ID>、notice:<群ID> 或 https://"
          maxlength="500"
        />
      </NFormItem>

      <NGrid :cols="isMobile ? 1 : 2" :x-gap="16">
        <NGridItem>
          <NFormItem label="类型">
            <NSelect v-model:value="form.type" :options="typeOptions" />
          </NFormItem>
        </NGridItem>
        <NGridItem>
          <NFormItem label="目标">
            <NRadioGroup v-model:value="form.target">
              <NSpace>
                <NRadio value="user">指定用户</NRadio>
                <NRadio value="all">全部用户</NRadio>
              </NSpace>
            </NRadioGroup>
          </NFormItem>
        </NGridItem>
      </NGrid>

      <NFormItem v-if="form.target === 'user'" label="目标用户" required>
        <NSelect
          v-model:value="form.user_id"
          :options="userOptions"
          filterable
          placeholder="选择用户"
          class="w-full"
        />
      </NFormItem>

      <NAlert v-else type="warning" :bordered="false">
        将给全部用户各发一条通知，请确认内容无误。
      </NAlert>
    </NForm>

    <template #footer>
      <NSpace justify="end">
        <NButton @click="show = false">取消</NButton>
        <NButton type="primary" :loading="saving" @click="handleSave">发送</NButton>
      </NSpace>
    </template>
  </NModal>
</template>

<style scoped></style>
