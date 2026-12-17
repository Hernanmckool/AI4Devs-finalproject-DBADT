"use client";

import { useFormStatus } from "react-dom";
import buttons from "@/components/ui/Button.module.css";

type Props = { children: React.ReactNode; pendingText: string; variant: "primary" | "secondary"; label?: string };

// Evita el doble envío mientras la Server Action está en curso.
export default function SubmitButton({ children, pendingText, variant, label }: Props) {
  const { pending } = useFormStatus();
  return (
    <button type="submit" className={`${buttons.button} ${buttons[variant]}`} disabled={pending} aria-label={label}>
      {pending ? pendingText : children}
    </button>
  );
}
