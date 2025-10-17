import api from './api';
import type { PaginatedTasksResponse } from '@/types/task';

export const getTasks = async (params: URLSearchParams): Promise<PaginatedTasksResponse> => {
  const response = await api.get<PaginatedTasksResponse>('/tasks', { params });
  return response.data;
};
