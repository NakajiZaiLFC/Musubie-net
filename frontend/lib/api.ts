import { Campaign, CreateCampaignInput } from '@/types/campaign';
import { Application, LotteryResult } from '@/types/application';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1';

export class ApiClient {
  private baseURL: string;
  private token: string | null = null;

  constructor(baseURL: string = API_BASE_URL) {
    this.baseURL = baseURL;
  }

  setToken(token: string) {
    this.token = token;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const headers: HeadersInit = {
      'Content-Type': 'application/json',
      ...(this.token && { Authorization: `Bearer ${this.token}` }),
      ...options.headers,
    };

    const response = await fetch(`${this.baseURL}${endpoint}`, {
      ...options,
      headers,
    });

    if (!response.ok) {
      const error = await response.text();
      throw new Error(`API Error: ${response.status} - ${error}`);
    }

    return response.json();
  }

  // Campaign APIs
  async getCampaigns(): Promise<Campaign[]> {
    return this.request<Campaign[]>('/campaigns');
  }

  async getCampaign(id: string): Promise<Campaign> {
    return this.request<Campaign>(`/campaigns/${id}`);
  }

  async createCampaign(data: CreateCampaignInput): Promise<Campaign> {
    return this.request<Campaign>('/campaigns', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async updateCampaign(id: string, data: Partial<Campaign>): Promise<Campaign> {
    return this.request<Campaign>(`/campaigns/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async deleteCampaign(id: string): Promise<void> {
    return this.request<void>(`/campaigns/${id}`, {
      method: 'DELETE',
    });
  }

  // Application APIs
  async getApplications(campaignId: string): Promise<Application[]> {
    return this.request<Application[]>(`/campaigns/${campaignId}/applications`);
  }

  async getApplication(id: string): Promise<Application> {
    return this.request<Application>(`/applications/${id}`);
  }

  // 判定処理
  async detectDuplicates(campaignId: string): Promise<void> {
    return this.request<void>(`/campaigns/${campaignId}/detect-duplicates`, {
      method: 'POST',
    });
  }

  async checkPastWinners(campaignId: string): Promise<void> {
    return this.request<void>(`/campaigns/${campaignId}/check-past-winners`, {
      method: 'POST',
    });
  }

  async matchBlacklist(campaignId: string): Promise<void> {
    return this.request<void>(`/campaigns/${campaignId}/match-blacklist`, {
      method: 'POST',
    });
  }

  // レビュー承認/除外
  async reviewApplication(
    id: string,
    action: 'approve' | 'exclude',
    reason?: string
  ): Promise<Application> {
    return this.request<Application>(`/applications/${id}/review`, {
      method: 'PATCH',
      body: JSON.stringify({ action, reason }),
    });
  }

  // 抽選処理
  async executeLottery(
    campaignId: string,
    maxWinners: number,
    enableRegionalBalance: boolean = false
  ): Promise<LotteryResult> {
    return this.request<LotteryResult>(`/campaigns/${campaignId}/lottery`, {
      method: 'POST',
      body: JSON.stringify({
        max_winners: maxWinners,
        enable_regional_balance: enableRegionalBalance,
      }),
    });
  }

  async getLotteryResult(campaignId: string): Promise<LotteryResult> {
    return this.request<LotteryResult>(`/campaigns/${campaignId}/lottery-result`);
  }

  // 統計・レポート
  async getCampaignStatistics(campaignId: string): Promise<any> {
    return this.request<any>(`/campaigns/${campaignId}/statistics`);
  }

  async getReport(campaignId: string): Promise<Blob> {
    const response = await fetch(`${this.baseURL}/campaigns/${campaignId}/report`, {
      headers: {
        ...(this.token && { Authorization: `Bearer ${this.token}` }),
      },
    });
    return response.blob();
  }

  // CSV I/O
  async importCSV(campaignId: string, file: File): Promise<{ success: boolean; message: string }> {
    const formData = new FormData();
    formData.append('file', file);

    const response = await fetch(`${this.baseURL}/campaigns/${campaignId}/import`, {
      method: 'POST',
      headers: {
        ...(this.token && { Authorization: `Bearer ${this.token}` }),
      },
      body: formData,
    });

    if (!response.ok) {
      throw new Error(`Import failed: ${response.statusText}`);
    }

    return response.json();
  }

  async exportCSV(campaignId: string, type: 'winners' | 'all' = 'winners'): Promise<Blob> {
    const response = await fetch(
      `${this.baseURL}/campaigns/${campaignId}/export?type=${type}`,
      {
        headers: {
          ...(this.token && { Authorization: `Bearer ${this.token}` }),
        },
      }
    );

    if (!response.ok) {
      throw new Error(`Export failed: ${response.statusText}`);
    }

    return response.blob();
  }

  // Blacklist APIs
  async getBlacklist(): Promise<any[]> {
    return this.request<any[]>('/blacklist');
  }

  async searchBlacklist(query: string): Promise<any[]> {
    return this.request<any[]>(`/blacklist/search?q=${encodeURIComponent(query)}`);
  }

  async addToBlacklist(data: any): Promise<any> {
    return this.request<any>('/blacklist', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async removeFromBlacklist(id: string): Promise<void> {
    return this.request<void>(`/blacklist/${id}`, {
      method: 'DELETE',
    });
  }
}

export const apiClient = new ApiClient();
