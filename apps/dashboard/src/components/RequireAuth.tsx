import { useEffect } from "react";
import { Navigate, Outlet, useNavigate } from "react-router";
import { useApp } from "../state/app";

export function RequireAuth() {
  const { accessToken, previewMode } = useApp();
  return accessToken || previewMode ? <Outlet /> : <Navigate to="/login" replace />;
}

export function SessionExpiryHandler() {
  const { sessionExpired, clearSessionExpired, showToast } = useApp();
  const navigate = useNavigate();

  useEffect(() => {
    if (!sessionExpired) return;

    clearSessionExpired();
    showToast("Your session expired. Sign in again.", "info");
    navigate("/login", { replace: true });
  }, [sessionExpired, clearSessionExpired, showToast, navigate]);

  return null;
}
