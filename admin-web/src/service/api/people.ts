import { request } from '../request';

/** 投稿人列表 */
export function fetchGetContributors(params: Api.Content.ListQuery) {
  return request<Api.Contributor.ListData>({ url: '/admin/contributors', method: 'get', params });
}

/** 新增投稿人 */
export function fetchCreateContributor(data: Api.Contributor.Payload) {
  return request<Api.Contributor.Item>({ url: '/admin/contributors', method: 'post', data });
}

/** 更新投稿人 */
export function fetchUpdateContributor(id: number, data: Api.Contributor.Payload) {
  return request<Api.Contributor.Item>({ url: `/admin/contributors/${id}`, method: 'put', data });
}

/** 删除投稿人 */
export function fetchDeleteContributor(id: number) {
  return request<boolean>({ url: `/admin/contributors/${id}`, method: 'delete' });
}

/** 用户列表 */
export function fetchGetUsers(params: Api.Content.ListQuery & { role?: string }) {
  return request<Api.User.ListData>({ url: '/admin/users', method: 'get', params });
}

/** 更新用户（仅昵称/角色/启用） */
export function fetchUpdateUser(id: number, data: Api.User.Payload) {
  return request<Api.User.Item>({ url: `/admin/users/${id}`, method: 'put', data });
}

/** 删除用户 */
export function fetchDeleteUser(id: number) {
  return request<Api.User.DeletePreview>({ url: `/admin/users/${id}`, method: 'delete' });
}

export function fetchGetUserDeletePreview(id: number) {
  return request<Api.User.DeletePreview>({ url: `/admin/users/${id}/delete-preview`, method: 'get' });
}

export function fetchSetUserTags(id: number, tags: string) {
  return request<{ user_id: number; tags: string[] }>({
    url: `/admin/users/${id}/tags`,
    method: 'put',
    data: { tags }
  });
}

export function fetchMuteUser(id: number, data: Api.User.MutePayload) {
  return request<{ user_id: number; group_id: number; until_at: string; reason: string }>({
    url: `/admin/users/${id}/mute`,
    method: 'post',
    data
  });
}

export function fetchUnmuteUser(id: number, groupId = 0) {
  return request<{ user_id: number; group_id: number; removed: number }>({
    url: `/admin/users/${id}/unmute`,
    method: 'post',
    data: { group_id: groupId }
  });
}

export function fetchGetTagPresets() {
  return request<Api.User.TagData>({ url: '/admin/tags', method: 'get' });
}

export function fetchSaveTagPreset(tag: string) {
  return request<{ presets: string[] }>({ url: '/admin/tags/presets', method: 'post', data: { tag } });
}

export function fetchDeleteTagPreset(tag: string) {
  return request<{ presets: string[] }>({
    url: `/admin/tags/presets/${encodeURIComponent(tag)}`,
    method: 'delete'
  });
}
