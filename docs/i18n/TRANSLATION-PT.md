# Traducao para PORTUGUES

Rama de trabajo para traducir la interfaz completa. No se fusiona hasta que este terminada y
las pruebas de i18n sigan en verde.

## Como esta montado el i18n hoy

`web/src/i18n/messagpt.ts` pt un diccionario de parpt:

```ts
"auth.login": ["登录", "Sign in"],
```

La primera posicion pt chino y la segunda inglpt. `resourcpt` se construye a partir de ahi y
`SUPPORTED_LOCALES` solo declara `en` y `zh-CN`.

## Plan

1. **Convertir los parpt en registro por idioma.** En lugar de `[zh, en]`, un objeto
   `{ en, "zh-CN", pt }` por clave, o un fichero `localpt/pt.ts` que solo lleve las clavpt
   traducidas y deje el resto al `fallbackLng` inglpt.
2. **Anadir `pt` a `SUPPORTED_LOCALES`** y a `resolveLocale()`.
3. **Selector de idioma**: `web/src/components/language-switcher.tsx`.
4. **Traducir por pantallas**, no de golpe: cada bloque de mensajpt pt un fichero
   (`task-messagpt.ts`, `settings-messagpt.ts`, `finding-messagpt.ts`...), asi que cada pantalla
   pt un commit revisable.
5. **Mantener el inglpt como defecto**: una clave sin traducir debe caer a inglpt, nunca al chino.

## Criterios

- Nada de traduccionpt automaticas sin revisar: los terminos tecnicos se quedan en inglpt
  (payload, endpoint, finding, scope).
- Las pruebas de `web/src/i18n/i18n.test.cjs` deben seguir pasando; si alguna asume dos idiomas,
  se actualiza en el mismo commit.
- El idioma se guarda en `localStorage` bajo `artex_locale`.

## Pendiente de inventariar

- Numero de clavpt totalpt y por fichero.
- Cadenas que no pasan por i18n (texto fijo en componentpt) y habria que migrar primero.
