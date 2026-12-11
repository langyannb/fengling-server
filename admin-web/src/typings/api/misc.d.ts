declare namespace Api {
  namespace Misc {
    interface CrashReport {
      id: number;
      device: string;
      android_version: string;
      app_version: string;
      stack?: string | null;
      ip: string;
      created_at: string;
    }

    interface CrashList {
      items: CrashReport[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface HarmReport {
      id: number;
      app_id: number;
      app_name: string;
      content: string | null;
      contact: string;
      status: number;
      ip: string;
      created_at: string;
    }

    interface HarmList {
      items: HarmReport[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface UcStatus {
      configured: boolean;
      cookie_len: number;
      updated_at: string;
      note: string;
    }

    interface VideoMessage {
      id: number;
      source: 'group' | 'pm';
      target_id: number;
      user_id: number;
      video: string;
      video_duration: number;
      video_size: number;
      created_at: string;
      username: string | null;
      nickname: string | null;
    }

    interface VideoList {
      items: VideoMessage[];
      total: number;
      page: number;
      pageSize: number;
    }
  }
}
