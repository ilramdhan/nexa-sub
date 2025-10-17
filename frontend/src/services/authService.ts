import api from './api';
import type { LoginCredentials, LoginResponse, RegisterCredentials, UpdatePasswordCredentials } from '@/types/auth';

export const loginUser = async (credentials: LoginCredentials): Promise<LoginResponse> => {
  const response = await api.post<LoginResponse>('/auth/login', credentials);
  return response.data;
};

export const registerUser = async (credentials: RegisterCredentials): Promise<void> => {
  await api.post('/auth/register', credentials);
};

export const updatePassword = async (credentials: UpdatePasswordCredentials): Promise<void> => {
  await api.put('/auth/password', credentials);
};
