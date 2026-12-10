import { createContext } from "react";
import type { User } from "../shared/api/types";

export interface AuthContextValue {
  user: User | null;
  ready: boolean;
  signIn: (nickname: string, password: string) => Promise<User>;
  signUp: (nickname: string, displayName: string, password: string) => Promise<User>;
  signOut: () => Promise<void>;
  updateUser: (user: User) => void;
}

export const AuthContext = createContext<AuthContextValue | null>(null);
