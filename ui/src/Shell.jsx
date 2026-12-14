import { Button, Classes, Menu, MenuItem, Navbar, NavbarGroup, NavbarHeading } from "@blueprintjs/core";
import { useLocation, useNavigate } from "react-router";
import { useAdmin } from "./admin.jsx";

export function Shell({ brand, nav, onLogout, children }) {
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const { brand: fallback } = useAdmin();
  const title = brand || fallback;

  return (
    <div className="admin-app">
      <aside className={`admin-nav ${Classes.DARK}`}>
        <Navbar className={Classes.DARK}>
          <NavbarGroup>
            <NavbarHeading>{title}</NavbarHeading>
          </NavbarGroup>
        </Navbar>
        <Menu>
          <MenuItem
            icon="dashboard"
            text="Dashboard"
            active={pathname === "/"}
            onClick={() => navigate("/")}
          />
          {nav.map((item) => (
            <MenuItem
              key={item.slug}
              icon={item.icon || "th"}
              text={item.label}
              active={pathname === `/${item.slug}` || pathname.startsWith(`/${item.slug}/`)}
              onClick={() => navigate(`/${item.slug}`)}
            />
          ))}
        </Menu>
        <div className="admin-nav-footer">
          <Button icon="log-out" minimal fill alignText="left" text="Sign out" onClick={onLogout} />
        </div>
      </aside>
      <main className="admin-main">{children}</main>
    </div>
  );
}
