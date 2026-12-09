# Origen de este repositorio

Este proyecto es un fork de [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX), mantenido por
[OffensiveCollective](https://github.com/OffensiveCollective).

## De donde venimos

- Base: **ARTEX v0.3.39**, commit `74bdd6d9084a03043d9557963f573817685ccd13`.
- Licencia: **AGPL-3.0**, la misma del proyecto original. El texto completo esta en `LICENSE`.
- Autor del proyecto original: **RuoJi6**. La Arquitectura, el motor, la interfaz y la idea son suyos.
  Sin su trabajo este repositorio no existiria.

## Que aportamos nosotros

Numeracion propia desde la version **1.0.0**, que no coincide ni pretende coincidir con la del
proyecto original.

- **Tres correcciones** que el original todavia no tiene: la version de la API de Docker que
  impedia arrancar el sandbox en hosts modernos, la prioridad de la regla de enrutado del gateway
  que lo dejaba mudo en hosts con VPN por politicas, y la regla duplicada en cada reinicio.
- **Mejoras de comportamiento**: objetivos idempotentes, prueba con informe obligatorio, presupuesto
  del worker visible, reglas de calidad del prompt como codigo, informe de cierre, conversaciones
  disparadas en la tarea, recarga en caliente de opciones y fecha limite, motivo del agotamiento,
  CA del proxy en wget, id de fila del hallazgo.
- **Documentacion**: gobierno, seguridad, contribucion, plantillas de issues y PR, dependabot, CI,
  y README en espanol y portugues.

## Compromiso

Las mejoras que hacemos aqui se envian al proyecto original como propuestas, una por una, con su
prueba. Si las aceptan, bien; si no, se quedan aqui. En ningun caso este repositorio pretende
sustituir al original ni atribuirse su merito.

## Como citar

> ARTEX, fork de OffensiveCollective (v1.0.0), basado en ARTEX v0.3.39 de RuoJi6.
