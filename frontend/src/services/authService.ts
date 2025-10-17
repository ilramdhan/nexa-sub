import api from './api';
import type { LoginCredentials, LoginResponse } from '@/types/auth';

export const loginUser = async (credentials: LoginCredentials): Promise<LoginResponse> => {
  const response = await api.post<LoginResponse>('/auth/login', credentials);
  return response.data;
};

// We can add registerUser function here later
