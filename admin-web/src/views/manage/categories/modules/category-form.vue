<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { fetchCreateCategory, fetchUpdateCategory, fetchUploadFile } from '@/service/api';

defineOptions({ name: 'CategoryForm' });

const show = defineModel<boolean>('show', { required: true });

const isMobile = useMediaQuery('(max-width: 767px)');
const drawerWidth = computed(() => (isMobile.value ? '100vw' : 460));
const gridCols = computed(() => (isMobile.value ? 1 : 2));
const contentStyle = computed(() => (isMobile.value ? { padding: '16px' } : undefined));
const footerStyle = computed(() =>
  isMobile.value
    ? { padding: '12px 16px', paddingBottom: 'calc(12px + env(safe-area-inset-bottom))' }
    : undefined
);

const props = defineProps<{
  record: Api.Content.Category | null;
  parents: Api.Content.CategoryParent[];
}>();

const emit = defineEmits<{ saved: [] }>();

const form = reactive<Api.Content.CategoryPayload>({
  name: '',
  parent_id: 0,
  color: '#4C6FFF',
  icon: '',
  sort_order: 0,
  is_active: true
});

const saving = ref(false);
const uploading = ref(false);
const iconInput = ref<HTMLInputElement>();

const parentOptions = computed(() => [
  { label: '一级分类', value: 0 },
  ...props.parents.filter(item => item.id !== props.record?.id).map(item => ({ label: item.name, value: item.id }))
]);

watch(show, value => {
  if (!value) return;

  Object.assign(form, {
    name: '',
    parent_id: 0,
    color: '#4C6FFF',
    icon: '',
    sort_order: 0,
    is_active: true
  });

  if (props.record) {
    Object.assign(form, {
      name: props.record.name,
      parent_id: props.record.parent_id,
      color: props.record.color,
      icon: props.record.icon,
      sort_order: props.record.sort_order,
      is_active: props.record.is_active
    });
  }
});

async function handleIconChange(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0];
  (event.target as HTMLInputElement).value = '';

  if (!file) return;

  uploading.value = true;
  const { data, error } = await fetchUploadFile(file);
  uploading.value = false;

  if (error || !data) {
    window.$message?.error('上传失败');
    return;
  }

  form.icon = data.url;
}

async function handleSave() {
  if (!form.name.trim()) {
    window.$message?.error('名称不能为空');
    return;
  }

  saving.value = true;

  const { error } = props.record
    ? await fetchUpdateCategory(props.record.id, { ...form })
    : await fetchCreateCategory({ ...form });

  saving.value = false;

  if (error) {
    window.$message?.error('保存失败');
    return;
  }

  window.$message?.success('保存成功');
  show.value = false;
  emit('saved');
}
</script>

<template>
  <NDrawer v-model:show="show" :width="drawerWidth">
    <NDrawerContent title="分类" closable :body-content-style="contentStyle" :footer-style="footerStyle">
      <NForm label-placement="top">
        <NFormItem label="名称" required>
          <NInput v-model:value="form.name" placeholder="分类名称" maxlength="50" />
        </NFormItem>

        <NFormItem label="父级">
          <NSelect v-model:value="form.parent_id" :options="parentOptions" />
        </NFormItem>

        <NFormItem label="图标">
          <div class="flex items-center gap-12px">
            <img v-if="form.icon" :src="form.icon" class="size-56px rd-8px object-cover" />
            <NButton :loading="uploading" @click="iconInput?.click()">上传图标</NButton>
            <input ref="iconInput" type="file" accept="image/*" class="hidden" @change="handleIconChange" />
          </div>
        </NFormItem>

        <NGrid :cols="gridCols" :x-gap="16">
          <NGridItem>
            <NFormItem label="颜色">
              <NColorPicker v-model:value="form.color" :show-alpha="false" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="排序">
              <NInputNumber v-model:value="form.sort_order" class="w-full" />
            </NFormItem>
          </NGridItem>
        </NGrid>

        <NFormItem label="启用">
          <NSwitch v-model:value="form.is_active" />
        </NFormItem>
      </NForm>

      <template #footer>
        <NSpace>
          <NButton type="primary" :loading="saving" @click="handleSave">保存</NButton>
          <NButton @click="show = false">取消</NButton>
        </NSpace>
      </template>
    </NDrawerContent>
  </NDrawer>
</template>

<style scoped></style>
