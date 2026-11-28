# Feature Specification: Envío de correo con Gmail y límite de peticiones

**Feature Branch**: `002-gmail-rate-limiting`

**Created**: 2026-11-27

**Status**: Draft

**Input**: User description: "Mejorar el funcionamiento de Mercadito Biker (aplicación ya implementada en la spec 001), sin romper la funcionalidad anterior, con los siguientes cambios: Primero, cambiar la forma de envío de correo, de tener que configurar el smtp, puerto, user y password, se implementará el App Password de GMail, para usar gmail como plataforma de envio. Segundo, implementar un rate limiting en el api, debido a que en un futuro, tendremos un cliente móvil y tendremos que cuidar las peticiones."

## Contexto

Esta spec **mejora** la app ya construida en la spec `001-marketplace-ciclistas`. No agrega
funciones nuevas para compradores ni vendedores. Todo lo que hoy funciona (registro, búsqueda,
publicaciones, chat, avales, calificaciones, tiendas, promociones y administración) DEBE seguir
funcionando igual. Las únicas diferencias que verá un usuario son los nuevos límites de peticiones
y dos ajustes a los que ya existían: el inicio de sesión se cuenta por red y correo (FR-010) y la
recuperación por correo se cuenta por hora (FR-011).

Hoy la app envía un solo tipo de correo, el de **restablecer la contraseña**. Para enviarlo, quien
opera la app tiene que conseguir y configurar un servidor de correo genérico (servidor, puerto,
usuario y contraseña). Además, el único freno a peticiones excesivas que existe hoy es el límite de
intentos de inicio de sesión.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Recuperar la contraseña con correo enviado desde Gmail (Priority: P1)

Quien opera la app la configura para enviar correo desde una cuenta de Gmail del proyecto. Solo
necesita dos datos: la dirección de esa cuenta de Gmail y una "contraseña de aplicación" que Gmail
genera para ella. Ya no necesita conocer ni configurar servidor, puerto ni usuario por separado. Un
usuario que olvidó su contraseña la solicita restablecer y recibe el correo en su bandeja. El
remitente es "Mercadito Biker" con la dirección de la cuenta de Gmail del proyecto.

**Why this priority**: recuperar la contraseña es la única vía para que un usuario vuelva a entrar
si la olvida. Si el correo no llega, ese usuario pierde su cuenta, su reputación y sus
publicaciones. Simplificar la configuración reduce el riesgo de que el correo deje de enviarse por
un dato mal puesto.

**Independent Test**: en un entorno configurado solo con la dirección de Gmail y su contraseña de
aplicación, una persona solicita restablecer su contraseña, recibe el correo, sigue el enlace,
define una nueva contraseña y entra con ella.

**Acceptance Scenarios**:

1. **Given** la app configurada con una cuenta de Gmail y su contraseña de aplicación válidas,
   **When** un usuario registrado solicita restablecer su contraseña con su correo, **Then** recibe
   en su bandeja un correo en español de México, con remitente "Mercadito Biker", que contiene el
   enlace de un solo uso y vigencia limitada descrito en la spec 001.
2. **Given** el correo recibido, **When** el usuario abre el enlace y define una nueva contraseña,
   **Then** puede entrar con la nueva contraseña y ya no con la anterior (comportamiento de la
   spec 001 sin cambios).
3. **Given** la app configurada con una contraseña de aplicación incorrecta o revocada, **When** un
   usuario solicita restablecer su contraseña, **Then** el usuario ve el mismo mensaje de
   confirmación de siempre (sin revelar el fallo ni si el correo existe), y quien opera la app
   encuentra en el registro de la app un aviso claro de que el envío por Gmail falló y por qué
   (por ejemplo, credenciales rechazadas).
4. **Given** la app en producción a la que le falta la dirección de Gmail o la contraseña de
   aplicación, **When** se intenta arrancar, **Then** no arranca y muestra un mensaje en español
   que dice exactamente qué dato falta.
5. **Given** la app en desarrollo sin cuenta de Gmail configurada, **When** alguien solicita
   restablecer su contraseña, **Then** el correo no se envía. En su lugar, el asunto y el enlace
   de restablecimiento quedan en el registro de la app para poder probar el flujo. (Hoy solo se
   registra el asunto.)

---

### User Story 2 - Proteger los puntos sensibles contra abuso (Priority: P2)

Las acciones que alguien malintencionado podría repetir de forma automática para adivinar
contraseñas, crear cuentas falsas en masa o saturar de correos a una persona quedan limitadas a
pocos intentos en un periodo. Al pasar el límite, la persona ve un mensaje claro en español que le
pide esperar y le indica cuánto tiempo. Después de ese tiempo puede volver a intentarlo.

**Why this priority**: protege la confianza entre compradores y vendedores (Principio V) y evita
que la cuenta de Gmail del proyecto sea bloqueada por enviar demasiados correos. El límite de
inicio de sesión ya existe; esta historia lo ajusta para no bloquear a quienes comparten red y lo
extiende a las demás acciones sensibles.

**Independent Test**: desde un mismo dispositivo, intentar entrar con una contraseña incorrecta
hasta ver el mensaje de espera; con otro correo, desde el mismo dispositivo, se puede seguir
intentando. Solicitar restablecer la contraseña de un mismo correo 6 veces: llegan como máximo 3
correos. Pasado el tiempo indicado, todo vuelve a funcionar.

**Acceptance Scenarios**:

1. **Given** un visitante, **When** intenta iniciar sesión con un mismo correo más de 10 veces en
   15 minutos desde el mismo dispositivo o red, **Then** ve el mensaje "Demasiados intentos. Espera
   unos minutos e inténtalo de nuevo." con el tiempo de espera. Otra persona en la misma red que
   entra con su propio correo no se ve afectada.
2. **Given** un visitante, **When** solicita restablecer la contraseña más de 20 veces en una hora
   desde el mismo dispositivo o red, **Then** las solicitudes de más son rechazadas con el mensaje
   de espera y no se envía ningún correo adicional.
3. **Given** un correo registrado, **When** se solicita restablecer su contraseña más de 3 veces
   en una hora (desde cualquier dispositivo), **Then** las solicitudes de más no envían correo y el
   visitante ve el mismo mensaje de confirmación de siempre, para no revelar si el correo existe.
4. **Given** un visitante, **When** intenta crear más de 20 cuentas en una hora desde el mismo
   dispositivo o red, **Then** los intentos de más son rechazados con el mensaje de espera.
5. **Given** un visitante que alcanzó un límite, **When** pasa el tiempo indicado en el mensaje,
   **Then** puede volver a realizar la acción normalmente.

---

### User Story 3 - Límite general de uso de la app, listo para un cliente móvil (Priority: P3)

Cada persona (identificada por su cuenta si inició sesión, o por su dispositivo o red si no) tiene
un número máximo de peticiones a la app por minuto. Ese máximo es lo bastante alto para que el uso
normal nunca lo alcance. Así se evita que un programa automático, un error en un cliente futuro
(por ejemplo, una app móvil que repita peticiones sin parar) o un abuso deliberado degraden la
experiencia de los demás. Cuando alguien alcanza el límite, la respuesta indica de forma uniforme
y en español que debe esperar y por cuánto tiempo. Así, cualquier cliente (la web actual o una app
móvil futura) puede mostrarlo y reintentar en el momento adecuado.

**Why this priority**: prepara la app para el cliente móvil anunciado, pero hoy solo existe la web
y su uso normal no genera peticiones excesivas. Las historias 1 y 2 tienen impacto inmediato.

**Independent Test**: en un entorno de pruebas donde el operador baja temporalmente el límite
general (por ejemplo, a 20 peticiones por minuto), una persona navega rápido entre páginas y
búsquedas hasta ver el mensaje de espera. Pasado el minuto, sigue navegando con normalidad. Con
el límite normal, una sesión de uso intenso a mano no muestra el mensaje.

**Acceptance Scenarios**:

1. **Given** un usuario con sesión iniciada que usa la app a mano (busca, abre publicaciones,
   chatea, publica), **When** la usa durante 30 minutos seguidos, **Then** nunca ve el mensaje de
   espera.
2. **Given** un usuario con sesión iniciada, **When** supera el límite general de peticiones por
   minuto, **Then** las peticiones de más son rechazadas con el mensaje "Estás haciendo demasiadas
   acciones muy rápido. Espera un momento e inténtalo de nuevo." y la indicación de cuántos
   segundos esperar. La web muestra ese mensaje en lugar de romperse o quedarse en blanco.
3. **Given** un usuario que alcanzó el límite general, **When** otro usuario distinto usa la app
   al mismo tiempo, **Then** el segundo usuario no se ve afectado.
4. **Given** un mismo usuario con sesión abierta en dos dispositivos, **When** usa ambos, **Then**
   el límite se cuenta por cuenta (la suma de ambos), no por dispositivo.
5. **Given** cualquier respuesta normal de la app, **When** un cliente la recibe, **Then** puede
   saber cuántas peticiones le quedan en el periodo actual, para que un cliente futuro pueda
   moderarse antes de llegar al límite.

---

### Edge Cases

- **Gmail rechaza el envío por límite diario de la cuenta**: se trata igual que un fallo de envío.
  El usuario ve el mensaje de confirmación de siempre y el operador ve en el registro que Gmail
  rechazó el envío por cuota.
- **Gmail no responde (caída o red lenta)**: la solicitud del usuario no se queda colgada más de
  unos segundos. El fallo se registra y el usuario ve el mensaje de confirmación de siempre.
- **La cuenta de Gmail no tiene activada la verificación en dos pasos**: Gmail no permite crear
  contraseñas de aplicación sin ella. Las instrucciones para el operador lo explican como requisito
  previo.
- **Varias personas comparten la misma red** (un taller, una escuela o, sobre todo, la red de un
  operador móvil, que en México comparte una misma dirección pública entre muchos clientes): el
  inicio de sesión se cuenta por red **y** correo, así que cada persona tiene su propio límite. Los
  límites por red de registro (20 por hora), de recuperación (20 por hora) y de visitantes sin
  sesión (300 por minuto) dejan margen para un grupo grande. Al iniciar sesión, cada persona pasa a
  contarse por su cuenta.
- **La app está detrás de un intermediario de red** (el proxy del despliegue actual): los límites
  por dispositivo o red identifican al visitante real, no al intermediario. De lo contrario, todos
  los visitantes compartirían un solo límite.
- **El chat en tiempo real**: abrir la conexión del chat cuenta como una petición. Los mensajes
  enviados cuentan dentro del límite general, sin un límite aparte.
- **Imágenes y archivos de la página web** (fotos de publicaciones, estilos, la propia página): no
  cuentan para el límite, solo las peticiones de datos y acciones de la app.
- **Se reinicia la app**: los contadores pueden empezar de cero. Es aceptable que un abusador gane
  unos intentos tras un reinicio.
- **Administradores**: se les aplica el mismo límite general que a cualquier usuario con sesión.
  El uso normal del panel no lo alcanza.

## Requirements *(mandatory)*

### Functional Requirements

FR-022 se agregó después del análisis y se ubica con los requisitos de correo.

**Correo con Gmail**

- **FR-001**: El sistema DEBE enviar sus correos a través de una cuenta de Gmail configurada con
  solo dos datos: la dirección de la cuenta y su contraseña de aplicación.
- **FR-002**: El sistema DEJA de requerir la configuración de servidor, puerto y usuario de correo
  por separado. Esos datos se fijan para Gmail y el operador no los configura.
- **FR-003**: El remitente visible de los correos DEBE ser "Mercadito Biker" con la dirección de
  la cuenta de Gmail configurada. El nombre visible puede cambiarse por configuración, con
  "Mercadito Biker" como valor por defecto.
- **FR-004**: El contenido, el idioma (español de México), el enlace de un solo uso y la vigencia
  del correo de restablecimiento de contraseña DEBEN ser los mismos de la spec 001 (FR-005).
- **FR-005**: Si el envío falla por cualquier motivo (credenciales rechazadas, cuota, red), el
  usuario DEBE ver el mismo mensaje de confirmación que ve cuando el envío funciona, y el sistema
  DEBE registrar un aviso para el operador con el motivo del fallo. El aviso NUNCA DEBE incluir la
  contraseña de aplicación.
- **FR-006**: En producción, el sistema NO DEBE arrancar si falta la dirección de Gmail o la
  contraseña de aplicación. En cualquier entorno, NO DEBE arrancar si solo está uno de los dos
  datos. En ambos casos DEBE indicar en español qué dato falta.
- **FR-007**: Sin cuenta de Gmail configurada, el sistema no envía el correo. Con
  `APP_ENV=development` DEBE dejar en el registro el asunto y el cuerpo, para poder probar el
  flujo. En cualquier otro entorno que no sea producción, DEBE registrar solo el asunto, nunca el
  enlace.
- **FR-008**: La dirección de Gmail y la contraseña de aplicación DEBEN cargarse desde la
  configuración del entorno, nunca desde el código ni el repositorio (Principio V).
- **FR-009**: La plantilla de configuración y las instrucciones de despliegue DEBEN explicar en
  español, paso a paso, cómo activar la verificación en dos pasos en la cuenta de Gmail, cómo
  generar la contraseña de aplicación y dónde colocarla.
- **FR-022**: Al arrancar, el sistema DEBE indicar en su registro si el correo se envía por Gmail
  o solo se registra, y DEBE avisar, sin detenerse, cuando: (a) existan variables de la
  configuración de correo anterior, que ya no se usan; (b) la contraseña de aplicación no tenga
  los 16 caracteres que entrega Gmail. Mientras la app funciona, DEBE avisar como máximo una vez
  por minuto si los límites de peticiones quedan desactivados porque el almacén de contadores no
  está disponible.

**Límite de peticiones**

- **FR-010**: El sistema DEBE limitar el inicio de sesión a 10 intentos cada 15 minutos por cada
  combinación de dispositivo o red y correo. Cambia respecto a la spec 001, que contaba solo por
  red, para no bloquear a quienes comparten la dirección de un operador móvil.
- **FR-011**: El sistema DEBE limitar las solicitudes de restablecimiento de contraseña a 20 por
  hora por dispositivo o red, y a 3 solicitudes por hora por cada dirección de correo
  destinataria.
- **FR-012**: El sistema DEBE limitar la creación de cuentas (Ciclista/Mecánico y Tienda) a 20 por
  hora por dispositivo o red.
- **FR-013**: El sistema DEBE aplicar un límite general a todas las peticiones de datos y acciones
  de la app, incluidas las rechazadas y las dirigidas a rutas que no existen: 120 peticiones por
  minuto por cuenta para usuarios con sesión y 300 peticiones por minuto por dispositivo o red para
  visitantes sin sesión (más alto porque una red puede agrupar a muchas personas).
- **FR-014**: Los valores de todos los límites DEBEN poder ajustarse por configuración del entorno
  sin cambiar el código. Si no se configuran, se usan los valores de esta spec.
- **FR-015**: Al rechazar una petición por límite, el sistema DEBE responder de forma uniforme
  para cualquier cliente: un mensaje en español de México que pide esperar y la cantidad de
  segundos que faltan para poder reintentar.
- **FR-016**: En cada respuesta normal, el sistema DEBE informar al cliente cuántas peticiones le
  quedan del límite general en el periodo actual y cuándo se reinicia el periodo.
- **FR-017**: La web actual DEBE mostrar el mensaje de espera de forma visible cuando reciba un
  rechazo por límite, sin perder lo que el usuario estaba escribiendo (por ejemplo, un mensaje de
  chat o el formulario de publicación).
- **FR-018**: Los límites por dispositivo o red DEBEN identificar al visitante real aunque la app
  esté detrás del intermediario de red del despliegue.
- **FR-019**: Las imágenes, los archivos de la página web y la comprobación de salud del servicio
  NO DEBEN contar para los límites.
- **FR-020**: El rechazo por el límite de restablecimiento por dirección de correo NO DEBE revelar
  si esa dirección pertenece a una cuenta registrada (FR-011, escenario 3 de la Historia 2).

**No regresión**

- **FR-021**: Toda la funcionalidad de la spec 001 DEBE seguir funcionando igual con los límites
  por defecto, salvo los cambios de límites explícitos en FR-010 y FR-011. Las pruebas existentes
  de la spec 001 DEBEN seguir pasando sin modificarlas.

### Key Entities

- **Configuración de correo**: dirección de la cuenta de Gmail del proyecto, su contraseña de
  aplicación (secreta) y el nombre visible del remitente. Sustituye a la configuración genérica
  anterior (servidor, puerto, usuario, contraseña, remitente).
- **Contador de límite**: número de peticiones hechas por un sujeto (cuenta, dispositivo o red,
  dirección de correo, o la combinación de red y correo para el inicio de sesión) para un tipo de acción (general, inicio de sesión, restablecimiento,
  registro) dentro de un periodo. Es temporal: se descarta al terminar el periodo y no guarda el
  contenido de las peticiones.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Siguiendo solo la guía de despliegue, quien opera la app deja funcionando el correo
  con 2 datos (dirección de Gmail y contraseña de aplicación) en menos de 10 minutos. Lo comprueba
  al pedir "¿Olvidaste tu contraseña?" y recibir el correo en su bandeja.
- **SC-002**: Una persona que solicita restablecer su contraseña recibe el correo en su bandeja en
  menos de 2 minutos, en el 100% de las pruebas con la configuración correcta.
- **SC-003**: Al solicitar restablecer la contraseña de un mismo correo 6 veces seguidas, llegan
  como máximo 3 correos, y la persona ve en todas el mensaje de confirmación de siempre. Al
  intentar entrar 11 veces seguidas con un mismo correo y una contraseña incorrecta, el intento 11
  muestra el mensaje de espera, mientras otra persona puede entrar con su propio correo desde la
  misma red.
- **SC-004**: Una persona que usa la app a mano durante 30 minutos seguidos (buscar, abrir
  publicaciones, chatear, publicar) no ve ni una vez el mensaje de espera.
- **SC-005**: Con el límite general bajado a 20 peticiones por minuto en un entorno de pruebas,
  navegar rápido muestra el mensaje de espera con los segundos por esperar. Pasado ese tiempo, la
  navegación continúa sin recargar ni volver a iniciar sesión.
- **SC-006**: Mientras un usuario está limitado, otro usuario en otro dispositivo usa la app sin
  ver el mensaje de espera.
- **SC-007**: El 100% de los recorridos principales de la spec 001 (registro, recuperar
  contraseña, buscar, publicar, chatear, avalar, calificar, administrar) se completan igual que
  antes de este cambio.
- **SC-008**: Con la contraseña de aplicación incorrecta, quien solicita restablecer ve el mismo
  mensaje de confirmación de siempre, el resto de la app sigue funcionando y el correo no llega.
  Al poner la contraseña correcta y reiniciar, la siguiente solicitud sí llega.

## Assumptions

- **Se reemplaza, no se suma**: la configuración genérica de correo (servidor, puerto, usuario,
  contraseña) se sustituye por la de Gmail, siguiendo el Principio I (simplicidad). Si en el
  futuro se quisiera otro proveedor, se especificaría aparte.
- La cuenta de Gmail del proyecto es propiedad de quien opera la app y tiene la verificación en
  dos pasos activada, requisito de Gmail para crear contraseñas de aplicación.
- El volumen de correos (solo restablecimientos de contraseña) está muy por debajo de la cuota
  diaria de envío de una cuenta de Gmail.
- Los valores por defecto de los límites (FR-010 a FR-013) tienen en cuenta que los operadores
  móviles en México comparten una misma dirección pública entre muchos clientes, y se ajustarán
  con el uso real. Las cuentas falsas creadas en masa tienen poco valor, porque no pueden publicar
  sin avales (spec 001). El cliente móvil futuro usará la misma app y
  compartirá los mismos límites por cuenta.
- La app se ejecuta en una sola instancia, como en el despliegue actual. No se requiere coordinar
  contadores entre varias instancias.
- **Fuera de alcance**: el cliente móvil en sí, un panel de administración para ver o cambiar los
  límites, listas de excepción para usuarios o redes específicas, bloqueo permanente de abusadores,
  límites distintos por tipo de usuario, nuevos tipos de correo y cualquier otro proveedor de
  correo distinto de Gmail.
