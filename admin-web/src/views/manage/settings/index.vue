<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { fetchGetSettings, fetchSendTestMail, fetchUpdateSettings } from '@/service/api';

defineOptions({ name: 'ManageSettings' });

const isMobile = useMediaQuery('(max-width: 767px)');

const loading = ref(false);
const saving = ref(false);
const loadError = ref(false);
const tab = ref('site');

const form = ref<Api.Settings.Data>({
  site: {
    site_name: '',
    site_logo: '',
    site_url: '',
    icp: '',
    footer_text: '',
    contact_email: '',
    min_app_version: '',
    maintenance_message: ''
  },
  register: { enabled: true, require_email: false, require_captcha: false, username_min: 3, username_max: 20, password_min: 6 },
  mail: { enabled: false, host: '', port: 465, secure: 'ssl', username: '', password: '', from_address: '', from_name: '' },
  security: {
    captcha_enabled: false,
    login_max_attempts: 5,
    login_lock_seconds: 600,
    send_code_interval: 60,
    send_code_daily: 10,
    send_code_ip_hourly: 20
  },
  upload: {
    image_max_mb: 10,
    image_max_width: 1600,
    image_quality: 82,
    apk_max_mb: 150,
    video_max_mb: 100,
    video_total_mb: 600,
    video_keep_days: 0
  },
  feature: {
    video_enabled: true,
    comments_enabled: true,
    comments_need_review: false,
    lottery_enabled: true,
    social_enabled: true,
    harm_report_enabled: true
  },
  links: {
    qq_group: '',
    qq_channel: '',
    qq_url: '',
    website: '',
    github: '',
    feedback: '',
    donate: '',
    banner_text: '',
    banner_sub: '',
    app_name: '',
    intro: ''
  },
  _meta: { mail_password_configured: false }
});

const testTo = ref('');
const testing = ref(false);
const testResult = ref('');

const gridCols = computed(() => (isMobile.value ? 1 : 2));

const secureOptions = [
  { label: 'SSL', value: 'ssl' },
  { label: 'TLS', value: 'tls' },
  { label: '不加密', value: 'none' }
];

async function load() {
  loading.value = true;
  loadError.value = false;

  const { data, error } = await fetchGetSettings();

  if (!error && data) {
    form.value = data;
  } else {
    loadError.value = true;
    window.$message?.error('设置加载失败');
  }

  loading.value = false;
}

async function handleSave() {
  saving.value = true;
  const { data, error } = await fetchUpdateSettings({ ...form.value });
  saving.value = false;

  if (error) {
    window.$message?.error('保存失败');
    return;
  }

  if (data) form.value = data;
  window.$message?.success('保存成功');
}

async function handleTestMail() {
  if (!testTo.value.trim()) {
    window.$message?.error('请填写收件地址');
    return;
  }

  testing.value = true;
  testResult.value = '';
  const { data, error } = await fetchSendTestMail(testTo.value.trim());
  testing.value = false;

  if (error || !data) {
    testResult.value = '发送失败';
    return;
  }

  testResult.value = `已发送到 ${data.to}`;
  window.$message?.success('测试邮件已发送');
}

onMounted(load);
</script>

<template>
  <div class="p-16px">
    <NCard title="系统设置" :bordered="false" size="small">
      <NSpin :show="loading">
        <NAlert v-if="loadError" type="error" class="mb-16px">
          加载失败，请重试
          <NButton text type="primary" class="ml-8px" @click="load">重试</NButton>
        </NAlert>

        <NTabs v-model:value="tab" type="line">
          <NTabPane name="site" tab="站点">
            <NForm label-placement="top" class="max-w-860px">
              <NGrid :cols="gridCols" :x-gap="16">
                <NGridItem>
                  <NFormItem label="站点名称">
                    <NInput v-model:value="form.site.site_name" maxlength="100" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="站点 URL">
                    <NInput v-model:value="form.site.site_url" placeholder="http://" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="Logo">
                    <NInput v-model:value="form.site.site_logo" placeholder="图片 URL" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="备案号">
                    <NInput v-model:value="form.site.icp" maxlength="100" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="联系邮箱">
                    <NInput v-model:value="form.site.contact_email" placeholder="admin@example.com" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="最低客户端版本">
                    <NInput v-model:value="form.site.min_app_version" placeholder="1.0.0" />
                  </NFormItem>
                </NGridItem>
              </NGrid>
              <NFormItem label="页脚文案">
                <NInput v-model:value="form.site.footer_text" maxlength="200" />
              </NFormItem>
              <NFormItem label="维护公告">
                <NInput v-model:value="form.site.maintenance_message" type="textarea" :rows="3" maxlength="500" />
              </NFormItem>
            </NForm>
          </NTabPane>

          <NTabPane name="register" tab="注册">
            <NForm label-placement="top" class="max-w-860px">
              <NSpace :size="24" class="mb-16px">
                <NSpace align="center"><span>开放注册</span><NSwitch v-model:value="form.register.enabled" /></NSpace>
                <NSpace align="center"><span>邮箱必填</span><NSwitch v-model:value="form.register.require_email" /></NSpace>
                <NSpace align="center"><span>需要验证码</span><NSwitch v-model:value="form.register.require_captcha" /></NSpace>
              </NSpace>
              <NGrid :cols="gridCols" :x-gap="16">
                <NGridItem>
                  <NFormItem label="用户名最短">
                    <NInputNumber v-model:value="form.register.username_min" :min="1" :max="50" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="用户名最长">
                    <NInputNumber v-model:value="form.register.username_max" :min="1" :max="50" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="密码最短">
                    <NInputNumber v-model:value="form.register.password_min" :min="1" :max="64" class="w-full" />
                  </NFormItem>
                </NGridItem>
              </NGrid>
            </NForm>
          </NTabPane>

          <NTabPane name="mail" tab="邮件">
            <NForm label-placement="top" class="max-w-860px">
              <NSpace align="center" class="mb-16px">
                <span>启用邮件</span>
                <NSwitch v-model:value="form.mail.enabled" />
              </NSpace>
              <NGrid :cols="gridCols" :x-gap="16">
                <NGridItem>
                  <NFormItem label="SMTP 主机">
                    <NInput v-model:value="form.mail.host" placeholder="smtp.example.com" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="端口">
                    <NInputNumber v-model:value="form.mail.port" :min="1" :max="65535" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="加密方式">
                    <NSelect v-model:value="form.mail.secure" :options="secureOptions" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="SMTP 账号">
                    <NInput v-model:value="form.mail.username" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="SMTP 密码">
                    <NInput
                      v-model:value="form.mail.password"
                      type="password"
                      show-password-on="click"
                      :placeholder="form._meta.mail_password_configured ? '已配置，留空不修改' : '未配置'"
                    />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="发件人地址">
                    <NInput v-model:value="form.mail.from_address" placeholder="noreply@example.com" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="发件人名称">
                    <NInput v-model:value="form.mail.from_name" maxlength="50" />
                  </NFormItem>
                </NGridItem>
              </NGrid>
            </NForm>

            <NDivider>发送测试邮件</NDivider>
            <NSpace align="center" class="max-w-860px">
              <NInput v-model:value="testTo" placeholder="收件地址" style="width: 260px" />
              <NButton :loading="testing" @click="handleTestMail">发送测试</NButton>
              <span v-if="testResult" class="text-13px op-70">{{ testResult }}</span>
            </NSpace>
          </NTabPane>

          <NTabPane name="security" tab="安全">
            <NForm label-placement="top" class="max-w-860px">
              <NSpace align="center" class="mb-16px">
                <span>启用验证码</span>
                <NSwitch v-model:value="form.security.captcha_enabled" />
              </NSpace>
              <NGrid :cols="gridCols" :x-gap="16">
                <NGridItem>
                  <NFormItem label="登录最大尝试">
                    <NInputNumber v-model:value="form.security.login_max_attempts" :min="1" :max="100" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="锁定秒数">
                    <NInputNumber v-model:value="form.security.login_lock_seconds" :min="0" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="验证码间隔（秒）">
                    <NInputNumber v-model:value="form.security.send_code_interval" :min="0" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="每日发送上限">
                    <NInputNumber v-model:value="form.security.send_code_daily" :min="0" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="每 IP 每小时上限">
                    <NInputNumber v-model:value="form.security.send_code_ip_hourly" :min="0" class="w-full" />
                  </NFormItem>
                </NGridItem>
              </NGrid>
            </NForm>
          </NTabPane>

          <NTabPane name="upload" tab="上传">
            <NForm label-placement="top" class="max-w-860px">
              <NGrid :cols="gridCols" :x-gap="16">
                <NGridItem>
                  <NFormItem label="图片最大 MB">
                    <NInputNumber v-model:value="form.upload.image_max_mb" :min="1" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="图片最大宽度">
                    <NInputNumber v-model:value="form.upload.image_max_width" :min="100" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="图片质量">
                    <NInputNumber v-model:value="form.upload.image_quality" :min="1" :max="100" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="APK 最大 MB">
                    <NInputNumber v-model:value="form.upload.apk_max_mb" :min="1" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="视频最大 MB">
                    <NInputNumber v-model:value="form.upload.video_max_mb" :min="1" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="视频总量 MB">
                    <NInputNumber v-model:value="form.upload.video_total_mb" :min="0" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="视频保留天数">
                    <NInputNumber v-model:value="form.upload.video_keep_days" :min="0" class="w-full" />
                  </NFormItem>
                </NGridItem>
              </NGrid>
            </NForm>
          </NTabPane>

          <NTabPane name="feature" tab="功能">
            <NForm label-placement="top" class="max-w-860px">
              <NGrid :cols="gridCols" :x-gap="16">
                <NGridItem>
                  <NFormItem label="视频消息">
                    <NSwitch v-model:value="form.feature.video_enabled" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="评论">
                    <NSwitch v-model:value="form.feature.comments_enabled" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="评论需审核">
                    <NSwitch v-model:value="form.feature.comments_need_review" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="抽奖">
                    <NSwitch v-model:value="form.feature.lottery_enabled" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="社交">
                    <NSwitch v-model:value="form.feature.social_enabled" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="和谐反馈">
                    <NSwitch v-model:value="form.feature.harm_report_enabled" />
                  </NFormItem>
                </NGridItem>
              </NGrid>
            </NForm>
          </NTabPane>

          <NTabPane name="links" tab="链接">
            <NForm label-placement="top" class="max-w-860px">
              <NGrid :cols="gridCols" :x-gap="16">
                <NGridItem>
                  <NFormItem label="QQ 群">
                    <NInput v-model:value="form.links.qq_group" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="QQ 频道">
                    <NInput v-model:value="form.links.qq_channel" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="加群链接">
                    <NInput v-model:value="form.links.qq_url" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="官网">
                    <NInput v-model:value="form.links.website" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="GitHub">
                    <NInput v-model:value="form.links.github" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="反馈地址">
                    <NInput v-model:value="form.links.feedback" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="捐赠链接">
                    <NInput v-model:value="form.links.donate" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="关于页标题">
                    <NInput v-model:value="form.links.banner_text" maxlength="100" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="关于页副标题">
                    <NInput v-model:value="form.links.banner_sub" maxlength="100" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="应用名">
                    <NInput v-model:value="form.links.app_name" maxlength="100" />
                  </NFormItem>
                </NGridItem>
              </NGrid>
              <NFormItem label="简介">
                <NInput v-model:value="form.links.intro" type="textarea" :rows="3" maxlength="500" />
              </NFormItem>
            </NForm>
          </NTabPane>
        </NTabs>

        <NSpace class="mt-16px">
          <NButton type="primary" :loading="saving" @click="handleSave">保存设置</NButton>
          <NButton :disabled="loading" @click="load">刷新</NButton>
        </NSpace>
      </NSpin>
    </NCard>
  </div>
</template>

<style scoped></style>
