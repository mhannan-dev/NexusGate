import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter, Navigate, Route, Routes as RouterRoutes } from "react-router";
import "./index.css";
import { AppProvider } from "./state/app";
import { Layout } from "./components/Layout";
import { RequireAuth, SessionExpiryHandler } from "./components/RequireAuth";
import { Overview } from "./pages/Overview";
import { Routes } from "./pages/Routes";
import { Services } from "./pages/Services";
import { ApiKeys } from "./pages/ApiKeys";
import { Policies } from "./pages/Policies";
import { Config } from "./pages/Config";
import { Audit } from "./pages/Audit";
import { Login } from "./pages/Login";
import { AccountProfile, AccountSecurity } from "./pages/Account";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <BrowserRouter>
      <AppProvider>
        <SessionExpiryHandler />
        <RouterRoutes>
          <Route path="/" element={<Login />} />
          <Route path="login" element={<Login />} />
          <Route element={<RequireAuth />}>
            <Route element={<Layout />}>
              <Route path="dashboard" element={<Overview />} />
              <Route path="routes" element={<Routes />} />
              <Route path="services" element={<Services />} />
              <Route path="api-keys" element={<ApiKeys />} />
              <Route path="policies" element={<Policies />} />
              <Route path="config" element={<Config />} />
              <Route path="audit" element={<Audit />} />
              <Route path="account" element={<Navigate to="/account/profile" replace />} />
              <Route path="account/profile" element={<AccountProfile />} />
              <Route path="account/security" element={<AccountSecurity />} />
              <Route path="*" element={<Overview />} />
            </Route>
          </Route>
        </RouterRoutes>
      </AppProvider>
    </BrowserRouter>
  </StrictMode>,
);
