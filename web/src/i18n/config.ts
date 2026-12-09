export const DEFAULT_LOCALE = "en";
export const SUPPORTED_LOCALES = [DEFAULT_LOCALE, "zh-CN"] as const;
export type AppLocale = (typeof SUPPORTED_LOCALES)[number];
export const LOCALE_STORAGE_KEY = "artex_locale";

export function resolveLocale(value: string | null | undefined): AppLocale {
  // English is the default. Chinese is still offered, but only when asked for explicitly:
  // an unknown or missing value must never drop the user into a language they do not read.
  return /^zh(?:-|$)/i.test(value ?? "") ? "zh-CN" : DEFAULT_LOCALE;
}
