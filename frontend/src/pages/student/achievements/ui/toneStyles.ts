import type { Tone } from "../model/achievements";

export const toneStyles: Record<Tone, { icon: string; bar: string }> = {
  brand: { icon: "bg-brand-50 text-brand-600", bar: "bg-brand-500" },
  bronze: { icon: "bg-orange-100 text-orange-700", bar: "bg-orange-500" },
  silver: { icon: "bg-slate-200 text-slate-600", bar: "bg-slate-500" },
  gold: { icon: "bg-amber-100 text-amber-600", bar: "bg-amber-500" },
  diamond: { icon: "bg-cyan-100 text-cyan-600", bar: "bg-cyan-500" },
};
