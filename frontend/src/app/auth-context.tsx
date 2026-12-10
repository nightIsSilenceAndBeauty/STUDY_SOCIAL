import { useCallback, useEffect, useMemo, useState, type PropsWithChildren } from "react";
import * as authApi from "../shared/api/auth";
import type { User } from "../shared/api/types";
import { AuthContext } from "./auth-context-value";

export function AuthProvider({ children }: PropsWithChildren) {
  const [user, setUser] = useState<User | null>(null);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    let active = true;
    const handleUnauthorized = () => setUser(null);
    window.addEventListener("study-social:unauthorized", handleUnauthorized);
    authApi
      .getCurrentUser()
      .then((currentUser) => {
        if (active) setUser(currentUser);
      })
      .catch(() => {
        if (active) setUser(null);
      })
      .finally(() => {
        if (active) setReady(true);
      });
    return () => {
      active = false;
      window.removeEventListener("study-social:unauthorized", handleUnauthorized);
    };
  }, []);

  const signIn = useCallback(async (nickname: string, password: string) => {
    const currentUser = await authApi.login({ nickname, password });
    setUser(currentUser);
    return currentUser;
  }, []);

  const signUp = useCallback(async (nickname: string, displayName: string, password: string) => {
    const currentUser = await authApi.register({
      nickname,
      display_name: displayName.trim(),
      password,
    });
    setUser(currentUser);
    return currentUser;
  }, []);

  const signOut = useCallback(async () => {
    await authApi.logout();
    setUser(null);
  }, []);

  const value = useMemo(
    () => ({ user, ready, signIn, signUp, signOut, updateUser: setUser }),
    [user, ready, signIn, signUp, signOut],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}
