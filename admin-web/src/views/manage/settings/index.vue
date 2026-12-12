<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { fetchGetSettings, fetchSendTestMail, fetchUpdateSettings } from '@/service/api';
import {
  fetchDeletePlayerCache,
  fetchGetPlayerApi,
  fetchGetPlayerReportKey,
  fetchSavePlayerApi,
  fetchSetPlayerCache,
  fetchSetPlayerReportKey
} from '@/service/api';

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
  register: { enabled: true, require_email: false, require_captcha: false, invite_policy: 'optional', default_role: 'user', username_min: 3, username_max: 20, password_min: 6 },
  mail: { enabled: false, host: '', port: 465, secure: 'ssl', username: '', password: '', from_address: '', from_name: '' },
  security: {
    captcha_enabled: false,
    login_max_attempts: 5,
    login_lock_seconds: 600,
    send_code_interval: 60,
    send_code_daily: 10,
    send_code_ip_hourly: 20,
    email_code_ttl_minutes: 5,
    captcha_ttl_seconds: 180
  },
  points: {
    checkin_enabled: true,
    checkin_base: 10,
    checkin_streak_bonus: 2,
    checkin_max_bonus: 50,
    invite_inviter: 50,
    invite_invitee: 30,
    invite_ip_limit: 5,
    invite_daily_cap: 20,
    invite_bind_days: 7,
    signup_quota: 1,
    per_yuan: 100
  },
  payment: {
    enabled: false,
    mode: 'api',
    pid: '10001',
    key: '',
    gateway: 'https://zf.xiao-jie.cn/xpay/epay/submit.php',
    methods: 'alipay,wxpay',
    notify_url: 'http://43.248.184.131:9851/api/pay/notify',
    return_url: 'http://43.248.184.131:9851/',
    allow_custom_amount: true,
    min_amount_cents: 100,
    max_amount_cents: 100000
  },
  upload: {
    image_max_mb: 10,
    image_max_width: 1600,
    image_quality: 82,
    apk_max_mb: 150,
    video_max_mb: 100,
    video_total_mb: 600,
    video_keep_days: 0,
    video_max_duration: 3600
  },
  content: {
    comment_max_length: 1000,
    chat_max_length: 500,
    nickname_max: 20,
    bio_max: 100,
    group_name_max: 20,
    group_desc_max: 100,
    group_notice_max: 500,
    notice_max: 5000,
    tag_max: 10
  },
  feature: {
    video_enabled: true,
    comments_enabled: true,
    comments_need_review: false,
    lottery_enabled: true,
    social_enabled: true,
    harm_report_enabled: true,
    download_requires_login: false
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
  _meta: { mail_password_configured: false, payment_key_configured: false }
});

const testTo = ref('');
const testing = ref(false);
const testResult = ref('');

const playerApiUrl = ref('');
const playerHeaders = ref('{}');
const playerReportKey = ref('');
const playerSaving = ref(false);
const cacheSaving = ref(false);
const cacheForm = ref({ qiu_id: '', username: '', rank_text: '', level: '', max_level: '', rank: 0 });
const cacheMessage = ref('');

const gridCols = computed(() => (isMobile.value ? 1 : 2));

const secureOptions = [
  { label: 'SSL', value: 'ssl' },
  { label: 'TLS', value: 'tls' },
  { label: '不加密', value: 'none' }
];

const invitePolicyOptions = [
  { label: '关闭（不显示邀请码）', value: 'none' },
  { label: '可选（可填可不填）', value: 'optional' },
  { label: '必填（必须有有效邀请码）', value: 'required' }
];

const defaultRoleOptions = [
  { label: '普通用户', value: 'user' },
  { label: '管理员', value: 'admin' }
];

const payModeOptions = [
  { label: 'API 支付（返回二维码，App 内渲染）', value: 'api' },
  { label: '页面跳转支付（submit 表单回退）', value: 'submit' }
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

async function loadPlayer() {
  const [{ data: api }, { data: key }] = await Promise.all([fetchGetPlayerApi(), fetchGetPlayerReportKey()]);

  if (api?.config) {
    playerApiUrl.value = api.config.url || '';
    playerHeaders.value = JSON.stringify(api.config.headers || {}, null, 2);
  }

  if (key) playerReportKey.value = key.key;
}

async function savePlayerApi() {
  let headers: Record<string, string>;

  try {
    headers = JSON.parse(playerHeaders.value || '{}');
  } catch {
    window.$message?.error('Headers 不是合法 JSON');
    return;
  }

  playerSaving.value = true;
  const { error } = await fetchSavePlayerApi({ url: playerApiUrl.value.trim(), headers });
  playerSaving.value = false;

  if (error) {
    window.$message?.error('保存失败');
    return;
  }

  window.$message?.success('播放器上游已保存');
}

async function savePlayerKey() {
  playerSaving.value = true;
  const { data, error } = await fetchSetPlayerReportKey(playerReportKey.value.trim());
  playerSaving.value = false;

  if (error || !data) {
    window.$message?.error('密钥至少 16 位');
    return;
  }

  window.$message?.success('上报密钥已保存');
}

async function savePlayerCache() {
  if (!cacheForm.value.qiu_id.trim()) {
    window.$message?.error('请填写球球号');
    return;
  }

  cacheSaving.value = true;
  const { data, error } = await fetchSetPlayerCache({ ...cacheForm.value });
  cacheSaving.value = false;

  if (error || !data) {
    window.$message?.error('写入失败');
    return;
  }

  cacheMessage.value = `已写入 ${data.qiu_id}，更新时间 ${data.updated_at}`;
  window.$message?.success('已写入缓存');
}

async function deletePlayerCache() {
  const qiuId = cacheForm.value.qiu_id.trim();

  if (!qiuId) {
    window.$message?.error('请填写球球号');
    return;
  }

  window.$dialog?.warning({
    title: '删除玩家缓存',
    content: `确定删除球球号「${qiuId}」的缓存吗？`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { data, error } = await fetchDeletePlayerCache(qiuId);

      if (error || !data) {
        window.$message?.error('删除失败');
        return;
      }

      cacheMessage.value = `已删除 ${data.deleted} 条`;
      window.$message?.success('已删除');
    }
  });
}

onMounted(load);
onMounted(loadPlayer);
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
                  <NFormItem label="邀请码策略">
                    <NSelect v-model:value="form.register.invite_policy" :options="invitePolicyOptions" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="默认角色">
                    <NSelect v-model:value="form.register.default_role" :options="defaultRoleOptions" />
                  </NFormItem>
                </NGridItem>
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
                <NGridItem>
                  <NFormItem label="邮箱验证码有效期（分钟）">
                    <NInputNumber
                      v-model:value="form.security.email_code_ttl_minutes"
                      :min="1"
                      :max="60"
                      class="w-full"
                    />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="图形验证码有效期（秒）">
                    <NInputNumber
                      v-model:value="form.security.captcha_ttl_seconds"
                      :min="30"
                      :max="1800"
                      class="w-full"
                    />
                  </NFormItem>
                </NGridItem>
              </NGrid>
            </NForm>
          </NTabPane>

          <NTabPane name="points" tab="积分">
            <NForm label-placement="top" class="max-w-760px">
              <NFormItem label="启用签到">
                <NSwitch v-model:value="form.points.checkin_enabled" />
              </NFormItem>
              <NFormItem label="注册赠送抽奖次数">
                <NInputNumber v-model:value="form.points.signup_quota" :min="0" :max="9999" class="w-full" />
              </NFormItem>
              <NGrid :cols="gridCols" :x-gap="16">
                <NGridItem>
                  <NFormItem label="基础积分">
                    <NInputNumber v-model:value="form.points.checkin_base" :min="0" :max="100000" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="连续奖励/天">
                    <NInputNumber
                      v-model:value="form.points.checkin_streak_bonus"
                      :min="0"
                      :max="100000"
                      class="w-full"
                    />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="连续奖励上限">
                    <NInputNumber
                      v-model:value="form.points.checkin_max_bonus"
                      :min="0"
                      :max="100000"
                      class="w-full"
                    />
                  </NFormItem>
                </NGridItem>
              </NGrid>
              <div class="text-12px op-60">
                第 N 天总积分 = 基础积分 + min((N-1) × 连续奖励/天, 上限)。
              </div>

              <NDivider />
              <div class="mb-8px text-13px font-medium">邀请奖励</div>
              <NGrid :cols="gridCols" :x-gap="16">
                <NGridItem>
                  <NFormItem label="邀请人获得">
                    <NInputNumber v-model:value="form.points.invite_inviter" :min="0" :max="100000" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="被邀请人获得">
                    <NInputNumber v-model:value="form.points.invite_invitee" :min="0" :max="100000" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="同 IP 24h 上限">
                    <NInputNumber v-model:value="form.points.invite_ip_limit" :min="0" :max="1000" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="邀请人每日上限">
                    <NInputNumber v-model:value="form.points.invite_daily_cap" :min="0" :max="10000" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="补填邀请码时限（天）">
                    <NInputNumber v-model:value="form.points.invite_bind_days" :min="1" :max="365" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="每元兑换积分">
                    <NInputNumber v-model:value="form.points.per_yuan" :min="1" :max="100000" class="w-full" />
                  </NFormItem>
                </NGridItem>
              </NGrid>
              <div class="text-12px op-60">0 表示不限制；被邀请人注册 7 天内可补填一次邀请码。</div>
            </NForm>
          </NTabPane>

          <NTabPane name="payment" tab="支付">
            <NForm label-placement="top" class="max-w-760px">
              <NFormItem label="启用支付">
                <NSwitch v-model:value="form.payment.enabled" />
              </NFormItem>
              <NFormItem label="支付模式">
                <NSelect v-model:value="form.payment.mode" :options="payModeOptions" />
              </NFormItem>
              <NGrid :cols="gridCols" :x-gap="16">
                <NGridItem>
                  <NFormItem label="商户 PID">
                    <NInput v-model:value="form.payment.pid" placeholder="10001" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="商户密钥">
                    <NInput
                      v-model:value="form.payment.key"
                      type="password"
                      show-password-on="click"
                      :placeholder="form._meta.payment_key_configured ? '已配置，留空不修改' : '未配置'"
                    />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="支付方式（逗号分隔）">
                    <NInput v-model:value="form.payment.methods" placeholder="alipay,wxpay" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="网关地址">
                    <NInput v-model:value="form.payment.gateway" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="异步通知地址">
                    <NInput v-model:value="form.payment.notify_url" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="同步返回地址">
                    <NInput v-model:value="form.payment.return_url" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="允许自定义金额">
                    <NSwitch v-model:value="form.payment.allow_custom_amount" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="最小金额（分）">
                    <NInputNumber v-model:value="form.payment.min_amount_cents" :min="1" :max="100000000" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="最大金额（分）">
                    <NInputNumber v-model:value="form.payment.max_amount_cents" :min="1" :max="100000000" class="w-full" />
                  </NFormItem>
                </NGridItem>
              </NGrid>
              <div class="text-12px op-60">密钥加密存储，只显示是否已配置；签名算法 MD5（参数 key 字典序 + 密钥）。</div>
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
                <NGridItem>
                  <NFormItem label="视频最长时长（秒）">
                    <NInputNumber v-model:value="form.upload.video_max_duration" :min="1" :max="21600" class="w-full" />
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
                <NGridItem>
                  <NFormItem label="下载需登录">
                    <NSwitch v-model:value="form.feature.download_requires_login" />
                  </NFormItem>
                </NGridItem>
              </NGrid>
            </NForm>
          </NTabPane>

          <NTabPane name="content" tab="内容">
            <NForm label-placement="top" class="max-w-760px">
              <NGrid :cols="gridCols" :x-gap="16">
                <NGridItem>
                  <NFormItem label="评论最大字数">
                    <NInputNumber v-model:value="form.content.comment_max_length" :min="1" :max="10000" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="聊天最大字数">
                    <NInputNumber v-model:value="form.content.chat_max_length" :min="1" :max="5000" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="昵称最大字数">
                    <NInputNumber v-model:value="form.content.nickname_max" :min="1" :max="50" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="简介最大字数">
                    <NInputNumber v-model:value="form.content.bio_max" :min="1" :max="500" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="群名最大字数">
                    <NInputNumber v-model:value="form.content.group_name_max" :min="1" :max="50" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="群简介最大字数">
                    <NInputNumber v-model:value="form.content.group_desc_max" :min="1" :max="500" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="群公告最大字数">
                    <NInputNumber v-model:value="form.content.group_notice_max" :min="1" :max="5000" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="系统公告最大字数">
                    <NInputNumber v-model:value="form.content.notice_max" :min="1" :max="50000" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="用户标签最大字数">
                    <NInputNumber v-model:value="form.content.tag_max" :min="1" :max="50" class="w-full" />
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

          <NTabPane name="player" tab="播放器">
            <NForm label-placement="top" class="max-w-760px">
              <NFormItem label="查询上游 URL">
                <NInput v-model:value="playerApiUrl" placeholder="https://... （留空则用本地缓存）" />
              </NFormItem>
              <NFormItem label="请求 Headers（JSON）">
                <NInput v-model:value="playerHeaders" type="textarea" :rows="4" class="font-mono" />
              </NFormItem>
              <NSpace class="mb-16px">
                <NButton type="primary" :loading="playerSaving" @click="savePlayerApi">保存上游</NButton>
              </NSpace>

              <NDivider />

              <NFormItem label="客户端上报密钥（X-Report-Key）">
                <NInput v-model:value="playerReportKey" placeholder="至少 16 位" />
              </NFormItem>
              <NSpace class="mb-16px">
                <NButton type="primary" :loading="playerSaving" @click="savePlayerKey">保存密钥</NButton>
                <NButton @click="loadPlayer">刷新</NButton>
              </NSpace>

              <NDivider />

              <div class="mb-8px text-13px font-medium">手动写入玩家缓存</div>
              <NGrid :cols="gridCols" :x-gap="16">
                <NGridItem>
                  <NFormItem label="球球号">
                    <NInput v-model:value="cacheForm.qiu_id" placeholder="必填" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="用户名">
                    <NInput v-model:value="cacheForm.username" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="UID">
                    <NInput v-model:value="cacheForm.rank_text" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="排名">
                    <NInputNumber v-model:value="cacheForm.rank" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="段位">
                    <NInput v-model:value="cacheForm.level" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="最高段位">
                    <NInput v-model:value="cacheForm.max_level" />
                  </NFormItem>
                </NGridItem>
              </NGrid>
              <NSpace>
                <NButton type="primary" :loading="cacheSaving" @click="savePlayerCache">写入缓存</NButton>
                <NButton type="error" ghost @click="deletePlayerCache">删除缓存</NButton>
              </NSpace>
              <div v-if="cacheMessage" class="mt-8px text-12px op-60">{{ cacheMessage }}</div>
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
