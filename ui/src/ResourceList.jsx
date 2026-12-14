import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  Alert,
  Button,
  Callout,
  H2,
  InputGroup,
  Intent,
  NonIdealState,
  NumericInput,
  Spinner,
  Switch,
} from "@blueprintjs/core";
import { Cell, Column, ColumnHeaderCell, EditableCell, SelectionModes, Table2 } from "@blueprintjs/table";
import { useNavigate, useParams, useSearchParams } from "react-router";
import { useAdmin } from "./admin.jsx";
import { api } from "./api.js";
import { formatCell } from "./format.js";

const PER_PAGE = 30;
const ACTIONS_WIDTH = 108;
const MIN_COLUMN_WIDTH = 72;

export function ResourceList({ selectedId, listEpoch = 0, onMeta }) {
  const { slug } = useParams();
  const { base, csrf } = useAdmin();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const searchKey = searchParams.toString();

  const [rows, setRows] = useState([]);
  const [meta, setMeta] = useState(null);
  const [total, setTotal] = useState(0);
  const [currentPage, setCurrentPage] = useState(0);
  const [lastPage, setLastPage] = useState(1);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);
  const [query, setQuery] = useState(searchParams.get("search") || "");
  const [pending, setPending] = useState(null);
  const [tableWidth, setTableWidth] = useState(0);
  const [columnWidths, setColumnWidths] = useState([]);
  const [drafts, setDrafts] = useState({});
  const [saving, setSaving] = useState(false);
  const tableRef = useRef(null);
  const loadingMoreRef = useRef(false);
  const pageRef = useRef({ current: 0, last: 1 });

  const sort = searchParams.get("sort") || "";
  const dir = searchParams.get("dir") === "desc" ? "desc" : "asc";
  const columns = meta?.table?.columns || [];
  const columnNames = columns.map((c) => c.name).join("\0");
  const dirty = Object.keys(drafts).length > 0;

  const listQuery = useCallback(
    (pageNum) => {
      const params = new URLSearchParams(searchParams);
      params.set("page", String(pageNum));
      params.set("per", String(PER_PAGE));
      const q = params.toString();
      return `/api/${slug}?${q}`;
    },
    [searchParams, slug],
  );

  useEffect(() => {
    const node = tableRef.current;
    if (!node || typeof ResizeObserver === "undefined") return;
    const sync = () => setTableWidth(node.clientWidth);
    sync();
    const observer = new ResizeObserver(sync);
    observer.observe(node);
    return () => observer.disconnect();
  }, [loading, rows.length]);

  useEffect(() => {
    setColumnWidths((prev) => {
      const expected = columns.length + 1;
      if (!(tableWidth > 0) || columns.length === 0) {
        return columnWidthsFor(tableWidth, columns);
      }
      if (!prev.length || prev.length !== expected) {
        return columnWidthsFor(tableWidth, columns);
      }
      return fillWidthsToContainer(prev, tableWidth);
    });
    // columnNames captures column identity; columns is read from the latest render.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [tableWidth, columnNames]);

  useEffect(() => {
    setQuery(searchParams.get("search") || "");
  }, [searchKey]);

  useEffect(() => {
    let cancel = false;
    setLoading(true);
    setError("");
    setDrafts({});
    setRows([]);
    setCurrentPage(0);
    pageRef.current = { current: 0, last: 1 };
    api(base, csrf, "GET", listQuery(1))
      .then((data) => {
        if (cancel) return;
        const nextRows = data.data || [];
        setRows(nextRows);
        setMeta(data.meta || null);
        setTotal(data.total || 0);
        setCurrentPage(data.current_page || 1);
        setLastPage(data.last_page || 1);
        pageRef.current = {
          current: data.current_page || 1,
          last: data.last_page || 1,
        };
        onMeta?.(data.meta);
      })
      .catch((err) => {
        if (!cancel) setError(err.message || "Could not load records.");
      })
      .finally(() => {
        if (!cancel) setLoading(false);
      });
    return () => {
      cancel = true;
    };
  }, [base, csrf, slug, searchKey, listEpoch, listQuery]);

  function updateQuery(next, replace) {
    const nextParams = new URLSearchParams(searchParams);
    for (const [key, value] of Object.entries(next)) {
      if (value == null || value === "") nextParams.delete(key);
      else nextParams.set(key, String(value));
    }
    nextParams.delete("page");
    setSearchParams(nextParams, { replace: !!replace });
  }

  useEffect(() => {
    const handle = setTimeout(() => {
      if (query === (searchParams.get("search") || "")) return;
      updateQuery({ search: query }, true);
    }, 250);
    return () => clearTimeout(handle);
  }, [query]);

  const loadMore = useCallback(async () => {
    const { current, last } = pageRef.current;
    if (loadingMoreRef.current || current >= last) return;
    loadingMoreRef.current = true;
    setLoadingMore(true);
    try {
      const data = await api(base, csrf, "GET", listQuery(current + 1));
      const next = data.data || [];
      setRows((prev) => {
        const seen = new Set(prev.map((row) => String(row.id)));
        const merged = [...prev];
        for (const row of next) {
          if (!seen.has(String(row.id))) merged.push(row);
        }
        return merged;
      });
      const pageNum = data.current_page || current + 1;
      const lastNum = data.last_page || last;
      setCurrentPage(pageNum);
      setLastPage(lastNum);
      setTotal(data.total || 0);
      pageRef.current = { current: pageNum, last: lastNum };
    } catch (err) {
      setError(err.message || "Could not load more records.");
    } finally {
      loadingMoreRef.current = false;
      setLoadingMore(false);
    }
  }, [base, csrf, listQuery]);

  function onVisibleCellsChange(rowIndices) {
    const end = rowIndices?.rowIndexEnd;
    if (typeof end !== "number") return;
    if (end >= rows.length - 8) loadMore();
  }

  function toggleSort(col) {
    if (!col.sortable) return;
    if (sort !== col.name) {
      updateQuery({ sort: col.name, dir: "asc" });
      return;
    }
    if (dir === "asc") {
      updateQuery({ sort: col.name, dir: "desc" });
      return;
    }
    updateQuery({ sort: "", dir: "" });
  }

  function rowValue(row, column) {
    const id = String(row.id);
    if (drafts[id] && Object.prototype.hasOwnProperty.call(drafts[id], column)) {
      return drafts[id][column];
    }
    return row[column];
  }

  function setDraftValue(row, column, value) {
    const id = String(row.id);
    const original = row[column];
    setDrafts((prev) => {
      const current = { ...(prev[id] || {}) };
      const same =
        value === original ||
        (value == null && original == null) ||
        String(value) === String(original ?? "");
      if (same) delete current[column];
      else current[column] = value;
      const next = { ...prev };
      if (Object.keys(current).length === 0) delete next[id];
      else next[id] = current;
      return next;
    });
  }

  async function saveDirty() {
    setSaving(true);
    setError("");
    try {
      for (const [id, fields] of Object.entries(drafts)) {
        const row = rows.find((item) => String(item.id) === id);
        if (!row) continue;
        const body = { ...row, ...fields };
        delete body.id;
        delete body.created_at;
        delete body.updated_at;
        await api(base, csrf, "PUT", `/api/${slug}/records/${id}`, body);
        setRows((prev) =>
          prev.map((item) => (String(item.id) === id ? { ...item, ...fields } : item)),
        );
      }
      setDrafts({});
    } catch (err) {
      setError(err.message || "Could not save changes.");
    } finally {
      setSaving(false);
    }
  }

  async function destroy() {
    if (!pending) return;
    const id = pending;
    setPending(null);
    await api(base, csrf, "DELETE", `/api/${slug}/records/${id}`);
    setRows((prev) => prev.filter((row) => String(row.id) !== String(id)));
    setDrafts((prev) => {
      const next = { ...prev };
      delete next[String(id)];
      return next;
    });
    setTotal((n) => Math.max(0, n - 1));
  }

  const resolvedColumnWidths = useMemo(() => {
    const expected = columns.length + 1;
    if (columnWidths.length === expected) {
      return tableWidth > 0 ? fillWidthsToContainer(columnWidths, tableWidth) : columnWidths;
    }
    return columnWidthsFor(tableWidth, columns);
  }, [columnWidths, columns, tableWidth]);

  const deps = useMemo(
    () => [rows, sort, dir, selectedId, listEpoch, tableWidth, drafts, resolvedColumnWidths],
    [rows, sort, dir, selectedId, listEpoch, tableWidth, drafts, resolvedColumnWidths],
  );

  function onColumnWidthChanged(index, size) {
    setColumnWidths((prev) => {
      const expected = columns.length + 1;
      const base =
        prev.length === expected ? [...prev] : columnWidthsFor(tableWidth, columns);
      if (index < 0 || index >= base.length) return base;
      const actionsIndex = base.length - 1;
      if (index === actionsIndex) {
        base[index] = ACTIONS_WIDTH;
      } else {
        base[index] = Math.max(MIN_COLUMN_WIDTH, Math.round(size));
      }
      return fillWidthsToContainer(base, tableWidth, index);
    });
  }

  if (loading && rows.length === 0) return <Spinner />;
  if (error && rows.length === 0) return <Callout intent={Intent.DANGER}>{error}</Callout>;
  if (!meta) return null;

  return (
    <div className="admin-resource">
      <div className="admin-toolbar">
        <H2>{meta?.label || slug}</H2>
        <InputGroup
          className="admin-search"
          leftIcon="search"
          placeholder="Search"
          value={query}
          onValueChange={setQuery}
        />
        {dirty ? (
          <Button intent={Intent.PRIMARY} icon="floppy-disk" text="Save" loading={saving} onClick={saveDirty} />
        ) : null}
        {meta?.can?.create ? (
          <Button
            intent={Intent.PRIMARY}
            icon="plus"
            text={meta?.createLabel || `Create ${meta?.modelLabel || "record"}`}
            onClick={() => navigate(`/${slug}/create`)}
          />
        ) : null}
      </div>
      {error ? <Callout intent={Intent.DANGER} style={{ marginBottom: 12 }}>{error}</Callout> : null}
      {rows.length === 0 ? (
        <NonIdealState icon="search" title="No records" />
      ) : (
        <div className="admin-table" ref={tableRef}>
          <Table2
            numRows={rows.length}
            enableRowHeader={false}
            enableGhostCells={false}
            selectionModes={SelectionModes.NONE}
            defaultRowHeight={44}
            columnWidths={resolvedColumnWidths}
            cellRendererDependencies={deps}
            onColumnWidthChanged={onColumnWidthChanged}
            onVisibleCellsChange={onVisibleCellsChange}
          >
            {columns.map((col, columnIndex) => (
              <Column
                key={col.name}
                name={headerLabel(col, sort, dir)}
                columnHeaderCellRenderer={() => (
                  <ColumnHeaderCell
                    name={headerLabel(col, sort, dir)}
                    nameRenderer={(name) =>
                      col.sortable ? (
                        <button
                          type="button"
                          className="admin-table-sort"
                          onClick={(event) => {
                            event.preventDefault();
                            event.stopPropagation();
                            toggleSort(col);
                          }}
                          onMouseDown={(event) => event.stopPropagation()}
                        >
                          {name}
                        </button>
                      ) : (
                        <span className="admin-table-sort admin-table-sort--static">{name}</span>
                      )
                    }
                  />
                )}
                cellRenderer={(rowIndex) => {
                  const row = rows[rowIndex];
                  if (!row) return <Cell />;
                  return (
                    <InlineFieldCell
                      col={col}
                      columnIndex={columnIndex}
                      row={row}
                      rowIndex={rowIndex}
                      value={rowValue(row, col.name)}
                      selected={String(row.id) === String(selectedId)}
                      dirty={Boolean(
                        drafts[String(row.id)] &&
                          Object.prototype.hasOwnProperty.call(drafts[String(row.id)], col.name),
                      )}
                      onChange={(next) => setDraftValue(row, col.name, next)}
                    />
                  );
                }}
              />
            ))}
            <Column
              name=""
              columnHeaderCellRenderer={() => <ColumnHeaderCell name="" />}
              cellRenderer={(rowIndex) => {
                const id = rows[rowIndex]?.id;
                return (
                  <Cell truncated={false} interactive className="admin-table-actions-cell">
                    <div className="admin-table-actions">
                      <Button
                        small
                        minimal
                        icon="edit"
                        aria-label="Edit"
                        active={String(id) === String(selectedId)}
                        onClick={() => navigate(`/${slug}/${id}/edit`)}
                      />
                      <Button
                        small
                        minimal
                        icon="trash"
                        intent={Intent.DANGER}
                        aria-label="Delete"
                        onClick={() => setPending(id)}
                      />
                    </div>
                  </Cell>
                );
              }}
            />
          </Table2>
          {loadingMore ? <div className="admin-table-more">Loading more…</div> : null}
          {!loadingMore && currentPage >= lastPage && total > PER_PAGE ? (
            <div className="admin-table-more admin-table-more--done">
              {total} records
            </div>
          ) : null}
        </div>
      )}
      <Alert
        isOpen={pending != null}
        intent={Intent.DANGER}
        icon="trash"
        cancelButtonText="Cancel"
        confirmButtonText="Delete"
        onCancel={() => setPending(null)}
        onConfirm={destroy}
      >
        <p>Delete this record?</p>
      </Alert>
    </div>
  );
}

function headerLabel(col, sort, dir) {
  if (sort !== col.name) return col.label;
  return `${col.label} ${dir === "desc" ? "↓" : "↑"}`;
}

function InlineFieldCell({
  col,
  columnIndex,
  row,
  rowIndex,
  value,
  selected,
  dirty,
  onChange,
  // Blueprint Table cloneElement injects layout styles onto the cellRenderer root.
  style,
  ...cellProps
}) {
  const className = dirty ? "admin-table-cell admin-table-cell--dirty" : "admin-table-cell";
  const intent = dirty ? Intent.WARNING : selected ? Intent.PRIMARY : undefined;

  if (col.name === "id") {
    return (
      <Cell
        {...cellProps}
        style={style}
        truncated={false}
        className={`${className} admin-table-cell--readonly admin-table-cell--cursor-default`}
        intent={selected ? Intent.PRIMARY : undefined}
      >
        <div className="admin-table-inline admin-table-inline--readonly">{formatCell(value)}</div>
      </Cell>
    );
  }

  if (col.type === "boolean") {
    return (
      <Cell
        {...cellProps}
        style={style}
        truncated={false}
        interactive
        className={`${className} admin-table-cell--cursor-pointer`}
        intent={intent}
      >
        <div className="admin-table-inline admin-table-inline--boolean">
          <Switch
            checked={asBool(value)}
            innerLabel="No"
            innerLabelChecked="Yes"
            onChange={(e) => onChange(e.target.checked)}
          />
        </div>
      </Cell>
    );
  }

  if (col.type === "date") {
    return (
      <Cell
        {...cellProps}
        style={style}
        truncated={false}
        interactive
        className={`${className} admin-table-cell--cursor-pointer`}
        intent={intent}
      >
        <div className="admin-table-inline">
          <InputGroup
            type="date"
            small
            fill
            value={toDateValue(value)}
            onValueChange={(next) => onChange(next || "")}
          />
        </div>
      </Cell>
    );
  }

  if (col.type === "integer" || col.type === "numeric") {
    return (
      <Cell
        {...cellProps}
        style={style}
        truncated={false}
        interactive
        className={`${className} admin-table-cell--cursor-text`}
        intent={intent}
      >
        <div className="admin-table-inline">
          <NumericInput
            fill
            small
            buttonPosition="none"
            allowNumericCharactersOnly
            value={value ?? ""}
            minorStepSize={col.type === "integer" ? null : 0.01}
            onValueChange={(_num, str) => {
              if (str === "") {
                onChange("");
                return;
              }
              const n = col.type === "integer" ? Number.parseInt(str, 10) : Number.parseFloat(str);
              onChange(Number.isFinite(n) ? n : str);
            }}
          />
        </div>
      </Cell>
    );
  }

  const inputType =
    col.type === "email" ? "email" : col.type === "url" ? "url" : col.type === "textarea" ? "text" : "text";

  return (
    <EditableCell
      {...cellProps}
      style={style}
      value={value == null ? "" : String(value)}
      truncated={false}
      className={`${className} admin-table-cell--cursor-text`}
      intent={intent}
      rowIndex={rowIndex}
      columnIndex={columnIndex}
      editableTextProps={{ className: "admin-table-editable", type: inputType }}
      onChange={(next) => onChange(next)}
      onConfirm={(next) => onChange(next)}
    />
  );
}

function asBool(value) {
  return value === true || value === "true" || value === 1 || value === "1";
}

function toDateValue(value) {
  if (value == null || value === "") return "";
  const text = String(value);
  if (/^\d{4}-\d{2}-\d{2}/.test(text)) return text.slice(0, 10);
  const date = new Date(text);
  if (Number.isNaN(date.getTime())) return "";
  return date.toISOString().slice(0, 10);
}

function preferredColumnWidth(col) {
  if (!col) return 160;
  if (col.name === "id") return 72;
  if (col.type === "boolean") return 110;
  if (col.type === "integer" || col.type === "numeric") return 120;
  if (col.type === "date") return 140;
  if (col.type === "email" || col.type === "url") return 200;
  return 180;
}

function columnWidthsFor(tableWidth, columns) {
  const dataColumnCount = columns.length;
  const count = Math.max(dataColumnCount, 0) + 1;
  const prefs = columns.map(preferredColumnWidth);
  if (!(tableWidth > 0)) {
    return [...prefs.map((w) => w || 160), ACTIONS_WIDTH].slice(0, count);
  }
  const available = Math.max(tableWidth, ACTIONS_WIDTH + dataColumnCount * MIN_COLUMN_WIDTH);
  const usable = Math.max(available - ACTIONS_WIDTH, dataColumnCount * MIN_COLUMN_WIDTH);
  const prefTotal = prefs.reduce((sum, w) => sum + w, 0) || 1;
  const widths = prefs.map((pref) => Math.max(MIN_COLUMN_WIDTH, Math.floor((pref / prefTotal) * usable)));
  widths.push(ACTIONS_WIDTH);
  return fillWidthsToContainer(widths, available);
}

/** Keep column widths summing to the container; absorb slack into a flexible column. */
function fillWidthsToContainer(widths, tableWidth, avoidIndex = -1) {
  if (!(tableWidth > 0) || !widths.length) return widths;
  const next = widths.map((w) => Math.max(MIN_COLUMN_WIDTH, Math.round(w)));
  const actionsIndex = next.length - 1;
  next[actionsIndex] = ACTIONS_WIDTH;

  const flexible = [];
  for (let i = 0; i < actionsIndex; i += 1) {
    if (i !== avoidIndex) flexible.push(i);
  }
  if (flexible.length === 0 && actionsIndex > 0) {
    flexible.push(avoidIndex >= 0 && avoidIndex !== 0 ? 0 : Math.max(0, actionsIndex - 1));
  }

  let sum = next.reduce((a, b) => a + b, 0);
  let delta = tableWidth - sum;
  if (delta === 0) return next;

  // Prefer adjusting the last flexible column (usually a text field).
  const target = flexible[flexible.length - 1];
  next[target] = Math.max(MIN_COLUMN_WIDTH, next[target] + delta);
  sum = next.reduce((a, b) => a + b, 0);
  delta = tableWidth - sum;
  if (delta !== 0 && flexible.length > 1) {
    const other = flexible[0] === target ? flexible[1] : flexible[0];
    next[other] = Math.max(MIN_COLUMN_WIDTH, next[other] + delta);
  }
  return next;
}
