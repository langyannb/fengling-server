declare namespace Api {
  namespace Apps {
    interface SearchParams {
      page: number;
      pageSize: number;
      keyword?: string;
      category_id?: number | null;
      is_active?: number | null;
    }

    interface Item {
      id: number;
      name: string;
      icon: string;
      category_id: number | null;
      category_name: string | null;
      package_name: string;
      version: string;
      download_count: number;
      rating: number;
      sort_order: number;
      description: string | null;
      screenshots: string | null;
      is_active: boolean;
      is_new: boolean;
      is_featured: boolean;
      is_top: boolean;
      release_date: string;
      contributor_qq: string;
      updated_at: string;
    }

    interface UpdatePayload {
      name: string;
      category_id: number | null;
      package_name: string;
      version: string;
      download_count: number;
      rating: number;
      sort_order: number;
      description: string;
      is_active: boolean;
      is_new: boolean;
      is_featured: boolean;
      is_top: boolean;
      release_date: string;
      contributor_qq: string;
      icon: string;
      screenshots: string;
    }

    interface PanLink {
      id: number;
      app_id: number;
      pan_type: string;
      label: string;
      url: string;
      password: string;
      sort_order: number;
      is_active: boolean;
    }

    interface PanLinkPayload {
      pan_type: string;
      label: string;
      url: string;
      password: string;
      sort_order: number;
      is_active: boolean;
    }

    interface Category {
      id: number;
      name: string;
      color: string;
    }

    interface ListData {
      items: Item[];
      total: number;
      page: number;
      pageSize: number;
      categories: Category[];
    }
  }
}
