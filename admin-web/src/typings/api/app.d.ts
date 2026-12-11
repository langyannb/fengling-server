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
      icon: string;
      screenshots: string;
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
