export function formatCell(value) {
  if (value == null) return "";
  if (typeof value === "boolean") return value ? "Yes" : "No";
  if (typeof value === "object") return JSON.stringify(value);
  return String(value);
}

export function fieldValue(field, record) {
  if (record && record[field.name] != null) return record[field.name];
  if (field.type === "toggle" || field.type === "checkbox") return false;
  return field.default ?? "";
}
