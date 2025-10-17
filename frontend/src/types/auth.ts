export interface LoginCredentials {
  username: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  id: number;
  name: string;
  role: string;
}

export interface User {
  id: number;
  name: string;
  role: string;
}
