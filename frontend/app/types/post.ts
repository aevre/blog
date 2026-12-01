export type PostStatus = "draft" | "published" | "archived";

export interface PostTaxonomy {
  id: number;
  name: string;
  slug: string;
}

export interface PostMeta {
  id: number;
  cover: string;
  title: string;
  summary: string;
  publishedAt: string;
  updatedAt: string;
  readTimeMinutes: number;
  viewCount: number;
  tags: PostTaxonomy[];
  categories: PostTaxonomy[];
}

export interface Post extends PostMeta {
  content: string;
}

export type PostInput = {
  cover: string;
  summary: string;
  title: string;
  content: string;
  tagIds: number[];
  status: PostStatus;
};

export interface PostAdminMeta extends PostMeta {
  status: PostStatus;
}

export interface PostAdminDetail extends Post {
  createdAt: string;
  status: PostStatus;
}
