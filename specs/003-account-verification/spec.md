# Feature Specification: Verificación de la cuenta al registrarse

**Feature Branch**: `003-account-verification`

**Created**: 2026-12-01

**Status**: Draft

**Input**: User description: "Esta nueva spec es para poder validar la creación de la cuenta del ciclista/mecánico, para los usuarios es válido tener quien avale la veracidad de tu cuenta, pero para el sistema en si, dejar que escriban el correo que les de la gana y no exista, si creo que sea una falla en el diseño de la aplicación. siendo el caso, el requerimiento en esta spec es lo siguiente: 1. el usuario debe poder verificar su contraseña, un solo campo no garantiza que el usuario pueda recordar su contraseña debidamente, implementemos un nuevo campo para verificar la contraseña al crear la cuenta, si esta no coincide, lanzar un error de que las contraseñas no coinciden. 2. verificar el correo, para la integridad de la creación de la cuenta, con esto nos vamos a cerciorar que el correo es real, y podremos enviar correos para la verificación de la cuenta. Las cuentas sin verificar por correo no pueden hacer uso completo de la aplicación, solo de ver el listado, sin filtrar nada ni poder buscar."

## Clarifications

### Session 2026-12-01

- Q: ¿Qué puede hacer un visitante sin sesión, si hoy busca y filtra y así se evitaría el límite cerrando sesión? → A: Ve el listado y el detalle de publicaciones, sin buscar ni filtrar. Lo mismo vale para la cuenta sin verificar. Se acepta adaptar las pruebas de la 001 que buscan sin sesión.
- Q: ¿Aplica también a las cuentas Tienda? → A: Sí, todo: confirmar contraseña, verificar el correo y uso limitado mientras tanto.
- Q: ¿Qué pasa con las cuentas creadas antes de este cambio? → A: Se dan por verificadas.
- Q: ¿Se puede adaptar también la función auxiliar que registra cuentas en la prueba de extremo a extremo, que llena una sola contraseña y espera el buscador al registrarse? → A: Sí, confirmado por el dueño del producto; no se quita ninguna comprobación.
- Q: ¿Cómo se evita que alguien agote la cuota de Gmail con cuentas falsas y reenvíos, y deje sin correo a quien recupera su contraseña? → A: Además del límite por cuenta, 20 reenvíos por hora y red, y un tope global de 150 correos de verificación por ventana de 24 horas (se bajó de 300 porque, con una ventana fija, pueden salir hasta dos topes en menos de 24 horas; el volumen de usuarios aún no es alto). Al alcanzar el tope, la cuenta se crea pero el correo no sale hasta que termine la ventana de 24 horas.

## Contexto

Hoy cualquier persona puede crear una cuenta con un correo inventado y usar la app de inmediato.
Los avales dan confianza **entre personas**, pero no le garantizan **al sistema** que el correo
existe ni que pertenece a quien se registra. Además, la contraseña se escribe una sola vez: quien se
equivoca al teclearla se queda fuera y, si el correo es falso, no tiene forma de recuperarla.

Esta spec **mejora** el registro de las specs `001-marketplace-ciclistas` y
`002-gmail-rate-limiting`. Los avales no cambian: la verificación del correo se suma a ellos y no
los sustituye. En particular, para publicar hacen falta las dos cosas: correo verificado y cuenta
desbloqueada. De igual forma, una tienda necesita correo verificado y la aprobación del
administrador.

### Reglas anteriores que esta spec cambia

| Regla anterior | Cambio |
|----------------|--------|
| 001, Assumptions: "El registro no requiere verificar el correo" | Deja de valer: el correo se verifica (FR-005). |
| 001 y 002, Assumptions: el único correo es el de restablecer contraseña y los demás están fuera de alcance | Se agrega un solo tipo de correo: el de verificación (FR-006). |
| 001, Historia 2, FR-023 y FR-024: cualquiera, con o sin sesión, explora, busca, filtra por zona y ve el detalle | Explorar y ver el detalle sigue abierto a todos. Buscar y filtrar requiere sesión con correo verificado (FR-012 y FR-013). |
| 001, FR-024: para un visitante, el filtro inicia vacío y le pide elegir zonas | El visitante no tiene filtro: ve las publicaciones de todas las zonas (FR-012). |
| 001, FR-044: las promociones de tienda aparecen según el texto buscado | No cambia, pero solo las ve quien puede buscar. |
| 001, Historias 1 y 10: cualquier visitante ve los perfiles públicos | Sigue igual para visitantes y cuentas verificadas; una cuenta sin verificar no los ve (FR-014). |
| 001: acciones con sesión, como editar perfil (FR-004), avalar (FR-010), publicar (FR-014), chatear (FR-030 y FR-031) y reportar (FR-048) | Además de lo que ya piden, requieren correo verificado (FR-014). |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Verificar el correo de la cuenta (Priority: P1)

Una persona crea su cuenta con su correo. Al terminar, ve una pantalla que le pide revisar su
bandeja y le indica a qué dirección se envió el correo. Recibe un correo de Mercadito Biker, abre el
enlace, pulsa "Verificar mi correo" y su cuenta queda verificada. Desde ese momento usa la app
completa, como hoy.

**Why this priority**: es el objetivo de la spec. Sin ella, la app sigue aceptando correos que no
existen y esas cuentas no podrían recuperar su contraseña.

**Independent Test**: una persona crea una cuenta con un correo real, recibe el correo, lo verifica
y ve la confirmación. Otra crea una cuenta con un correo inventado y comprueba que su cuenta sigue
sin verificar.

**Acceptance Scenarios**:

1. **Given** el formulario de registro con datos válidos, **When** la persona crea su cuenta,
   **Then** queda con la sesión iniciada, su cuenta está "sin verificar" y ve una pantalla con la
   dirección a la que se envió el correo.
2. **Given** una cuenta recién creada, **When** la persona abre su bandeja, **Then** encuentra un
   correo en español de México, con remitente "Mercadito Biker", con un enlace de verificación y la
   indicación de que vale 24 horas y de que lo ignore si no fue ella quien se registró.
3. **Given** el correo recibido, **When** la persona abre el enlace y pulsa "Verificar mi correo",
   **Then** ve la confirmación de que su correo quedó verificado y puede usar la app completa.
4. **Given** una persona que se registró en la computadora, **When** abre el enlace en su teléfono
   sin sesión iniciada y pulsa "Verificar mi correo", **Then** su cuenta queda verificada sin pedirle
   entrar, y en la computadora puede usar la app completa al recargar la página.
5. **Given** un enlace ya usado, **When** se vuelve a abrir y la cuenta ya está verificada, **Then**
   ve el aviso de que el correo ya estaba verificado.
6. **Given** un enlace vencido, sustituido por otro más nuevo o inválido, **When** se intenta usar,
   **Then** la cuenta sigue sin verificar y la persona ve un mensaje que le explica que el enlace ya
   no sirve y cómo pedir otro.

---

### User Story 2 - Uso limitado mientras no se verifica (Priority: P1)

Una persona con la cuenta sin verificar, sea Ciclista/Mecánico o Tienda, entra a la app y solo puede
ver el listado de publicaciones de su zona y las vecinas, y abrir el detalle de cada una. No puede
buscar ni cambiar filtros. Si intenta cualquier otra cosa, la app le explica que primero debe
verificar su correo. Un visitante sin sesión tampoco puede buscar ni filtrar, así que cerrar sesión
no evita el límite.

**Why this priority**: sin esta restricción, verificar sería opcional en la práctica y el correo
falso seguiría siendo útil.

**Independent Test**: con una cuenta sin verificar se recorre la app: se ven el listado y el detalle,
pero no hay buscador ni filtros, y toda otra acción muestra el aviso. Al cerrar sesión, tampoco se
puede buscar ni filtrar. Tras verificar, todo funciona.

**Acceptance Scenarios**:

1. **Given** una cuenta sin verificar de Tepic, con Xalisco como zona vecina, **When** abre la
   exploración, **Then** ve las publicaciones activas de Tepic y Xalisco, en el mismo orden de hoy, y
   puede pasar de página.
2. **Given** la misma cuenta, **When** mira la exploración, **Then** no puede usar el buscador ni el
   filtro de zonas, y ve un aviso que le pide verificar su correo.
3. **Given** la misma cuenta, **When** abre un enlace guardado o compartido que ya trae una búsqueda
   o un filtro de zonas, **Then** no obtiene los resultados de esa búsqueda ni de ese filtro y ve el
   aviso de verificación.
4. **Given** la misma cuenta, **When** abre una publicación del listado o un enlace compartido a una
   publicación, **Then** ve su detalle. **When** intenta escribir al vendedor, abrir su perfil,
   publicar, avalar, reportar, editar su propio perfil o solicitar una promoción, **Then** la acción
   no se realiza y ve el aviso de que debe verificar su correo.
5. **Given** una cuenta sin verificar que ya reunió sus avales o que el administrador desbloqueó,
   **When** intenta publicar, **Then** no puede y se le pide verificar su correo. Al verificarlo,
   publica sin más pasos.
6. **Given** una cuenta sin verificar, **When** cierra sesión y vuelve a entrar con su correo y
   contraseña, **Then** puede entrar y conserva el mismo uso limitado.
7. **Given** un visitante sin sesión, **When** abre la exploración, **Then** ve las publicaciones
   activas de todas las zonas, en el mismo orden de hoy y con paginación, sin buscador ni filtro de
   zonas, y ve una invitación a entrar o crear su cuenta para buscar.
8. **Given** un visitante sin sesión, **When** abre un enlace compartido a una publicación, **Then**
   ve su detalle. **When** abre un enlace que trae una búsqueda o un filtro de zonas, **Then** no
   obtiene esos resultados y ve la invitación a entrar o crear su cuenta.
9. **Given** una tienda sin verificar que el administrador ya aprobó, **When** intenta chatear o
   solicitar una promoción, **Then** no puede y se le pide verificar su correo. Al verificarlo, lo
   hace sin más pasos.
10. **Given** una tienda verificada que el administrador aún no aprueba, **When** usa la app,
    **Then** ve que su cuenta está "En revisión", como hoy.

---

### User Story 3 - Confirmar la contraseña al registrarse (Priority: P1)

Al crear la cuenta, de Ciclista/Mecánico o de Tienda, la persona escribe su contraseña dos veces: en
"Contraseña" y en "Confirmar contraseña". Si no son iguales, ve el error "Las contraseñas no coinciden." y la cuenta no se crea.

**Why this priority**: evita cuentas con una contraseña mal tecleada, y es un cambio pequeño e
independiente de los demás.

**Independent Test**: se intenta crear una cuenta con contraseñas distintas y se ve el error. Se
corrigen y la cuenta se crea.

**Acceptance Scenarios**:

1. **Given** el formulario de registro, **When** la persona escribe contraseñas distintas y pulsa
   "Crear cuenta", **Then** ve "Las contraseñas no coinciden." junto al campo de confirmación, la
   cuenta no se crea, no se envía ningún correo y conserva los demás datos que capturó.
2. **Given** ese error, **When** corrige las contraseñas para que sean iguales y vuelve a pulsar
   "Crear cuenta", **Then** el error desaparece y la cuenta se crea.
3. **Given** el formulario de registro, **When** deja vacía la confirmación y pulsa "Crear cuenta",
   **Then** ve el mismo error y la cuenta no se crea.
4. **Given** contraseñas iguales pero de menos de 8 caracteres, **When** pulsa "Crear cuenta",
   **Then** ve el error de longitud que ya existe hoy.

---

### User Story 4 - Reenviar el correo de verificación (Priority: P2)

Una persona a la que no le llegó el correo, lo borró o dejó vencer el enlace pide otro desde el
aviso de verificación y recibe un enlace nuevo.

**Why this priority**: sin reenvío, un correo perdido deja la cuenta limitada para siempre, pero el
recorrido principal funciona sin él.

**Independent Test**: con una cuenta sin verificar se pide el reenvío, se comprueba que el enlace
anterior ya no sirve y que el nuevo sí. Con otra se repite hasta ver el mensaje de espera.

**Acceptance Scenarios**:

1. **Given** una cuenta sin verificar, **When** pulsa "Reenviar correo", **Then** ve la confirmación
   y recibe un correo con un enlace nuevo. El enlace anterior deja de servir.
2. **Given** una cuenta que ya pidió 3 reenvíos en la última hora, **When** pide el cuarto, **Then**
   no se envía y ve un mensaje que le indica cuánto debe esperar.
3. **Given** una cuenta ya verificada, **When** navega por la app, **Then** no ve el aviso ni la
   opción de reenviar.
4. **Given** una red desde la que ya se pidieron 20 reenvíos en la última hora entre varias cuentas,
   **When** otra cuenta de esa red pide uno, **Then** no se envía y ve cuánto debe esperar.
5. **Given** que ya se envió el máximo diario de correos de verificación, **When** alguien se
   registra, **Then** su cuenta se crea sin verificar y ve la misma pantalla, aunque el correo no
   salga. **When** pide el reenvío, **Then** ve cuánto debe esperar y su enlace anterior no cambia.
   **When** alguien recupera su contraseña, **Then** su correo sí se envía.

---

### User Story 5 - Cuentas que ya existían (Priority: P2)

Las personas que ya usaban la app antes de este cambio tienen publicaciones, conversaciones, avales
y calificaciones con un correo que nunca se verificó. Esas cuentas se dan por verificadas y siguen
usando la app como siempre, sin ningún paso nuevo.

**Why this priority**: la app está publicada; nadie debe perder acceso ni quedar a media venta el día
del cambio.

**Independent Test**: con una cuenta creada antes del cambio, entrar después de publicarlo y
comprobar que busca, chatea y publica igual que antes, sin ver el aviso de verificación.

**Acceptance Scenarios**:

1. **Given** una cuenta creada antes del cambio, **When** entra después de publicarlo, **Then** no ve
   el aviso de verificación, puede hacer lo mismo que antes y conserva sus publicaciones,
   conversaciones, avales y calificaciones.
2. **Given** una tienda que estaba "En revisión" antes del cambio, **When** el administrador la
   aprueba después, **Then** queda activa como hoy, sin tener que verificar su correo.
3. **Given** una cuenta suspendida antes del cambio, **When** se publica, **Then** sigue suspendida.

---

### Edge Cases

- **Correo con error de dedo**: la persona no recibe el correo y la cuenta queda limitada. La
  pantalla posterior al registro muestra la dirección usada para que el error se note. Puede
  registrarse de nuevo con el correo correcto.
- **Alguien registra el correo de otra persona**: la cuenta queda limitada, porque no puede abrir el
  enlace. La persona dueña del correo recibe un mensaje que le dice que lo ignore. Si después quiere
  usar ese correo, restablece la contraseña (lo que cierra las demás sesiones) y verifica la cuenta.
- **Programas de correo que abren los enlaces en automático** para revisarlos: no verifican la
  cuenta, porque hace falta pulsar el botón.
- **El envío falla** (Gmail caído, credenciales rechazadas o cuota agotada): la cuenta se crea sin
  verificar, la persona ve la misma pantalla y puede pedir el reenvío. Quien opera la app encuentra
  el motivo en el registro, igual que en la spec 002 (FR-005).
- **Se alcanza el tope diario de correos de verificación**: las cuentas nuevas se crean, pero no
  pueden verificarse hasta que termine la ventana de 24 horas y pidan el reenvío. Quien opera la app
  encuentra un aviso en el registro.
- **Entorno de desarrollo sin Gmail**: el enlace de verificación queda en el registro de la app,
  igual que el de restablecimiento (002, FR-007).
- **Restablecer la contraseña sin haber verificado**: funciona como hoy, pero no verifica la cuenta.
- **Cuenta suspendida**: verificar el correo no levanta la suspensión.
- **Cuentas que nunca se verifican**: se conservan; no se borran solas.
- **Espacios y mayúsculas en la contraseña**: se comparan tal como se escriben.
- **Doble clic en "Reenviar correo"**: solo el enlace más reciente sirve.
- **Correo ya registrado**: se muestra el mismo error que hoy, esté o no verificada la cuenta.

## Requirements *(mandatory)*

### Functional Requirements

FR-022 se agregó después del análisis y se ubica con los requisitos del correo.

**Confirmación de la contraseña**

- **FR-001**: El formulario de registro DEBE pedir la contraseña dos veces, en "Contraseña" y
  "Confirmar contraseña".
- **FR-002**: Si las dos no son idénticas, o la confirmación está vacía, el sistema NO DEBE crear la
  cuenta y DEBE mostrar "Las contraseñas no coinciden." junto al campo de confirmación, conservando
  el resto de los datos capturados.
- **FR-003**: La confirmación solo se usa para comparar y NO DEBE guardarse. Las reglas actuales de
  longitud de la contraseña no cambian.

**Verificación del correo**

- **FR-004**: La confirmación de contraseña, la verificación y el uso limitado DEBEN aplicar por igual
  a las cuentas de Ciclista/Mecánico y de Tienda.
- **FR-005**: Toda cuenta nueva de esos dos tipos DEBE quedar "sin verificar" hasta que se use un
  enlace de verificación válido. En ese estado puede iniciar sesión.
- **FR-006**: Al crear la cuenta, salvo lo indicado en FR-022, el sistema DEBE enviar al correo registrado un mensaje de
  verificación en español de México, con el mismo remitente que el correo de restablecimiento. El
  mensaje indica la vigencia del enlace y que se ignore si no fue la persona quien se registró.
- **FR-007**: El enlace DEBE ser de un solo uso, vencer a las 24 horas y dejar de servir cuando se
  envía uno nuevo a la misma cuenta.
- **FR-008**: La cuenta DEBE verificarse solo cuando la persona abre el enlace y pulsa "Verificar mi
  correo". NO DEBE pedir sesión iniciada ni bastar con abrir el enlace.
- **FR-009**: Ante un enlace vencido, sustituido o inválido, el sistema DEBE explicar que ya no
  sirve y cómo pedir otro. Ante un enlace ya usado de una cuenta verificada, DEBE indicar que el
  correo ya estaba verificado.
- **FR-010**: Una cuenta sin verificar DEBE poder pedir el reenvío del correo, hasta 3 veces por
  hora; el correo enviado al registrarse no cuenta. Al pasar el límite, DEBE ver cuánto esperar, con
  el mismo mensaje de espera de la spec 002. Además, los reenvíos DEBEN limitarse a 20 por hora por
  red; un reenvío que ya frenó el límite de la cuenta no cuenta para el de la red. Los valores de
  este requisito y de FR-022 DEBEN poder ajustarse por configuración del entorno, como los demás
  límites.
- **FR-011**: Si el envío falla, el sistema DEBE conservar la cuenta, no mostrar el fallo técnico a
  la persona y registrar el motivo para quien opera la app.
- **FR-022**: El sistema DEBE enviar como máximo 150 correos de verificación, entre registros y
  reenvíos, por ventana de 24 horas. Al alcanzarlo, DEBE crear la cuenta sin enviar el correo,
  rechazar los reenvíos con el mensaje de espera sin invalidar el enlace anterior, y avisar en el
  registro. El correo de restablecimiento NO cuenta para este tope ni se detiene por él.

**Uso limitado sin correo verificado**

- **FR-012**: Una cuenta sin verificar DEBE poder ver el listado de publicaciones activas de su zona
  y las vecinas. Un visitante sin sesión DEBE poder ver el de todas las zonas. Ambos listados van en
  el orden vigente, con paginación, y permiten abrir el detalle de cada publicación.
- **FR-013**: Solo una sesión con correo verificado, o de administrador, DEBE poder buscar por texto y
  elegir zonas. El sistema DEBE impedirlo a los demás aunque usen un enlace directo; no basta con
  ocultar los controles.
- **FR-014**: Una cuenta sin verificar NO DEBE poder hacer nada más dentro de la app: ver perfiles,
  editar el suyo, publicar, chatear, avalar, calificar, reportar ni solicitar promociones. Solo
  conserva verificar su correo, pedir el reenvío, iniciar y cerrar sesión, y restablecer su
  contraseña.
- **FR-015**: Toda acción bloqueada DEBE mostrar un mensaje claro de que falta verificar el correo,
  con la opción de reenviarlo. Mientras no se verifique, el aviso DEBE verse en toda la app. Al
  visitante sin sesión que intente buscar o filtrar se le DEBE invitar a entrar o crear su cuenta.
- **FR-016**: Al verificarse, la cuenta DEBE tener el uso completo sin volver a iniciar sesión, en
  todos los dispositivos donde tenga sesión, a más tardar al recargar la página.
- **FR-017**: Las cuentas de administrador se crean al poner en marcha el sistema y NO requieren
  verificación.
- **FR-018**: Verificar el correo NO DEBE sustituir los avales ni la autorización del administrador
  para publicar (001, FR-009), ni la aprobación de las tiendas (001, FR-002).

**Continuidad**

- **FR-019**: Una cuenta verificada DEBE poder hacer exactamente lo mismo que hoy. Las pruebas de las
  specs anteriores DEBEN seguir pasando sin modificarse, con dos excepciones autorizadas por el dueño
  del producto: (a) las que buscan o filtran sin sesión pueden hacerlo con una cuenta verificada, o
  comprobar la regla nueva del visitante; (b) la función auxiliar de la prueba de extremo a extremo
  que registra cuentas puede llenar la confirmación y verificar la cuenta. No se quita ninguna otra
  comprobación.
- **FR-020**: Las cuentas creadas antes de publicar este cambio DEBEN quedar como verificadas, sin
  enviarles ningún correo. Publicar el cambio NO DEBE borrar ni alterar publicaciones,
  conversaciones, avales, calificaciones ni promociones de las cuentas existentes.
- **FR-021**: El estado de verificación NO DEBE mostrarse a nadie más que a la propia cuenta. El
  correo NO DEBE mostrarse a otros usuarios, salvo al administrador, que lo ve como hoy.

### Key Entities

- **Usuario** (existente): se agrega si su correo está verificado y desde cuándo.
- **Enlace de verificación**: pertenece a un usuario, tiene vigencia de 24 horas y se usa una sola
  vez. Solo el más reciente de cada usuario es válido.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Una persona nueva se registra, verifica su correo y hace su primera búsqueda en menos
  de 5 minutos, medido con cronómetro.
- **SC-002**: El correo de verificación llega a la bandeja en menos de 2 minutos en 10 de 10
  registros de prueba con la configuración correcta.
- **SC-003**: De 10 cuentas creadas con correos inventados, ninguna puede buscar, filtrar, chatear ni
  publicar, ni con su sesión ni cerrándola.
- **SC-004**: En 10 intentos de registro con contraseñas distintas, los 10 muestran "Las contraseñas
  no coinciden." y ninguno crea una cuenta: después se puede registrar ese mismo correo.
- **SC-005**: Una cuenta sin verificar ve el listado de su zona y sus vecinas, y un visitante el de
  todas las zonas; ambos abren el detalle. Al abrir un enlace que trae una búsqueda o un filtro, la
  cuenta ve el aviso de verificación y el visitante la invitación a entrar, no los resultados.
- **SC-006**: Al pedir 4 reenvíos seguidos llegan 3 correos y el cuarto intento muestra cuánto
  esperar. Solo el enlace del último correo funciona.
- **SC-007**: Al verificar desde el teléfono, la cuenta abierta en la computadora pasa a uso completo
  con recargar la página, sin volver a entrar.
- **SC-008**: Con una cuenta verificada, el 100% de los recorridos principales de las specs 001 y 002
  (buscar, publicar, chatear, avalar, calificar, recuperar la contraseña y administrar) se completan
  igual que antes.
- **SC-009**: El 100% de las cuentas de prueba creadas antes del cambio (al menos un ciclista, un
  mecánico y una tienda) entran después sin ver el aviso de verificación y con toda su información.
- **SC-010**: El registro de una tienda muestra la confirmación de contraseña y pide verificar el
  correo igual que el de un ciclista o mecánico.
- **SC-011**: Con el tope diario bajado a 2 en un entorno de pruebas, de 3 cuentas nuevas llegan 2
  correos, la tercera cuenta se crea y su reenvío muestra cuánto esperar. Recuperar la contraseña de
  otra cuenta sigue enviando su correo.

## Assumptions

- **Depende de la spec 002**: el correo se envía por Gmail con su configuración actual. La 002 tiene
  pendiente su validación con una cuenta real (T048) y debe cerrarse antes de publicar esta, porque
  el uso completo de una cuenta nueva depende de que el correo llegue. El dueño del producto hará esa
  prueba con su propia cuenta de Gmail, junto con una prueba de regresión.
- El listado de una cuenta sin verificar muestra su zona y las vecinas, que es el filtro inicial de
  hoy, sin poder cambiarlo. El visitante no tiene zona, por eso ve todas.
- Los perfiles públicos siguen abiertos a los visitantes sin sesión, como en la 001 (FR-006 y
  FR-007): lo que esta spec le quita al visitante es solo buscar y filtrar.
- Las cuentas anteriores con un correo inventado lo conservan; solo se garantiza el correo de las
  cuentas nuevas.
- Confirmar la contraseña aplica solo al crear la cuenta, como se pidió. Restablecer la contraseña
  se queda como está.
- 24 horas de vigencia, 3 reenvíos por hora y cuenta, 20 por hora y red, y 150 correos al día son
  valores iniciales. Los reenvíos se cuentan aparte de los restablecimientos.
- El tope de 150 supone una cuota de unos 500 correos diarios, la habitual de una cuenta personal de
  Gmail. Como la ventana es fija, en 24 horas cualesquiera pueden salir como mucho 300 de
  verificación (150 al final de una ventana y 150 al inicio de la siguiente), y quedan unos 200 para
  restablecer contraseñas. El dueño del producto confirma la cuota de su
  cuenta antes de publicar. A cambio, quien agote el tope puede impedir que las cuentas nuevas se
  verifiquen hasta que termine la ventana.
- Los límites necesitan el contador compartido de la spec 002: si no está disponible, dejan pasar,
  como los demás.
- Verificar demuestra que la persona tiene acceso al correo, no quién es. La confianza entre
  personas sigue en los avales y las calificaciones.
- Otras personas pueden seguir avalando a una cuenta sin verificar. El aval cuenta, pero no permite
  publicar hasta que verifique.
- **Fuera de alcance**: cambiar el correo de una cuenta, verificar el teléfono, entrar con cuentas
  de otros servicios, borrar automáticamente cuentas sin verificar, que el administrador vea o
  verifique manualmente el correo de una cuenta, mostrar una insignia de "correo verificado", un
  botón para mostrar la contraseña y cualquier otro correo nuevo.
