import { useCallback, useEffect, useMemo, useState } from "react";
import { Callout, H1, Intent, NonIdealState, Spinner } from "@blueprintjs/core";
import {
  Navigate,
  Outlet,
  RouterProvider,
  createBrowserRouter,
  useLocation,
  useNavigate,
  useParams,
  useOutletContext,
  useSearchParams,
} from "react-router";
import { AdminProvider, readAdminConfig, useAdmin } from "./admin.jsx";
import { api } from "./api.js";
import { Login } from "./Login.jsx";
import { ResourceFormRoute } from "./ResourceForm.jsx";
import { ResourceList } from "./ResourceList.jsx";
import { Shell } from "./Shell.jsx";

export function App({ root }) {
  const config = useMemo(() => readAdminConfig(root), [root]);
  const router = useMemo(() => createAppRouter(config.base), [config.base]);
  return (
    <AdminProvider value={config}>
      <RouterProvider router={router} />
    </AdminProvider>
  );
}

function createAppRouter(basename) {
  return createBrowserRouter(
    [
      { path: "/login", element: <LoginRoute /> },
      {
        path: "/",
        element: <AuthedLayout />,
        children: [
          { index: true, element: <Dashboard /> },
          {
            path: ":slug",
            element: <ResourceLayout />,
            children: [
              { path: "create", element: <ResourceFormRoute operation="create" /> },
              { path: ":id/edit", element: <ResourceFormRoute operation="edit" /> },
            ],
          },
        ],
      },
      { path: "*", element: <Navigate to="/" replace /> },
    ],
    { basename: basename === "/" ? undefined : basename },
  );
}

function LoginRoute() {
  const { base, csrf, brand, guest } = useAdmin();
  if (!guest) return <Navigate to="/" replace />;
  return <Login base={base} csrf={csrf} brand={brand} />;
}

function AuthedLayout() {
  const { base, csrf, brand, guest, loginPath } = useAdmin();
  const [boot, setBoot] = useState(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (guest) return;
    let cancel = false;
    api(base, csrf, "GET", "/api/bootstrap")
      .then((data) => {
        if (!cancel) setBoot(data);
      })
      .catch((err) => {
        if (cancel) return;
        if (err.status === 401) {
          window.location.href = loginPath;
          return;
        }
        setError(err.message || "Could not load the panel.");
      });
    return () => {
      cancel = true;
    };
  }, [base, csrf, guest, loginPath]);

  async function onLogout() {
    try {
      const data = await api(base, csrf, "POST", "/logout");
      window.location.href = data?.redirect || loginPath;
    } catch {
      window.location.href = loginPath;
    }
  }

  if (guest) return <Navigate to="/login" replace />;
  if (error) return <Callout intent={Intent.DANGER}>{error}</Callout>;
  if (!boot) return <Spinner />;

  return (
    <Shell brand={boot.panel?.brand || brand} nav={boot.nav || []} onLogout={onLogout}>
      <Outlet context={{ boot }} />
    </Shell>
  );
}

function ResourceLayout() {
  const { slug, id } = useParams();
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { boot } = useOutletContext();
  const [resourceDisplay, setResourceDisplay] = useState(null);
  const [listEpoch, setListEpoch] = useState(0);
  const panelDisplay = boot?.panel?.formDisplay === "page" ? "page" : "pane";
  const display = resourceDisplay || panelDisplay;
  const formOpen = /\/create$/.test(pathname) || /\/[^/]+\/edit$/.test(pathname);
  const pageMode = display === "page" && formOpen;
  const search = searchParams.toString();

  useEffect(() => {
    setResourceDisplay(null);
    setListEpoch(0);
  }, [slug]);

  const refreshList = useCallback(() => {
    setListEpoch((n) => n + 1);
  }, []);

  const closeForm = useCallback(() => {
    navigate({ pathname: `/${slug}`, search: search ? `?${search}` : "" });
  }, [navigate, slug, search]);

  const onFormSaved = useCallback(() => {
    refreshList();
    closeForm();
  }, [refreshList, closeForm]);

  const formContext = { variant: display === "pane" ? "pane" : "page", boot, onFormSaved, onFormClose: closeForm };

  return (
    <div
      className={
        !pageMode && formOpen ? "admin-resource-layout admin-split" : "admin-resource-layout"
      }
    >
      {!pageMode ? (
        <div className={formOpen ? "admin-split__table" : "admin-resource-layout__body"}>
          <ResourceList
            selectedId={id || null}
            listEpoch={listEpoch}
            onMeta={(meta) => {
              if (meta?.formDisplay === "page" || meta?.formDisplay === "pane") {
                setResourceDisplay(meta.formDisplay);
              }
            }}
          />
        </div>
      ) : null}
      {formOpen ? (
        pageMode ? (
          <Outlet context={formContext} />
        ) : (
          <aside className="admin-split__pane">
            <Outlet context={formContext} />
          </aside>
        )
      ) : null}
    </div>
  );
}

function Dashboard() {
  const { boot } = useOutletContext();
  const { brand } = useAdmin();
  return (
    <div>
      <H1>{boot?.panel?.brand || brand}</H1>
      <NonIdealState icon="applications" title="Select a resource" description="Choose a resource from the sidebar." />
    </div>
  );
}
