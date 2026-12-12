import { request } from '../request';

/** 分类列表 */
export function fetchGetCategories(params: Api.Content.ListQuery & { parent_id?: number | null }) {
  return request<Api.Content.CategoryList>({ url: '/admin/categories', method: 'get', params });
}

/** 新增分类 */
export function fetchCreateCategory(data: Api.Content.CategoryPayload) {
  return request<Api.Content.Category>({ url: '/admin/categories', method: 'post', data });
}

/** 更新分类 */
export function fetchUpdateCategory(id: number, data: Api.Content.CategoryPayload) {
  return request<Api.Content.Category>({ url: `/admin/categories/${id}`, method: 'put', data });
}

/** 删除分类 */
export function fetchDeleteCategory(id: number) {
  return request<boolean>({ url: `/admin/categories/${id}`, method: 'delete' });
}

/** 轮播图列表 */
export function fetchGetBanners(params: Api.Content.ListQuery) {
  return request<Api.Content.BannerList>({ url: '/admin/banners', method: 'get', params });
}

/** 新增轮播图 */
export function fetchCreateBanner(data: Api.Content.BannerPayload) {
  return request<Api.Content.Banner>({ url: '/admin/banners', method: 'post', data });
}

/** 更新轮播图 */
export function fetchUpdateBanner(id: number, data: Api.Content.BannerPayload) {
  return request<Api.Content.Banner>({ url: `/admin/banners/${id}`, method: 'put', data });
}

/** 删除轮播图 */
export function fetchDeleteBanner(id: number) {
  return request<boolean>({ url: `/admin/banners/${id}`, method: 'delete' });
}

/** 公告配置 */
export function fetchGetNotice() {
  return request<Api.Content.Notice>({ url: '/admin/notice', method: 'get' });
}

/** 保存公告 */
export function fetchUpdateNotice(data: Api.Content.Notice) {
  return request<Api.Content.Notice>({ url: '/admin/notice', method: 'put', data });
}

/** 关于/联系配置 */
export function fetchGetAbout() {
  return request<Api.Content.About>({ url: '/admin/about', method: 'get' });
}

/** 保存关于/联系配置 */
export function fetchUpdateAbout(data: Api.Content.About) {
  return request<Api.Content.About>({ url: '/admin/about', method: 'put', data });
}

/** 版本配置 */
export function fetchGetVersion() {
  return request<Api.Content.Version>({ url: '/admin/version', method: 'get' });
}

/** 保存版本配置 */
export function fetchUpdateVersion(data: Api.Content.Version) {
  return request<Api.Content.Version>({ url: '/admin/version', method: 'put', data });
}
