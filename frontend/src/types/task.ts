export interface Task {
  id: number;
  user_id: number;
  title: string;
  description: string;
  status: 'To Do' | 'In Progress' | 'Done';
  deadline?: string;
  created_at: string;
  updated_at: string;
}

export interface PaginatedTasksResponse {
  tasks: Task[];
  total: number;
  page: number;
  limit: number;
}

export interface CreateTaskPayload {
  title: string;
  description?: string;
  deadline?: string;
}

export interface UpdateTaskPayload {
  title?: string;
  description?: string;
  status?: 'To Do' | 'In Progress' | 'Done';
  deadline?: string;
}