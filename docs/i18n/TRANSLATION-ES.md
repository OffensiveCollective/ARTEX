# Traduccion al ESPAÑOL

Rama de trabajo para traducir la interfaz completa. No se fusiona hasta que este terminada y
las pruebas de i18n sigan en verde.

## Como esta montado el i18n hoy

`web/src/i18n/messages.ts` es un diccionario de pares:

```ts
"auth.login": ["登录", "Sign in"],
```

La primera posicion es chino y la segunda ingles. `resources` se construye a partir de ahi y
`SUPPORTED_LOCALES` solo declara `en` y `zh-CN`.

## Plan

1. **Convertir los pares en registro por idioma.** En lugar de `[zh, en]`, un objeto
   `{ en, "zh-CN", es }` por clave, o un fichero `locales/es.ts` que solo lleve las claves
   traducidas y deje el resto al `fallbackLng` ingles.
2. **Anadir `es` a `SUPPORTED_LOCALES`** y a `resolveLocale()`.
3. **Selector de idioma**: `web/src/components/language-switcher.tsx`.
4. **Traducir por pantallas**, no de golpe: cada bloque de mensajes es un fichero
   (`task-messages.ts`, `settings-messages.ts`, `finding-messages.ts`...), asi que cada pantalla
   es un commit revisable.
5. **Mantener el ingles como defecto**: una clave sin traducir debe caer a ingles, nunca al chino.

## Criterios

- Nada de traducciones automaticas sin revisar: los terminos tecnicos se quedan en ingles
  (payload, endpoint, finding, scope).
- Las pruebas de `web/src/i18n/i18n.test.cjs` deben seguir pasando; si alguna asume dos idiomas,
  se actualiza en el mismo commit.
- El idioma se guarda en `localStorage` bajo `artex_locale`.

## Pendiente de inventariar

- Numero de claves totales y por fichero.
- Cadenas que no pasan por i18n (texto fijo en componentes) y habria que migrar primero.
