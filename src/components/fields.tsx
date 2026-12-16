import { useEffect, useState } from 'react';

interface TextFieldProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  className?: string;
  ariaLabel?: string;
  type?: 'text' | 'number';
}

/** Input that keeps the schema and the undo history clean: it commits on blur or Enter. */
export function TextField({ value, onChange, placeholder, className, ariaLabel, type = 'text' }: TextFieldProps) {
  const [draft, setDraft] = useState(value);

  useEffect(() => {
    setDraft(value);
  }, [value]);

  return (
    <input
      className={`input ${className ?? ''}`}
      type={type}
      value={draft}
      placeholder={placeholder}
      aria-label={ariaLabel ?? placeholder}
      onChange={(event) => setDraft(event.target.value)}
      onBlur={() => {
        if (draft !== value) onChange(draft);
      }}
      onKeyDown={(event) => {
        if (event.key === 'Enter') event.currentTarget.blur();
        if (event.key === 'Escape') {
          setDraft(value);
          event.currentTarget.blur();
        }
      }}
    />
  );
}

interface TextAreaProps {
  value: string;
  onChange: (value: string) => void;
  onBlur?: () => void;
  placeholder?: string;
  rows?: number;
  ariaLabel?: string;
}

export function TextArea({ value, onChange, onBlur, placeholder, rows = 6, ariaLabel }: TextAreaProps) {
  return (
    <textarea
      className="input textarea"
      rows={rows}
      value={value}
      placeholder={placeholder}
      aria-label={ariaLabel ?? placeholder}
      onChange={(event) => onChange(event.target.value)}
      onBlur={onBlur}
    />
  );
}

interface SelectFieldProps {
  value: string;
  options: Array<{ value: string; label: string }>;
  onChange: (value: string) => void;
  ariaLabel?: string;
  disabled?: boolean;
}

export function SelectField({ value, options, onChange, ariaLabel, disabled }: SelectFieldProps) {
  return (
    <select
      className="select"
      value={value}
      aria-label={ariaLabel}
      disabled={disabled}
      onChange={(event) => onChange(event.target.value)}
    >
      {options.map((option) => (
        <option key={option.value} value={option.value}>
          {option.label}
        </option>
      ))}
    </select>
  );
}

interface ToggleProps {
  checked: boolean;
  label: string;
  title?: string;
  onChange: (checked: boolean) => void;
}

export function Toggle({ checked, label, title, onChange }: ToggleProps) {
  return (
    <label className={`toggle ${checked ? 'on' : ''}`} title={title ?? label}>
      <input type="checkbox" checked={checked} onChange={(event) => onChange(event.target.checked)} />
      <span>{label}</span>
    </label>
  );
}
