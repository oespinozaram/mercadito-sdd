# Feature Specification: Mercadito Biker — Marketplace local de confianza para ciclistas

**Feature Branch**: `001-marketplace-ciclistas`

**Created**: 2026-11-26

**Status**: Draft

**Input**: User description: "Especificación: Mercadito Biker" — documento del dueño del producto con objetivo de negocio, usuarios (ciclista, mecánico, tienda), historias HU1–HU10, requisitos RF1–RF17, reglas de negocio y fuera de alcance (notificaciones por email y cliente móvil).

## Clarifications

### Session 2026-11-26

- Q: ¿Sobre qué se vota la confianza? → A: Se avala **a la persona** ("yo lo conozco"); con suficientes avales el usuario se desbloquea para publicar.
- Q: ¿Cuántos avales y quién avala? → A: 3 por defecto, configurable por el administrador; solo avalan usuarios ya desbloqueados; un aval se puede retirar.
- Q: ¿Cómo se registra una transacción para calificarla? → A: El vendedor marca "Vendida" y elige al comprador entre quienes le escribieron por chat; ambos se califican (1–5 estrellas y comentario opcional).
- Q: ¿Se pueden reportar publicaciones o usuarios? → A: Sí, con un botón "Reportar" que llega al panel del administrador.
- Q: ¿Cómo funciona la cercanía? → A: El administrador da de alta zonas y define zonas vecinas; el filtro inicia con "mi zona + vecinas" y el usuario puede ajustarlo; orden: promocionadas primero, luego de la más reciente a la más antigua.
- Q: ¿Qué significa limitar la creación de cuentas por zona? → A: Solo puede registrarse quien elija una zona dada de alta por el administrador.
- Q: ¿Cómo se cobran las promociones? → A: Pago fuera de la app; el usuario solicita y el administrador activa al confirmar el pago. Sin pasarela de pagos en v1.
- Q: ¿Cuándo se muestra la promoción de una tienda? → A: Cuando la búsqueda contiene alguna palabra clave capturada por la tienda (sin distinguir mayúsculas ni acentos) y la tienda está en una zona filtrada; se muestra en un espacio aparte de los resultados.
- Q: ¿Qué pasa con una publicación "Apartada"? → A: Se oculta de la búsqueda hasta que se reactive.
- Q: ¿Quién ve el historial de chat de una publicación cerrada? → A: Solo el comprador y el vendedor de esa conversación, y el administrador.
- Q: ¿Ciclista y mecánico son cuentas distintas? → A: Mismo tipo de cuenta y permisos; solo cambia una etiqueta visible en el perfil.
- Q: ¿Las cuentas de tienda requieren aprobación? → A: Sí, el administrador aprueba la cuenta antes de activarla; las tiendas también reciben calificaciones como compradoras.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Registro y perfil de ciclista/mecánico en su zona (Priority: P1)

Un ciclista o mecánico de Tepic entra a Mercadito Biker, se registra gratis eligiendo su zona de una lista, indica si es "Ciclista" o "Mecánico", y completa su perfil con nombre, foto y teléfono de contacto. Si olvida su contraseña, la recupera desde su correo. Su perfil público muestra nombre, foto, etiqueta, zona y reputación, pero nunca su teléfono ni su correo.

**Why this priority**: Sin cuentas no hay compradores ni vendedores; además, la zona del usuario es la base de todo el modelo de confianza local.

**Independent Test**: Con al menos una zona dada de alta, una persona crea su cuenta, edita su perfil, cierra sesión, recupera su contraseña por correo y vuelve a entrar; otra persona abre su perfil público y no ve teléfono ni correo.

**Acceptance Scenarios**:

1. **Given** el administrador dio de alta la zona "Tepic", **When** una persona se registra con nombre, correo, contraseña, zona "Tepic" y etiqueta "Ciclista", **Then** su cuenta queda creada y puede entrar a la app.
2. **Given** el municipio de una persona no existe en la lista de zonas, **When** intenta registrarse, **Then** no puede completar el registro y ve un mensaje que le explica que su zona aún no está disponible.
3. **Given** un usuario con sesión iniciada, **When** cambia su foto, nombre, teléfono o zona (de entre las disponibles), **Then** los cambios se guardan y se reflejan en su perfil.
4. **Given** un usuario que olvidó su contraseña, **When** la solicita restablecer con su correo, **Then** recibe un correo con un enlace de un solo uso y con vigencia limitada que le permite definir una nueva contraseña.
5. **Given** un visitante cualquiera, **When** abre el perfil público de un ciclista, **Then** ve nombre, foto, etiqueta, zona, reputación y publicaciones cerradas, pero no ve su teléfono ni su correo.

---

### User Story 2 - Explorar y buscar publicaciones por zona (Priority: P1)

Un comprador (con o sin sesión) busca "cadena" o simplemente explora. El filtro de zonas arranca con su zona y las vecinas (por ejemplo Tepic y Xalisco) y puede ajustarlo antes de buscar. Ve resultados con foto, nombre, precio en MXN, zona y fecha; primero las publicaciones promocionadas vigentes que coinciden con su búsqueda y luego las demás de la más reciente a la más antigua.

**Why this priority**: Concentrar todas las ofertas locales en un solo lugar y poder encontrarlas sin preguntar en los grupos de WhatsApp es la propuesta de valor central.

**Independent Test**: Con publicaciones activas cargadas en varias zonas, un visitante sin sesión busca un término, ajusta zonas y comprueba que solo aparecen publicaciones activas de las zonas elegidas, en el orden indicado.

**Acceptance Scenarios**:

1. **Given** un visitante sin sesión, **When** abre la exploración, **Then** puede elegir zonas en el filtro y ver publicaciones activas sin registrarse.
2. **Given** un usuario de Tepic con Xalisco como zona vecina, **When** abre la búsqueda, **Then** el filtro de zonas aparece con Tepic y Xalisco marcadas y puede marcar o desmarcar zonas antes de buscar.
3. **Given** publicaciones activas en Tepic, Xalisco y otra zona no seleccionada, **When** busca "llanta" con Tepic y Xalisco seleccionadas, **Then** solo aparecen publicaciones que coinciden con "llanta" de Tepic y Xalisco, cada una con su zona visible.
4. **Given** una publicación promocionada vigente que coincide con la búsqueda, **When** se muestran los resultados, **Then** aparece antes que las no promocionadas, marcada como "Promocionado", y el resto se ordena de la más reciente a la más antigua.
5. **Given** alguien promociona "llantas", **When** un usuario busca "manubrio", **Then** la publicación de llantas no aparece ni como sugerencia.
6. **Given** una búsqueda sin coincidencias, **When** se muestran los resultados, **Then** ve un mensaje de "sin resultados" y no se le ofrecen productos que no buscó.
7. **Given** publicaciones apartadas, vendidas o cerradas, **When** se busca o explora, **Then** no aparecen en los resultados.
8. **Given** un visitante sin sesión viendo una publicación, **When** intenta escribir al vendedor, **Then** se le pide iniciar sesión o registrarse.

---

### User Story 3 - Publicar una pieza a la venta gratis (Priority: P1)

Un ciclista o mecánico desbloqueado publica gratis una pieza o bicicleta con nombre, descripción, categoría, estado (nuevo/usado), precio de referencia en MXN y de 1 a 10 fotos. La publicación aparece en las búsquedas de su zona. Puede editarla mientras esté activa y eliminarla si nadie le ha escrito.

**Why this priority**: Sin oferta no hay marketplace; junto con las historias 1 y 2 forma el producto mínimo.

**Independent Test**: Un usuario desbloqueado (por el administrador o por avales) crea una publicación, la encuentra en la búsqueda de su zona, la edita y, sin chats, la elimina.

**Acceptance Scenarios**:

1. **Given** un usuario desbloqueado, **When** publica una pieza con todos los datos obligatorios y al menos una foto, **Then** la publicación queda "Activa" y aparece en las búsquedas de su zona con su precio en formato `$1,250.00 MXN`.
2. **Given** un usuario **no** desbloqueado, **When** intenta publicar, **Then** no puede hacerlo y ve cuántos avales tiene, cuántos le faltan y que el administrador también puede autorizarlo.
3. **Given** una publicación activa, **When** el vendedor cambia precio, descripción o fotos, **Then** los cambios se ven de inmediato en el detalle.
4. **Given** una publicación sin conversaciones, **When** el vendedor la elimina, **Then** desaparece por completo.
5. **Given** una publicación con al menos una conversación, **When** el vendedor intenta eliminarla, **Then** el sistema no la elimina y le ofrece cerrarla (queda en su historial).
6. **Given** un usuario tienda, **When** intenta crear una publicación de venta, **Then** el sistema no se lo permite.

---

### User Story 4 - Chat en tiempo real entre comprador y vendedor (Priority: P2)

Un comprador con sesión (ciclista, mecánico o tienda) abre una publicación activa y pulsa "Iniciar chat". Negocian precio y lugar de entrega en tiempo real. Cada uno ve en la app un indicador de mensajes sin leer. Solo ellos dos y el administrador pueden ver esa conversación; otros compradores de la misma publicación tienen su propia conversación privada con el vendedor. Todo el historial se conserva.

**Why this priority**: Es donde se concreta la venta; depende de que existan publicaciones (P1).

**Independent Test**: Con dos cuentas compradoras y una vendedora, cada comprador chatea con el vendedor; se comprueba que los mensajes llegan sin recargar, que aparece el contador de no leídos y que ningún comprador ve la conversación del otro.

**Acceptance Scenarios**:

1. **Given** un comprador con sesión en una publicación activa ajena, **When** pulsa "Iniciar chat" y envía un mensaje, **Then** el vendedor lo recibe en su pantalla sin recargar la página.
2. **Given** un usuario con mensajes nuevos, **When** está en cualquier pantalla de la app, **Then** ve un indicador con el número de conversaciones con mensajes sin leer; al abrir la conversación, el indicador se actualiza.
3. **Given** dos compradores que escribieron al mismo vendedor sobre la misma publicación, **When** cada uno abre su chat, **Then** solo ve su propia conversación.
4. **Given** el vendedor de una publicación, **When** la abre, **Then** no tiene opción de iniciar chat consigo mismo y ve la lista de conversaciones con sus compradores.
5. **Given** un usuario tienda con sesión, **When** abre una publicación activa, **Then** puede iniciar chat y negociar igual que un ciclista o mecánico.
6. **Given** una publicación cerrada o vendida, **When** uno de los participantes abre su conversación, **Then** ve el historial completo en modo lectura y no puede enviar mensajes nuevos.

---

### User Story 5 - Apartar, reactivar, vender y cerrar una publicación (Priority: P2)

El vendedor que ya tiene un trato, pero todavía no entrega, aparta la publicación: deja de aparecer en búsquedas y nadie nuevo puede iniciar chat, aunque las conversaciones existentes siguen activas para coordinar la entrega. Si la venta no se concreta, la reactiva. Si se concreta, la marca como "Vendida" eligiendo al comprador entre quienes le escribieron; también puede cerrarla sin venta. Las publicaciones vendidas o cerradas pasan a su historial, visible en su perfil en modo lectura.

**Why this priority**: Evita que otros compradores pierdan el tiempo con piezas ya tratadas y alimenta el historial de reputación.

**Independent Test**: Un vendedor aparta una publicación, confirma que no aparece en búsquedas, la reactiva, confirma que reaparece y después la marca como vendida a un comprador del chat; la publicación aparece en su perfil como vendida, sin chat.

**Acceptance Scenarios**:

1. **Given** una publicación activa, **When** el vendedor la marca como "Apartada", **Then** deja de aparecer en búsquedas y nadie puede iniciar un chat nuevo, pero las conversaciones existentes siguen funcionando.
2. **Given** una publicación apartada, **When** el vendedor la reactiva, **Then** vuelve a aparecer en búsquedas y se pueden iniciar chats nuevos.
3. **Given** una publicación activa o apartada con conversaciones, **When** el vendedor la marca como "Vendida" y elige al comprador de la lista de quienes le escribieron, **Then** la publicación queda vendida, sale de las búsquedas y ambos quedan habilitados para calificarse.
4. **Given** una publicación que se vendió fuera de la app o que el vendedor ya no quiere ofrecer, **When** la cierra sin elegir comprador, **Then** queda "Cerrada" en su historial y no habilita calificaciones.
5. **Given** una publicación vendida o cerrada, **When** cualquier persona abre el perfil del vendedor, **Then** la ve en su historial en modo lectura, sin botón de chat y sin acceso a las conversaciones.

---

### User Story 6 - Avalar a otros usuarios para desbloquear la publicación (Priority: P2)

Un ciclista desbloqueado que conoce a otro le da su aval ("yo lo conozco") desde su perfil. Cuando el usuario reúne el número de avales configurado (3 por defecto), queda desbloqueado para publicar. El administrador también puede desbloquear a alguien directamente. El número de avales se muestra en el perfil y en cada publicación del vendedor.

**Why this priority**: Es el mecanismo que diferencia a Mercadito Biker de otros marketplaces y combate las estafas de cuentas desconocidas.

**Independent Test**: Con tres usuarios desbloqueados y uno nuevo, los tres avalan al nuevo; se comprueba que antes no podía publicar y después sí; un aval se retira y se ve el efecto.

**Acceptance Scenarios**:

1. **Given** un usuario desbloqueado viendo el perfil de otro ciclista o mecánico, **When** pulsa "Avalar", **Then** el aval se registra y el contador de avales del perfil aumenta en 1.
2. **Given** un usuario no desbloqueado, **When** intenta avalar a alguien, **Then** el sistema no se lo permite y le explica que primero debe estar desbloqueado.
3. **Given** un usuario con 2 avales y un mínimo configurado de 3, **When** recibe el tercer aval, **Then** queda desbloqueado y puede publicar.
4. **Given** un usuario que ya avaló a otro, **When** intenta avalarlo de nuevo, **Then** el sistema no cuenta un segundo aval; puede, en cambio, retirar el suyo.
5. **Given** un usuario desbloqueado por avales que, al retirarse uno, queda por debajo del mínimo, **When** intenta crear una publicación nueva, **Then** no puede hacerlo; sus publicaciones existentes siguen como estaban.
6. **Given** el administrador, **When** autoriza directamente a un usuario, **Then** ese usuario queda desbloqueado sin importar sus avales, hasta que el administrador lo revoque.
7. **Given** un comprador viendo una publicación, **When** mira los datos del vendedor, **Then** ve su número de avales, su calificación promedio y su número de ventas concretadas.

---

### User Story 7 - Calificar la transacción (Priority: P2)

Después de que el vendedor marca la publicación como vendida a un comprador, ambos se califican entre sí con 1 a 5 estrellas y un comentario opcional. Las calificaciones forman la reputación visible en el perfil público.

**Why this priority**: La reputación acumulada es lo que genera confianza entre desconocidos, que es el éxito de negocio declarado.

**Independent Test**: Tras una venta registrada, comprador y vendedor se califican; ambos perfiles muestran el nuevo promedio y el comentario.

**Acceptance Scenarios**:

1. **Given** una publicación vendida a un comprador, **When** el comprador entra a la app, **Then** ve un aviso dentro de la app para calificar al vendedor, y viceversa.
2. **Given** un participante de la venta, **When** envía su calificación de 1 a 5 estrellas con comentario opcional, **Then** se publica en el perfil del calificado y su promedio se actualiza.
3. **Given** un usuario que ya calificó esa transacción, **When** intenta calificarla de nuevo, **Then** el sistema no lo permite.
4. **Given** un usuario que no participó en la venta, **When** abre la transacción, **Then** no tiene opción de calificar.
5. **Given** una tienda que compró una pieza, **When** el vendedor la califica, **Then** la calificación aparece en el perfil de la tienda.

---

### User Story 8 - Administración: zonas, usuarios, moderación y reportes (Priority: P2)

El administrador da de alta zonas y define sus vecinas, consulta a cualquier usuario con sus publicaciones, compras, ventas y conversaciones, aprueba cuentas de tienda, desbloquea o revoca usuarios, atiende reportes, oculta publicaciones y suspende cuentas. También configura el número de avales requeridos y los precios mensuales de las promociones.

**Why this priority**: Sin zonas no hay registro, y sin moderación la confianza se pierde; es necesario antes de abrir la app al público.

**Independent Test**: El administrador crea dos zonas vecinas, revisa la ficha de un usuario con su historial, atiende un reporte ocultando la publicación y cambia el mínimo de avales; cada cambio se refleja en la app.

**Acceptance Scenarios**:

1. **Given** el panel de administración, **When** el administrador da de alta "Xalisco" y la marca como vecina de "Tepic", **Then** Xalisco aparece en el registro y en el filtro, y los usuarios de Tepic la ven marcada por defecto (y viceversa).
2. **Given** una zona con usuarios registrados, **When** el administrador intenta borrarla, **Then** el sistema no lo permite; solo puede desactivarla para nuevos registros.
3. **Given** un usuario seleccionado, **When** el administrador abre su ficha, **Then** ve sus publicaciones (en todos los estados), sus compras, sus ventas, sus avales, sus calificaciones y sus conversaciones.
4. **Given** una cuenta de tienda seleccionada, **When** el administrador abre su ficha, **Then** ve sus compras y sus promociones vigentes y pasadas.
5. **Given** un usuario que ve una publicación o un perfil sospechoso, **When** pulsa "Reportar" y escribe el motivo, **Then** el reporte aparece en el panel del administrador con un enlace a lo reportado.
6. **Given** un reporte pendiente, **When** el administrador oculta la publicación o suspende la cuenta, **Then** la publicación deja de verse y el usuario suspendido no puede entrar; el reporte queda marcado como atendido.
7. **Given** el panel de configuración, **When** el administrador cambia el mínimo de avales o los precios mensuales de las promociones, **Then** el nuevo valor aplica a partir de ese momento.

---

### User Story 9 - Promocionar una publicación por un mes (Priority: P3)

Un vendedor ciclista o mecánico solicita promocionar una publicación activa por un mes, sin suscripción. Paga fuera de la app según las instrucciones mostradas, y el administrador activa la promoción al confirmar el pago. Durante 30 días la publicación aparece primero en las búsquedas que coinciden con ella; al terminar, vuelve al orden normal. Puede volver a contratarla.

**Why this priority**: Es una fuente de ingresos, pero el marketplace funciona sin ella.

**Independent Test**: Un vendedor solicita la promoción, el administrador la activa y la publicación aparece primero en una búsqueda coincidente; al vencer, vuelve al orden cronológico.

**Acceptance Scenarios**:

1. **Given** una publicación activa, **When** el vendedor solicita promocionarla, **Then** ve el precio vigente en MXN y las instrucciones de pago, y la solicitud queda "Pendiente de pago".
2. **Given** una solicitud pendiente, **When** el administrador confirma el pago y la activa, **Then** la publicación queda promocionada por 30 días naturales a partir de la activación.
3. **Given** una promoción vigente, **When** pasan los 30 días, **Then** la publicación deja de estar promocionada sin que nadie haga nada y no se renueva sola.
4. **Given** una publicación promocionada, **When** se vende, se cierra o se aparta, **Then** deja de mostrarse en búsquedas como cualquier otra en ese estado; el tiempo de promoción no se pausa ni se reembolsa.

---

### User Story 10 - Tienda: registro aprobado, compra y promoción de servicios (Priority: P3)

Una tienda de bicicletas se registra con razón social, dirección, teléfono, correo y logotipo. El administrador la aprueba. Una vez activa, puede buscar y comprar piezas a otros usuarios (con chat incluido), pero no puede vender. Además, contrata la promoción de sus servicios o promociones por uno o más meses, sin suscripción, capturando palabras clave como "cadena" o "ajuste". Cuando un usuario busca un término que coincide con esas palabras en su zona, la promoción de la tienda aparece en un espacio aparte de los resultados.

**Why this priority**: Amplía la comunidad y los ingresos, pero depende de que el marketplace entre particulares ya funcione.

**Independent Test**: Una tienda se registra, el administrador la aprueba, compra una pieza por chat, solicita una promoción con la palabra clave "cadena", el administrador la activa y un usuario que busca "cadena" en esa zona ve la promoción aparte de los resultados.

**Acceptance Scenarios**:

1. **Given** una tienda recién registrada, **When** intenta usar la app, **Then** ve que su cuenta está "En revisión" y no puede chatear ni solicitar promociones hasta ser aprobada.
2. **Given** una tienda aprobada, **When** abre una publicación activa, **Then** puede iniciar chat y comprar, pero no tiene opción para crear publicaciones de venta.
3. **Given** una tienda aprobada, **When** solicita una promoción con título, descripción, imagen, palabras clave y número de meses, **Then** ve el total en MXN (precio mensual × meses) y las instrucciones de pago, y la solicitud queda "Pendiente de pago".
4. **Given** una promoción de tienda activada por el administrador, **When** un usuario busca "cadena" con la zona de la tienda seleccionada y "cadena" es una palabra clave de la promoción, **Then** la promoción aparece en un espacio separado y rotulado como "Promoción de tienda", sin mezclarse con las publicaciones.
5. **Given** una promoción de tienda vigente, **When** un usuario busca un término que no coincide con ninguna de sus palabras clave, **Then** la promoción no se muestra.
6. **Given** una promoción de tienda, **When** se cumple el número de meses contratado, **Then** deja de mostrarse y no se renueva sola.
7. **Given** cualquier visitante, **When** abre el perfil público de una tienda, **Then** ve razón social, logotipo, dirección, teléfono del negocio, zona, calificaciones y promociones vigentes.

---

### Edge Cases

- **Arranque sin avaladores**: al inicio nadie está desbloqueado; el administrador desbloquea manualmente a los primeros usuarios de confianza, que después pueden avalar a otros.
- **Auto-aval y avales cruzados**: nadie puede avalarse a sí mismo; cada usuario cuenta como máximo un aval por persona avalada.
- **Usuario suspendido**: no puede entrar; sus publicaciones activas dejan de verse en búsquedas; sus avales dados dejan de contar; sus conversaciones se conservan para el administrador.
- **Comprador equivocado**: si el vendedor marcó como comprador a la persona equivocada, el afectado puede reportarlo; el administrador revisa la conversación.
- **Vender sin chats**: una publicación sin conversaciones solo puede cerrarse sin comprador (no genera calificaciones).
- **Publicación apartada y nuevos interesados**: un usuario con el enlace directo a una publicación apartada ve el aviso "Apartado" y no puede iniciar un chat nuevo.
- **Zona desactivada**: los usuarios existentes conservan su zona y sus publicaciones siguen visibles; nadie nuevo puede registrarse en ella.
- **Cambio de zona del usuario**: sus publicaciones activas pasan a mostrarse en la nueva zona.
- **Cambio de precios o del mínimo de avales**: no afecta las promociones ya activadas ni desbloquea o bloquea retroactivamente a usuarios ya desbloqueados.
- **Fotos**: no se acepta una publicación sin fotos ni con más de 10; se rechazan archivos que no sean imagen o que excedan el tamaño máximo, con un mensaje claro.
- **Precio**: debe ser mayor a $0.00 MXN; se muestra siempre en formato mexicano.
- **Enlace de recuperación de contraseña vencido o ya usado**: se informa al usuario y se le permite solicitar uno nuevo.
- **Mensajes mientras el otro está desconectado**: se guardan y se muestran como no leídos cuando el destinatario entra a la app.
- **Búsqueda sin zonas seleccionadas**: el sistema pide elegir al menos una zona.

## Requirements *(mandatory)*

### Functional Requirements

**Cuentas, perfiles y acceso**

- **FR-001**: El sistema DEBE permitir el registro gratuito de cuentas de tipo **Ciclista/Mecánico** con nombre, correo, contraseña, teléfono de contacto, foto opcional, etiqueta ("Ciclista" o "Mecánico") y zona.
- **FR-002**: El sistema DEBE permitir el registro de cuentas de tipo **Tienda** con razón social, dirección, teléfono, correo, contraseña, logotipo como foto de perfil y zona. La cuenta queda "En revisión" hasta que el administrador la apruebe.
- **FR-003**: El sistema DEBE permitir registrarse únicamente en una zona activa dada de alta por el administrador.
- **FR-004**: Los usuarios DEBEN poder editar su perfil, incluido el cambio de zona entre las zonas activas.
- **FR-005**: El sistema DEBE permitir restablecer la contraseña mediante un enlace enviado al correo registrado. El enlace debe ser de un solo uso y con vigencia limitada.
- **FR-006**: El perfil público de un Ciclista/Mecánico DEBE mostrar nombre, foto, etiqueta, zona, número de avales, calificación promedio con número de calificaciones y comentarios, número de ventas concretadas y publicaciones vendidas o cerradas en modo lectura. NO DEBE mostrar teléfono ni correo.
- **FR-007**: El perfil público de una Tienda DEBE mostrar razón social, logotipo, dirección, teléfono del negocio, zona, calificaciones y promociones vigentes. NO DEBE mostrar el correo.
- **FR-008**: El teléfono de contacto de un Ciclista/Mecánico DEBE ser visible solo para el propio usuario y el administrador, y se usa para aclaraciones administrativas.

**Confianza: avales y desbloqueo**

- **FR-009**: Un Ciclista/Mecánico DEBE estar **desbloqueado** para crear publicaciones. Se desbloquea al reunir el mínimo de avales configurado (3 por defecto) o por autorización directa del administrador.
- **FR-010**: Solo los Ciclistas/Mecánicos desbloqueados DEBEN poder avalar a otros Ciclistas/Mecánicos. Nadie puede avalarse a sí mismo, y cada persona puede dar como máximo un aval a la misma persona.
- **FR-011**: Quien dio un aval DEBE poder retirarlo. Si un usuario desbloqueado por avales queda por debajo del mínimo, NO DEBE poder crear publicaciones nuevas, y sus publicaciones existentes no cambian.
- **FR-012**: El administrador DEBE poder desbloquear y revocar a cualquier usuario sin importar sus avales.
- **FR-013**: Cuando un usuario no desbloqueado intenta publicar, el sistema DEBE mostrarle cuántos avales tiene, cuántos le faltan y que el administrador también puede autorizarlo.

**Publicaciones**

- **FR-014**: Los Ciclistas/Mecánicos desbloqueados DEBEN poder crear publicaciones con nombre, descripción, categoría (bicicleta, componente, accesorio, ropa/equipo), estado (nuevo/usado), precio de referencia en MXN mayor a cero y de 1 a 10 fotos. La zona de la publicación es la del vendedor.
- **FR-015**: Las cuentas Tienda NO DEBEN poder crear publicaciones de venta.
- **FR-016**: Una publicación DEBE tener uno de estos estados: **Activa**, **Apartada**, **Vendida**, **Cerrada** u **Oculta por moderación**.
- **FR-017**: El vendedor DEBE poder editar una publicación Activa o Apartada. Las publicaciones Vendidas o Cerradas no se pueden editar.
- **FR-018**: El vendedor DEBE poder eliminar definitivamente una publicación solo si no tiene conversaciones. Si las tiene, el sistema DEBE ofrecerle cerrarla.
- **FR-019**: El vendedor DEBE poder pasar una publicación de Activa a Apartada y de Apartada a Activa.
- **FR-020**: El vendedor DEBE poder marcar una publicación Activa o Apartada como Vendida, eligiendo al comprador entre los usuarios con los que tiene conversación en esa publicación, o como Cerrada sin comprador.
- **FR-021**: Las publicaciones Vendidas y Cerradas DEBEN conservarse en el historial del vendedor, visibles en su perfil en modo lectura y sin opción de chat.
- **FR-022**: Todos los precios DEBEN mostrarse en pesos mexicanos con formato mexicano (por ejemplo `$1,250.00 MXN`).

**Búsqueda y exploración**

- **FR-023**: Cualquier persona, con o sin sesión, DEBE poder explorar y buscar publicaciones y ver su detalle.
- **FR-024**: La búsqueda DEBE filtrar por una o varias zonas. Para un usuario con sesión, el filtro inicia con su zona y las zonas vecinas; para un visitante, el filtro inicia vacío y le pide elegir. En ambos casos el filtro se puede ajustar antes de buscar.
- **FR-025**: Los resultados DEBEN incluir solo publicaciones **Activas** de las zonas seleccionadas que coincidan con el texto buscado en nombre o descripción, sin distinguir mayúsculas ni acentos. Sin texto, se muestran todas las Activas de esas zonas.
- **FR-026**: Los resultados DEBEN ordenarse así: primero las publicaciones con promoción vigente que cumplen el filtro y el texto, y después las demás. Dentro de cada grupo, de la más reciente a la más antigua.
- **FR-027**: El sistema NO DEBE mostrar sugerencias ni publicaciones promocionadas que no coincidan con la búsqueda. Si no hay resultados, DEBE mostrar un mensaje de "sin resultados".
- **FR-028**: Cada resultado DEBE mostrar foto principal, nombre, precio, zona, fecha de publicación y, en su caso, la marca "Promocionado".
- **FR-029**: El detalle de una publicación DEBE mostrar los datos del vendedor con su número de avales, su calificación promedio y su número de ventas concretadas.

**Chat y notificaciones dentro de la app**

- **FR-030**: Solo los usuarios con sesión iniciada DEBEN poder iniciar un chat. Un visitante que lo intente DEBE ser dirigido a iniciar sesión o registrarse.
- **FR-031**: Cualquier usuario con sesión (Ciclista/Mecánico o Tienda aprobada), excepto el propio vendedor, DEBE poder iniciar una conversación sobre una publicación **Activa**. Existe una sola conversación por comprador y publicación.
- **FR-032**: Los mensajes DEBEN entregarse en tiempo real, es decir, aparecer en la pantalla del destinatario sin recargar.
- **FR-033**: Una conversación DEBE ser visible solo para su comprador, el vendedor y el administrador.
- **FR-034**: Todo el historial de cada conversación DEBE conservarse. Los participantes no pueden borrarlo ni editarlo.
- **FR-035**: En una publicación Apartada, las conversaciones existentes DEBEN seguir activas y NO DEBEN poder iniciarse nuevas. En una Vendida o Cerrada, las conversaciones quedan en modo lectura para sus participantes.
- **FR-036**: El sistema DEBE mostrar dentro de la app un indicador con el número de conversaciones que tienen mensajes sin leer, y marcar como leídos los mensajes al abrir la conversación.

**Calificaciones**

- **FR-037**: Cuando una publicación se marca como Vendida, el comprador y el vendedor DEBEN poder calificarse mutuamente una sola vez, con 1 a 5 estrellas y un comentario opcional. Ninguna otra persona puede calificar esa transacción.
- **FR-038**: El sistema DEBE mostrar dentro de la app un aviso de calificación pendiente a ambos participantes.
- **FR-039**: La calificación promedio y los comentarios DEBEN mostrarse en el perfil público del calificado, ya sea Ciclista/Mecánico o Tienda.

**Promociones**

- **FR-040**: Un vendedor DEBE poder solicitar la promoción de una publicación Activa por un periodo de 30 días naturales, sin renovación automática. La solicitud muestra el precio vigente en MXN y las instrucciones de pago fuera de la app.
- **FR-041**: Una Tienda aprobada DEBE poder solicitar la promoción de un servicio u oferta con título, descripción, una imagen, palabras clave y número de meses (de 1 a 12 por solicitud; puede volver a contratar al terminar). La solicitud muestra el total (precio mensual × meses) y las instrucciones de pago fuera de la app. No hay renovación automática.
- **FR-042**: Una solicitud de promoción DEBE quedar "Pendiente de pago" hasta que el administrador la active al confirmar el pago, o la rechace. La vigencia cuenta desde la activación: 30 días por cada mes contratado.
- **FR-043**: Al terminar su vigencia, una promoción DEBE dejar de aplicarse automáticamente.
- **FR-044**: Una promoción de tienda vigente DEBE mostrarse en un espacio separado de los resultados, rotulado "Promoción de tienda", cuando el texto buscado contiene al menos una de sus palabras clave (sin distinguir mayúsculas ni acentos) y la zona de la tienda está entre las zonas filtradas. Se muestran como máximo 3 promociones de tienda por búsqueda, priorizando las activadas más recientemente.

**Administración**

- **FR-045**: El administrador DEBE poder dar de alta, editar y desactivar zonas, y definir qué zonas son vecinas entre sí (relación recíproca). No se puede borrar una zona con usuarios.
- **FR-046**: El administrador DEBE poder buscar y seleccionar cualquier usuario y ver sus publicaciones en todos los estados, sus compras, sus ventas, sus avales dados y recibidos, sus calificaciones y sus conversaciones. En el caso de una Tienda, además, sus promociones vigentes y pasadas.
- **FR-047**: El administrador DEBE poder aprobar o rechazar cuentas de Tienda.
- **FR-048**: Cualquier usuario con sesión DEBE poder reportar una publicación o un perfil indicando un motivo. Los reportes llegan a una lista del panel de administración.
- **FR-049**: El administrador DEBE poder ocultar publicaciones, suspender y reactivar cuentas, y marcar reportes como atendidos.
- **FR-050**: El administrador DEBE poder configurar el mínimo de avales requeridos, el precio de la promoción de publicación (por 30 días), el precio mensual de la promoción de tienda y el texto de instrucciones de pago.
- **FR-051**: El administrador DEBE poder activar o rechazar solicitudes de promoción y ver las promociones vigentes y pasadas.
- **FR-052**: Todos los textos visibles para el usuario DEBEN estar en español de México.

### Key Entities *(include if feature involves data)*

- **Usuario**: persona con cuenta. Tiene un tipo (Ciclista/Mecánico, Tienda o Administrador), correo, contraseña, zona, estado de la cuenta (activa, en revisión, suspendida) y, para Ciclista/Mecánico, si está desbloqueado y por qué vía (avales o administrador).
- **Perfil de Ciclista/Mecánico**: nombre, foto, teléfono privado y etiqueta (Ciclista o Mecánico).
- **Perfil de Tienda**: razón social, dirección, teléfono, logotipo y estado de aprobación.
- **Zona**: ciudad o municipio dado de alta por el administrador. Tiene un nombre, si está activa y la lista de zonas vecinas.
- **Aval**: relación entre quien avala y quien es avalado, con su fecha. Puede retirarse.
- **Publicación**: nombre, descripción, categoría, estado de la pieza, precio en MXN, fotos (1–10), zona, vendedor, estado de la publicación y fecha. Si se vendió, también el comprador.
- **Conversación**: chat entre un comprador y el vendedor sobre una publicación. Contiene los mensajes.
- **Mensaje**: autor, texto, fecha y hora, y si ya fue leído.
- **Calificación**: estrellas (1–5), comentario opcional, quién califica, a quién y por qué publicación vendida.
- **Promoción de publicación**: publicación promocionada, precio, estado (pendiente de pago, activa, vencida, rechazada) y fechas de inicio y fin.
- **Promoción de tienda**: tienda, título, descripción, imagen, palabras clave, meses contratados, total, estado y fechas de inicio y fin.
- **Reporte**: quién reporta, qué se reporta (publicación o perfil), motivo, fecha y si ya fue atendido.
- **Configuración**: mínimo de avales, precios de las promociones e instrucciones de pago.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Una persona nueva completa su registro y entra a la app en menos de 3 minutos.
- **SC-002**: Un vendedor desbloqueado publica una pieza con fotos en menos de 5 minutos y la encuentra de inmediato en la búsqueda de su zona.
- **SC-003**: Al buscar, los resultados aparecen en menos de 2 segundos (medido con cronómetro) con al menos 1,000 publicaciones activas en la app.
- **SC-004**: Un mensaje enviado en el chat aparece en la pantalla del otro participante en menos de 3 segundos sin recargar, y el indicador de no leídos se actualiza.
- **SC-005**: En 20 búsquedas de prueba con distintas zonas y términos, el 100% de los resultados pertenecen a las zonas seleccionadas, están Activos y coinciden con el término. En ninguna aparece una publicación o promoción de tienda que no coincida.
- **SC-006**: Probado con dos cuentas compradoras, ninguna puede ver la conversación de la otra con el mismo vendedor (0 casos).
- **SC-007**: El 100% de los intentos de publicar de usuarios no desbloqueados se rechazan con el mensaje de avales faltantes, y el 100% de los intentos de una Tienda de crear una venta se rechazan.
- **SC-008**: El 90% de los usuarios de prueba encuentran, en su primer intento y sin ayuda, una pieza específica de su zona y le escriben al vendedor.
- **SC-009**: En los primeros 3 meses de operación, al menos el 60% de las publicaciones marcadas como Vendidas reciben al menos una calificación (consultable en el panel de administración).
- **SC-010**: En los primeros 3 meses, menos del 2% de las ventas calificadas (publicaciones vendidas con al menos una calificación) tienen un reporte de estafa confirmado por el administrador sobre esa publicación o sobre alguno de sus dos participantes. El porcentaje se ve en el panel de administración. Es la medida del éxito de negocio: comprar y vender sin problemas entre desconocidos.
- **SC-011**: Todos los precios visibles en la app se muestran en el formato `$1,250.00 MXN` (revisión visual de 100% de las pantallas con precios).

## Assumptions

- Las cuentas de administrador se crean al poner en marcha el sistema; no hay registro público de administradores.
- El registro no requiere verificar el correo. La confianza se construye con avales y calificaciones, y el correo solo se usa para recuperar la contraseña.
- El único correo que envía el sistema es el de restablecimiento de contraseña. El resto de los avisos (mensajes sin leer, calificaciones pendientes, estado de solicitudes) son solo dentro de la app.
- Las publicaciones no caducan automáticamente.
- "Un mes" de promoción equivale a 30 días naturales desde que el administrador la activa.
- Al inicio, el administrador desbloquea manualmente a los primeros usuarios de confianza para que puedan empezar a avalar.
- Las cuentas Tienda no avalan ni reciben avales, porque no venden. Su confianza se refleja en la aprobación del administrador y en sus calificaciones como compradoras.
- Los datos públicos del negocio (dirección y teléfono de la tienda) se muestran porque sirven para que los ciclistas aprovechen sus promociones.
- Las fotos tienen un tamaño máximo razonable por imagen (por ejemplo, 5 MB). El valor exacto se fija en el plan.
- La app es web y se usa desde el navegador de computadoras y teléfonos. Una app móvil nativa queda fuera de alcance.
- No hay pasarela de pagos. Todo cobro de promociones se hace fuera de la app y lo confirma el administrador.
- **Fuera de alcance en esta versión**: notificaciones por correo (salvo el restablecimiento de contraseña), cliente móvil nativo, pagos en línea, idiomas y monedas distintos al español de México y MXN, envíos o paquetería y cualquier pago entre comprador y vendedor dentro de la app.
