export interface FriendLink {
  id: number;
  avatar: string;
  name: string;
  url: string;
  description: string;
}

export type LinkStatus = "abnormal" | "normal";
export type LinkReviewStatus = "pending" | "approved" | "rejected";

export interface AdminFriendLink {
  id: number;
  submitterID: number;
  name: string;
  url: string;
  description: string;
  avatar: string;
  status: LinkStatus;
  reviewStatus: LinkReviewStatus;
  reviewedAt?: string;
  rejectionReason?: string;
  version: number;
  sortOrder: number;
  categoryId: Array<number>;
  createdAt: string;
  updatedAt: string;
}
