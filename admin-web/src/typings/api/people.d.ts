declare namespace Api {
  namespace Contributor {
    interface Item {
      id: number;
      qq: string;
      name: string;
      bio: string;
      sort_order: number;
      avatar: string;
      app_count: number;
    }

    interface Payload {
      qq: string;
      name: string;
      bio: string;
      sort_order: number;
    }

    interface ListData {
      items: Item[];
      total: number;
      page: number;
      pageSize: number;
    }
  }

  namespace User {
    type Role = 'user' | 'admin';

    interface Item {
      id: number;
      username: string;
      nickname: string;
      email: string | null;
      avatar: string;
      bio: string;
      tags: string;
      role: Role;
      is_active: boolean;
      created_at: string;
      last_login_at: string;
    }

    interface Payload {
      nickname: string;
      bio: string;
      tags: string;
      role: Role;
      is_active: boolean;
    }

    interface DeletePreview {
      social_messages: number;
      pm_messages: number;
      pm_conversations: number;
      comments: number;
      group_memberships: number;
      notifications: number;
      lottery_draws: number;
    }

    interface MutePayload {
      group_id?: number;
      until_at?: string | null;
      minutes?: number;
      reason?: string;
    }

    interface TagData {
      presets: string[];
      used: string[];
    }

    interface ListData {
      items: Item[];
      total: number;
      page: number;
      pageSize: number;
    }
  }
}
