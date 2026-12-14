import { useEffect, useState } from "react";
import {
  Button,
  Callout,
  Checkbox,
  FormGroup,
  H1,
  H3,
  HTMLSelect,
  InputGroup,
  Intent,
  NumericInput,
  Spinner,
  Switch,
  TextArea,
} from "@blueprintjs/core";
import { DateInput } from "@blueprintjs/datetime";
import { useNavigate, useOutletContext, useParams, useSearchParams } from "react-router";
import { useAdmin } from "./admin.jsx";
import { api } from "./api.js";
import { fieldValue } from "./format.js";

export function ResourceFormRoute({ operation }) {
  const { slug, id } = useParams();
  const { base, csrf } = useAdmin();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { variant = "page", onFormSaved, onFormClose } = useOutletContext() || {};
  const search = searchParams.toString();

  function back() {
    if (onFormClose) onFormClose();
    else navigate({ pathname: `/${slug}`, search: search ? `?${search}` : "" });
  }

  return (
    <ResourceForm
      base={base}
      csrf={csrf}
      slug={slug}
      operation={operation}
      id={id}
      variant={variant}
      onClose={back}
      onSaved={() => {
        if (onFormSaved) onFormSaved();
        else back();
      }}
    />
  );
}

export function ResourceForm({
  base,
  csrf,
  slug,
  operation,
  id,
  variant = "page",
  onClose,
  onSaved,
}) {
  const [schema, setSchema] = useState(null);
  const [values, setValues] = useState({});
  const [errors, setErrors] = useState({});
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [reveal, setReveal] = useState({});
  const pane = variant === "pane";

  useEffect(() => {
    const query = new URLSearchParams({ operation });
    if (id) query.set("id", id);
    let cancel = false;
    setSchema(null);
    setMessage("");
    api(base, csrf, "GET", `/api/${slug}/schema?${query}`)
      .then((data) => {
        if (cancel) return;
        const next = {};
        for (const field of data.fields || []) {
          next[field.name] = fieldValue(field, data.record);
        }
        setValues(next);
        setSchema(data);
      })
      .catch((err) => {
        if (!cancel) setMessage(err.message || "Could not load the form.");
      });
    return () => {
      cancel = true;
    };
  }, [base, csrf, slug, operation, id]);

  async function onSubmit(event) {
    event.preventDefault();
    setBusy(true);
    setErrors({});
    setMessage("");
    try {
      if (operation === "create") await api(base, csrf, "POST", `/api/${slug}`, values);
      else await api(base, csrf, "PUT", `/api/${slug}/records/${id}`, values);
      onSaved?.();
    } catch (err) {
      setErrors(err.errors || {});
      setMessage(err.message || "Could not save.");
      setBusy(false);
    }
  }

  if (!schema && !message) return <Spinner />;

  const fallbackTitle =
    operation === "create"
      ? `Create ${schema?.label || slug}`
      : `Edit ${schema?.label || slug}${id ? ` ${id}` : ""}`;
  const Heading = pane ? H3 : H1;
  return (
    <form className={pane ? "admin-form admin-form--pane" : "admin-form"} onSubmit={onSubmit}>
      <div className="admin-form-header">
        <Heading>{schema?.heading || fallbackTitle}</Heading>
        {pane ? <Button minimal icon="cross" aria-label="Close" onClick={() => onClose?.()} /> : null}
      </div>
      {message ? <Callout intent={Intent.DANGER}>{message}</Callout> : null}
      {(schema?.fields || []).map((field) => (
        <Field
          key={field.name}
          field={field}
          value={values[field.name]}
          error={(errors[field.name] || [])[0]}
          revealed={!!reveal[field.name]}
          onReveal={() => setReveal((prev) => ({ ...prev, [field.name]: !prev[field.name] }))}
          onChange={(value) => setValues((prev) => ({ ...prev, [field.name]: value }))}
        />
      ))}
      <div className="admin-form-actions">
        <Button
          type="submit"
          intent={Intent.PRIMARY}
          text={
            operation === "create"
              ? schema?.createLabel || `Create ${schema?.modelLabel || schema?.label || "record"}`
              : "Save"
          }
          loading={busy}
        />
        <Button text="Cancel" onClick={() => onClose?.()} />
      </div>
    </form>
  );
}

function Field({ field, value, error, revealed, onReveal, onChange }) {
  const intent = error ? Intent.DANGER : Intent.NONE;
  if (field.type === "toggle") {
    return (
      <FormGroup helperText={error || field.helperText} intent={intent}>
        <Switch
          label={field.label || field.name}
          checked={value === true}
          disabled={field.disabled}
          onChange={(e) => onChange(e.target.checked)}
        />
      </FormGroup>
    );
  }
  if (field.type === "checkbox") {
    return (
      <FormGroup helperText={error || field.helperText} intent={intent}>
        <Checkbox
          label={field.label || field.name}
          checked={value === true}
          disabled={field.disabled}
          onChange={(e) => onChange(e.target.checked)}
        />
      </FormGroup>
    );
  }

  return (
    <FormGroup
      label={field.label || field.name}
      labelFor={field.name}
      helperText={error || field.helperText || field.hint}
      intent={intent}
      labelInfo={field.required ? "(required)" : undefined}
    >
      <Control
        field={field}
        value={value}
        intent={intent}
        revealed={revealed}
        onReveal={onReveal}
        onChange={onChange}
      />
    </FormGroup>
  );
}

function Control({ field, value, intent, revealed, onReveal, onChange }) {
  const common = {
    id: field.name,
    fill: true,
    disabled: field.disabled,
    readOnly: field.readOnly,
    placeholder: field.placeholder,
    intent,
  };
  if (field.type === "textarea") {
    return (
      <TextArea
        {...common}
        growVertically
        rows={field.rows || 4}
        value={value ?? ""}
        onChange={(e) => onChange(e.target.value)}
      />
    );
  }
  if (field.type === "select") {
    return (
      <HTMLSelect {...common} value={value ?? ""} onChange={(e) => onChange(e.target.value)}>
        <option value="">Select…</option>
        {Object.entries(field.options || {}).map(([key, label]) => (
          <option key={key} value={key}>
            {label}
          </option>
        ))}
      </HTMLSelect>
    );
  }
  if (field.type === "date") {
    return (
      <DateInput
        fill
        disabled={field.disabled}
        dateFnsFormat="yyyy-MM-dd"
        value={toDateInput(value)}
        onChange={(next) => onChange(next ? next.slice(0, 10) : "")}
        inputProps={{ id: field.name, intent, placeholder: field.placeholder || "YYYY-MM-DD" }}
      />
    );
  }
  if (field.inputType === "integer" || field.inputType === "numeric") {
    return (
      <NumericInput
        {...common}
        buttonPosition="none"
        allowNumericCharactersOnly
        value={value ?? ""}
        minorStepSize={field.inputType === "integer" ? null : 0.01}
        onValueChange={(_num, str) => onChange(str)}
      />
    );
  }
  const type =
    field.inputType === "password" && !revealed
      ? "password"
      : field.inputType === "email"
        ? "email"
        : field.inputType === "url"
          ? "url"
          : "text";
  return (
    <InputGroup
      {...common}
      type={type}
      value={value ?? ""}
      onValueChange={onChange}
      rightElement={
        field.revealable ? (
          <Button minimal icon={revealed ? "eye-off" : "eye"} onClick={onReveal} />
        ) : undefined
      }
    />
  );
}

function toDateInput(value) {
  if (value == null || value === "") return null;
  const text = String(value);
  if (/^\d{4}-\d{2}-\d{2}/.test(text)) return `${text.slice(0, 10)}T12:00:00.000Z`;
  const date = new Date(text);
  return Number.isNaN(date.getTime()) ? null : date.toISOString();
}
