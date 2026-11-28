<!--
Sync Impact Report
- Versión: (plantilla sin llenar) → 1.0.0
- Principios definidos (nuevos):
  I. Simplicidad ante todo
  II. Español de México y pesos mexicanos
  III. Cero alcance fantasma
  IV. Verificable por una persona no técnica
  V. Datos del usuario con respeto y seguridad
- Secciones añadidas: Contexto del producto, Flujo de trabajo, Gobernanza
- Secciones eliminadas: ninguna
- Plantillas dependientes: no se modifican (leen la constitución al ejecutarse)
- TODOs pendientes: ninguno
-->

# Constitución de Mercadito Biker

## Principios Fundamentales

### I. Simplicidad ante todo

- Ante dos soluciones que cumplen lo pedido, se elige SIEMPRE la más simple.
- Esta es la versión 1: no se agregan capas, configuraciones ni abstracciones "por si acaso".
- Cualquier complejidad extra DEBE justificarse por escrito en el plan, explicando por qué la
  opción simple no basta.

**Por qué**: una v1 simple se construye, se prueba y se corrige más rápido.

### II. Español de México y pesos mexicanos

- Todo lo que ve el usuario (textos, botones, mensajes de error, correos) DEBE estar en español
  de México.
- Todos los precios DEBEN mostrarse en Pesos Mexicanos (MXN), con formato mexicano
  (por ejemplo, `$1,250.00 MXN`).
- No se ofrecen otros idiomas ni otras monedas en esta versión.

**Por qué**: el mercado es local: ciclistas y mecánicos en México.

### III. Cero alcance fantasma

- NO se implementa ninguna funcionalidad que no esté escrita en la spec.
- Si durante el trabajo surge una idea nueva, se anota como propuesta; no se construye hasta que
  se agregue a la spec.
- Revisar código o tareas incluye confirmar que todo lo construido tiene origen en la spec.

**Por qué**: evita trabajo no pedido, retrasos y funciones que nadie validó.

### IV. Verificable por una persona no técnica

- Cada criterio de éxito DEBE poder comprobarse usando la app, sin leer código ni usar
  herramientas técnicas.
- Los criterios se redactan como acciones y resultados visibles
  (por ejemplo: "publico una pieza y aparece en el listado con su precio").
- Un criterio que no se puede comprobar así se reescribe antes de construir.

**Por qué**: el dueño del producto debe poder decidir por sí mismo si algo está terminado.

### V. Datos del usuario con respeto y seguridad

- Se pide solo la información imprescindible para que la función opere; cada dato solicitado
  DEBE tener un uso explicado en la spec.
- NUNCA se escriben claves, contraseñas, tokens ni otros secretos dentro del código o del
  repositorio; se cargan desde la configuración del entorno.
- Los datos personales de un usuario no se muestran a otros usuarios salvo lo que la spec
  indique explícitamente.

**Por qué**: la confianza entre compradores y vendedores es la base del mercado.

## Contexto del producto

Mercadito Biker es una tienda web, al estilo de un marketplace comunitario, donde ciclistas y
mecánicos compran y venden piezas de bicicleta de segunda mano de forma local, con vendedores
confiables. Este contexto sirve para decidir prioridades; no autoriza funciones por sí mismo
(ver Principio III).

## Flujo de trabajo

1. Primero la spec: toda funcionalidad nace escrita en la spec, con criterios de éxito
   verificables (Principio IV).
2. Luego el plan y las tareas, que DEBEN pasar una revisión contra esta constitución.
3. Las ideas nuevas se registran como propuestas y se discuten antes de entrar a la spec.
4. Una función se considera terminada solo cuando sus criterios se comprueban usando la app.

## Gobernanza

- Esta constitución está por encima de cualquier otra práctica del proyecto. Si un plan o
  tarea la contradice, se corrige el plan o la tarea.
- Para cambiarla: se propone el cambio por escrito, se explica el motivo y se actualiza la
  versión y la fecha.
- Versionado: MAYOR al quitar o redefinir un principio; MENOR al agregar un principio o
  sección; PARCHE para aclaraciones y redacción.
- Cada plan incluye una revisión de cumplimiento con estos cinco principios.

**Version**: 1.0.0 | **Ratified**: 2026-11-25 | **Last Amended**: 2026-11-25
