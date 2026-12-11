declare namespace Api {
  namespace Content {
    interface ListQuery {
      page: number;
      pageSize: number;
      keyword?: string;
      is_active?: number | null;
    }

    interface Category {
      id: number;
      parent_id: number;
      parent_name: string | null;
      name: string;
      color: string;
      icon: string;
      sort_order: number;
      is_active: boolean;
    }

    interface CategoryParent {
      id: number;
      name: string;
    }

    interface CategoryList {
      items: Category[];
      total: number;
      page: number;
      pageSize: number;
      parents: CategoryParent[];
    }

    interface CategoryPayload {
      name: string;
      parent_id: number;
      color: string;
      icon: string;
      sort_order: number;
      is_active: boolean;
    }

    interface Banner {
      id: number;
      image: string;
      title: string;
      app_id: number | null;
      url: string;
      sort_order: number;
      is_active: boolean;
    }

    interface BannerList {
      items: Banner[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface BannerPayload {
      image: string;
      title: string;
      app_id: number | null;
      url: string;
      sort_order: number;
      is_active: boolean;
    }

    interface Notice {
      content: string;
      mode: string;
      enabled: boolean;
    }

    interface About {
      app_name: string;
      intro: string;
      qq_group: string;
      qq_key: string;
      qq_url: string;
      qq_channel: string;
      website: string;
      github: string;
      feedback: string;
      donate: string;
      banner_text: string;
      banner_sub: string;
    }

    interface Version {
      version: string;
      url: string;
      update_log: string;
      update_mode: string;
      force_update: boolean;
      size_mb: number;
      release_date: string;
    }
  }
}
