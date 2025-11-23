export type CampaignStatus =
  | 'recruiting'
  | 'closed'
  | 'lottery_in_progress'
  | 'lottery_completed'
  | 'notified'
  | 'shipping'
  | 'completed';

export interface Campaign {
  id: string;
  name: string;
  start_date: string;
  end_date: string;
  max_winners: number;
  status: CampaignStatus;
  created_at: string;
  updated_at: string;
}

export interface CampaignStatistics {
  total_applications: number;
  by_prefecture: Record<string, number>;
  duplicate_count: number;
  excluded_count: number;
  blacklisted_count: number;
  lottery_candidates: number;
}

export interface CreateCampaignInput {
  name: string;
  start_date: string;
  end_date: string;
  max_winners: number;
}
