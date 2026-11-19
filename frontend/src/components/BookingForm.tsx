"use client";

import { useEffect, useState, type FormEvent } from "react";
import { createBookingRequest } from "@/services/api";
import type { BookingCreated } from "@/types/api";

type Props = { accommodationId: string; accommodationName: string };

type Field =
  | "contact_name"
  | "contact_email"
  | "contact_phone"
  | "start_date"
  | "end_date"
  | "people_count"
  | "observations";

export default function BookingForm({ accommodationId, accommodationName }: Props) {
  const [submitting, setSubmitting] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [created, setCreated] = useState<BookingCreated | null>(null);
  // Hasta que React hidrata, un envío nativo del formulario haría un GET con
  // nombre y correo en la URL. El botón solo se habilita tras la hidratación.
  const [hydrated, setHydrated] = useState(false);
  useEffect(() => setHydrated(true), []);

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const fd = new FormData(e.currentTarget);
    const text = (k: Field) => String(fd.get(k) ?? "").trim();
    const optional = (k: Field) => text(k) || undefined;

    setSubmitting(true);
    setFormError(null);
    setFieldErrors({});

    // La validación definitiva la hace la API (README §2.2); aquí solo se envía.
    const result = await createBookingRequest({
      accommodation_id: accommodationId,
      contact_name: text("contact_name"),
      contact_email: text("contact_email"),
      contact_phone: optional("contact_phone"),
      start_date: text("start_date"),
      end_date: text("end_date"),
      people_count: Number(text("people_count")),
      observations: optional("observations"),
    });

    setSubmitting(false);
    if (result.ok) {
      setCreated(result.data);
      return;
    }
    setFormError(result.error.message);
    setFieldErrors(result.error.details ?? {});
  }

  if (created) {
    return (
      <section role="status" aria-live="polite" className="notice notice-success" data-testid="booking-confirmation">
        <h2>Solicitud recibida</h2>
        <p>{created.message}</p>
        <p>
          Número de referencia: <code data-testid="booking-reference">{created.id}</code>
        </p>
        <p>
          Estado: <strong data-testid="booking-status">Pendiente de revisión ({created.status})</strong>
        </p>
        <p className="muted">
          Hemos registrado tu solicitud para <strong>{accommodationName}</strong>. Esto <strong>no</strong> confirma la
          disponibilidad ni genera ningún pago: la agencia revisará tu solicitud y se pondrá en contacto contigo.
        </p>
      </section>
    );
  }

  const err = (k: Field) =>
    fieldErrors[k] ? (
      <span id={`${k}-error`} className="field-error">
        {fieldErrors[k]}
      </span>
    ) : null;
  const a11y = (k: Field) => ({
    "aria-invalid": fieldErrors[k] ? true : undefined,
    "aria-describedby": fieldErrors[k] ? `${k}-error` : undefined,
  });

  return (
    <form onSubmit={onSubmit} noValidate className="form" aria-label="Formulario de solicitud de reserva">
      {formError && (
        <div role="alert" className="notice notice-error" data-testid="form-error">
          {formError}
        </div>
      )}

      <label htmlFor="contact_name">Nombre completo *</label>
      <input id="contact_name" name="contact_name" autoComplete="name" maxLength={200} required {...a11y("contact_name")} />
      {err("contact_name")}

      <label htmlFor="contact_email">Correo electrónico *</label>
      <input id="contact_email" name="contact_email" type="email" autoComplete="email" maxLength={254} required {...a11y("contact_email")} />
      {err("contact_email")}

      <label htmlFor="contact_phone">Teléfono (opcional)</label>
      <input id="contact_phone" name="contact_phone" type="tel" autoComplete="tel" maxLength={30} {...a11y("contact_phone")} />
      {err("contact_phone")}

      <div className="row">
        <div>
          <label htmlFor="start_date">Fecha de entrada *</label>
          <input id="start_date" name="start_date" type="date" required {...a11y("start_date")} />
          {err("start_date")}
        </div>
        <div>
          <label htmlFor="end_date">Fecha de salida *</label>
          <input id="end_date" name="end_date" type="date" required {...a11y("end_date")} />
          {err("end_date")}
        </div>
      </div>

      <label htmlFor="people_count">Cantidad de personas *</label>
      <input id="people_count" name="people_count" type="number" min={1} step={1} defaultValue={1} required {...a11y("people_count")} />
      {err("people_count")}

      <label htmlFor="observations">Observaciones (opcional)</label>
      <textarea id="observations" name="observations" rows={3} maxLength={2000} {...a11y("observations")} />
      {err("observations")}

      <p className="muted">
        Enviar esta solicitud no confirma disponibilidad ni genera un pago. La agencia la revisará.
      </p>
      <button type="submit" className="button" disabled={!hydrated || submitting}>
        {submitting ? "Enviando…" : "Enviar solicitud"}
      </button>
    </form>
  );
}
