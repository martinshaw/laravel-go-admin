import { createContext, useContext } from "react";

const AdminContext = createContext(null);

export function AdminProvider({ value, children }) {
  return <AdminContext.Provider value={value}>{children}</AdminContext.Provider>;
}

export function useAdmin() {
  const value = useContext(AdminContext);
  if (!value) throw new Error("useAdmin requires AdminProvider");
  return value;
}

export function readAdminConfig(root) {
  const base = (root.dataset.base || "/admin").replace(/\/$/, "") || "/";
  return {
    base,
    csrf: root.dataset.csrf || document.querySelector('meta[name="csrf-token"]')?.content || "",
    brand: root.dataset.brand || "Admin",
    loginPath: root.dataset.loginPath || `${base}/login`,
    guest: root.dataset.guest === "true",
  };
}
