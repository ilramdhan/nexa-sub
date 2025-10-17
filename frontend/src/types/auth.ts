export interface UpdatePasswordCredentials {
  old_password: string;
  new_password: string;
}

export interface RegisterCredentials {
  name: string;
  username: string;
  password: string;
}

export interface LoginCredentials {
  username: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  id: number;
  name: string;
  username: string;
  role: string;
}

export interface User {
  id: number;
  name: string;
  username: string;
  role: string;
}
