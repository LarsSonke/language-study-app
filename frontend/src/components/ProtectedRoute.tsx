import { Navigate } from "react-router-dom";
import { useAuth } from "./AuthContext";
import type React from "react";

export default function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { loggedIn } = useAuth();
  if (!loggedIn) return <Navigate to="/login" replace />;
  return <>{children}</>;
}
