import { request } from '../request';

/** 群组 */
export function fetchGetGroups(params: Api.Social.PageQuery) {
  return request<Api.Social.GroupList>({ url: '/admin/groups', method: 'get', params });
}

export function fetchUpdateGroup(id: number, data: Api.Social.GroupPayload) {
  return request<Api.Social.Group>({ url: `/admin/groups/${id}`, method: 'put', data });
}

export function fetchDeleteGroup(id: number) {
  return request<boolean>({ url: `/admin/groups/${id}`, method: 'delete' });
}

export function fetchGetGroupMembers(
  id: number,
  params: { page: number; pageSize: number; keyword?: string }
) {
  return request<Api.Social.GroupMemberList>({ url: `/admin/groups/${id}/members`, method: 'get', params });
}

export function fetchRemoveGroupMember(id: number, userId: number) {
  return request<{ group_id: number; user_id: number; removed: number; member_count: number }>({
    url: `/admin/groups/${id}/members/${userId}`,
    method: 'delete'
  });
}

/** 群消息 */
export function fetchGetGroupMessages(params: Api.Social.PageQuery & { group_id?: number | null }) {
  return request<Api.Social.MessageList>({ url: '/admin/group-messages', method: 'get', params });
}

export function fetchDeleteGroupMessage(id: number) {
  return request<boolean>({ url: `/admin/group-messages/${id}`, method: 'delete' });
}

export function fetchClearGroupMessages(groupId: number, keyword?: string) {
  return request<{ deleted: number }>({
    url: '/admin/group-messages/clear',
    method: 'post',
    data: { group_id: groupId, keyword }
  });
}

/** 私聊 */
export function fetchGetPms(params: Api.Social.PageQuery) {
  return request<Api.Social.PmList>({ url: '/admin/pms', method: 'get', params });
}

export function fetchGetPmMessages(id: number, params: { page: number; pageSize: number }) {
  return request<Api.Social.PmMessageList>({ url: `/admin/pms/${id}/messages`, method: 'get', params });
}

export function fetchDeletePmMessage(convId: number, messageId: number) {
  return request<{ deleted: number }>({
    url: `/admin/pms/${convId}/messages/${messageId}`,
    method: 'delete'
  });
}

export function fetchClearPmConversation(id: number) {
  return request<{ deleted: number }>({ url: `/admin/pms/${id}`, method: 'delete' });
}

/** 通知 */
export function fetchGetNotifications(params: Api.Social.PageQuery & { type?: string }) {
  return request<Api.Social.NotificationList>({ url: '/admin/notifications', method: 'get', params });
}

export function fetchCreateNotification(data: Api.Social.NotificationPayload) {
  return request<{ inserted: number }>({ url: '/admin/notifications', method: 'post', data });
}

export function fetchDeleteNotification(id: number) {
  return request<boolean>({ url: `/admin/notifications/${id}`, method: 'delete' });
}

/** 抽奖活动配置 */
export function fetchGetLotteryConfig() {
  return request<Api.Social.LotteryConfig>({ url: '/admin/lottery/config', method: 'get' });
}

export function fetchUpdateLotteryConfig(data: Api.Social.LotteryConfig) {
  return request<Api.Social.LotteryConfig>({ url: '/admin/lottery/config', method: 'put', data });
}

/** 抽奖 */
export function fetchGetPrizes() {
  return request<Api.Social.Prize[]>({ url: '/admin/lottery/prizes', method: 'get' });
}

export function fetchSaveLotteryPrize(id: number | null, data: Api.Social.PrizePayload) {
  return request<Api.Social.Prize>({
    url: id ? `/admin/lottery/prizes/${id}` : '/admin/lottery/prizes',
    method: id ? 'put' : 'post',
    data
  });
}

export function fetchDeleteLotteryPrize(id: number) {
  return request<{ deleted_codes: number }>({ url: `/admin/lottery/prizes/${id}`, method: 'delete' });
}

export function fetchGetLotteryCodes(params: {
  page: number;
  pageSize: number;
  prize_id?: number | null;
  used?: number | null;
  keyword?: string;
}) {
  return request<Api.Social.CodeList>({ url: '/admin/lottery/codes', method: 'get', params });
}

export function fetchImportLotteryCodes(prizeId: number, codes: string) {
  return request<{ inserted: number; duplicated: number; invalid: number; total: number; left: number }>({
    url: '/admin/lottery/codes/import',
    method: 'post',
    data: { prize_id: prizeId, codes }
  });
}

export function fetchDeleteLotteryCode(id: number) {
  return request<boolean>({ url: `/admin/lottery/codes/${id}`, method: 'delete' });
}

export function fetchBatchDeleteLotteryCodes(ids: number[]) {
  return request<{ deleted: number; skipped: number }>({
    url: '/admin/lottery/codes/batch-delete',
    method: 'post',
    data: { ids }
  });
}

export function fetchClearLotteryCodes(prizeId: number | null, all = false) {
  return request<{ deleted: number; scope: string }>({
    url: '/admin/lottery/codes/clear',
    method: 'post',
    data: all ? { all: true } : { prize_id: prizeId }
  });
}

export function fetchGetLotteryDraws(params: {
  page: number;
  pageSize: number;
  prize_id?: number | null;
  keyword?: string;
}) {
  return request<Api.Social.DrawList>({ url: '/admin/lottery/draws', method: 'get', params });
}

/** 用户抽奖次数 */
export function fetchGetLotteryUsers(params: { page: number; pageSize: number; keyword?: string }) {
  return request<Api.Social.LotteryUserList>({ url: '/admin/lottery/users', method: 'get', params });
}

export function fetchSetLotteryUserQuota(id: number, quota: number) {
  return request<Api.Social.LotteryUser>({ url: `/admin/lottery/users/${id}/quota`, method: 'put', data: { quota } });
}

export function fetchResetLotteryUserQuota(id: number) {
  return request<Api.Social.LotteryUser>({ url: `/admin/lottery/users/${id}/reset-quota`, method: 'post' });
}

export function fetchSetAllLotteryQuota(quota: number) {
  return request<{ updated: number }>({ url: '/admin/lottery/quota/all', method: 'post', data: { quota } });
}

export function fetchResetAllLotteryQuota() {
  return request<{ updated: number }>({ url: '/admin/lottery/quota/reset-all', method: 'post', data: { daily: true } });
}
