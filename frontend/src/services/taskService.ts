import api from './api';
import type { PaginatedTasksResponse, CreateTaskPayload, UpdateTaskPayload, Task } from '@/types/task';

export const getTasks = async (params: URLSearchParams): Promise<PaginatedTasksResponse> => {
  const response = await api.get<PaginatedTasksResponse>('/tasks', { params });
  return response.data;
};

export const createTask = async (payload: CreateTaskPayload): Promise<Task> => {
  const response = await api.post<Task>('/tasks', payload);
  return response.data;
};

export const updateTask = async (id: number, payload: UpdateTaskPayload): Promise<Task> => {
  const response = await api.put<Task>(`/tasks/${id}`, payload);
  return response.data;
};

export const deleteTask = async (id: number): Promise<void> => {
  await api.delete(`/tasks/${id}`);
};