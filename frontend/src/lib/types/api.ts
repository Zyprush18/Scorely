export type ApiMessage<T = unknown> = {
  code?: number;
  message?: string;
  data?: T;
  token?: string;
  errors?: string | Record<string, string>;
  pagination?: {
    page: number;
    total_data: number;
    perpage: number;
    total_page: number;
    prev: string;
    next: string;
  };
};
