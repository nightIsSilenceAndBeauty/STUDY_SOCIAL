import { request } from "./client";
import type { User } from "./types";

export interface Credentials {
  nickname: string;
  password: string;
}

export interface RegistrationCredentials extends Credentials {
  display_name: string;
}

export function register(credentials: RegistrationCredentials): Promise<User> {
  return request<User>("/api/v1/auth/register", {
    method: "POST",
    body: JSON.stringify(credentials),
  });
}

export function login(credentials: Credentials): Promise<User> {
  return request<User>("/api/v1/auth/login", {
    method: "POST",
    body: JSON.stringify(credentials),
  });
}

export function logout(): Promise<void> {
  return request<void>("/api/v1/auth/logout", { method: "POST" });
}

export function getCurrentUser(): Promise<User> {
  return request<User>("/api/v1/me");
}
