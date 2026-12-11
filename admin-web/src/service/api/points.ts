import { request } from '../request';

/** 积分用户列表 */
export function fetchGetPointsUsers(params: { page: number; pageSize: number; keyword?: string }) {
  return request<Api.Points.UserList>({ url: '/admin/points/users', method: 'get', params });
}

/** 手动调整积分 */
export function fetchAdjustPoints(data: { user_id: number; amount: number; reason: string }) {
  return request<{ user_id: number; amount: number; balance: number }>({
    url: '/admin/points/adjust',
    method: 'post',
    data
  });
}

/** 积分日志 */
export function fetchGetPointsLogs(params: {
  page: number;
  pageSize: number;
  user_id?: number;
  type?: string;
  keyword?: string;
}) {
  return request<Api.Points.LogList>({ url: '/admin/points/logs', method: 'get', params });
}

/** 邀请记录 */
export function fetchGetInvites(params: { page: number; pageSize: number; keyword?: string }) {
  return request<Api.Invite.List>({ url: '/admin/invites', method: 'get', params });
}

/** 任务配置 */
export function fetchGetTasks() {
  return request<Api.Task.Item[]>({ url: '/admin/tasks', method: 'get' });
}

export function fetchSaveTask(id: number | null, data: Api.Task.Payload) {
  return request<Api.Task.Item>({
    url: id ? `/admin/tasks/${id}` : '/admin/tasks',
    method: id ? 'put' : 'post',
    data
  });
}

export function fetchDeleteTask(id: number) {
  return request<boolean>({ url: `/admin/tasks/${id}`, method: 'delete' });
}
