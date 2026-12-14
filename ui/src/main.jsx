import { createRoot } from "react-dom/client";
import { FocusStyleManager } from "@blueprintjs/core";
import "@blueprintjs/icons/lib/css/blueprint-icons.css";
import "@blueprintjs/core/lib/css/blueprint.css";
import "@blueprintjs/select/lib/css/blueprint-select.css";
import "@blueprintjs/datetime/lib/css/blueprint-datetime.css";
import "@blueprintjs/table/lib/css/table.css";
import "./shell.css";
import { App } from "./App.jsx";

FocusStyleManager.onlyShowFocusOnTabs();

const root = document.getElementById("admin-root");
if (!root) {
  throw new Error("missing #admin-root");
}
createRoot(root).render(<App root={root} />);
