import React, { createContext, useContext, useState, useCallback } from "react";
import { logout as apiLogout, isLoggedIn } from "../api/client";

interface AuthContextValue {
  loggedIn: boolean;
  signIn: (token: string) => void;
  signOut: () => void;
}

const AuthContext = createContext<AuthContextValue>({
  loggedIn: false,
  signIn: () => {},
  signOut: () => {},
});

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [loggedIn, setLoggedIn] = useState(isLoggedIn);

  const signIn = useCallback((_token: string) => {
    setLoggedIn(true);
  }, []);

  const signOut = useCallback(() => {
    apiLogout();
    setLoggedIn(false);
  }, []);

  return (
    <AuthContext.Provider value={{ loggedIn, signIn, signOut }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  return useContext(AuthContext);
}
