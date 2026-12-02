// Package httpx reúne lo común de la capa HTTP: errores en es-MX, sesión, roles y límite de intentos.
package httpx

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Catálogo único de errores (código → estado HTTP y mensaje en español de México).
type errDef struct {
	Status  int
	Message string
}

var catalog = map[string]errDef{
	"VALIDATION":                 {400, "Revisa los datos capturados."},
	"AUTH_REQUIRED":              {401, "Inicia sesión para continuar."},
	"INVALID_CREDENTIALS":        {401, "Correo o contraseña incorrectos."},
	"ACCOUNT_SUSPENDED":          {403, "Tu cuenta está suspendida. Contacta al administrador."},
	"EMAIL_NOT_VERIFIED":         {403, "Verifica tu correo para poder hacer esto. Revisa tu bandeja o pide que te reenviemos el enlace."},
	"NOT_UNLOCKED":               {403, "Aún no puedes hacerlo: necesitas avales de otros ciclistas o la autorización del administrador."},
	"SHOP_CANNOT_SELL":           {403, "Las tiendas no pueden publicar piezas a la venta."},
	"SHOP_PENDING_REVIEW":        {403, "Tu cuenta de tienda está en revisión. El administrador debe aprobarla primero."},
	"ADMIN_ONLY":                 {403, "Solo el administrador puede hacer esto."},
	"FORBIDDEN":                  {403, "No tienes permiso para hacer esto."},
	"NOT_FOUND":                  {404, "No encontramos lo que buscas."},
	"LISTING_NOT_ACTIVE":         {409, "Esta publicación ya no está disponible."},
	"LISTING_HAS_CONVERSATIONS":  {409, "Esta publicación ya tiene conversaciones; puedes cerrarla para que quede en tu historial."},
	"LISTING_NOT_EDITABLE":       {409, "Una publicación vendida o cerrada ya no se puede editar."},
	"INVALID_TRANSITION":         {409, "Ese cambio de estado no es posible para esta publicación."},
	"BUYER_NOT_IN_CONVERSATIONS": {400, "El comprador debe ser alguien que te escribió por chat en esta publicación."},
	"ALREADY_RATED":              {409, "Ya calificaste esta venta."},
	"NOT_A_PARTICIPANT":          {403, "Solo el comprador y el vendedor pueden calificar esta venta."},
	"ALREADY_ENDORSED":           {409, "Ya avalaste a esta persona."},
	"CANNOT_ENDORSE_SELF":        {400, "No puedes avalarte a ti mismo."},
	"TARGET_NOT_RIDER":           {400, "Solo se puede avalar a ciclistas o mecánicos."},
	"CANNOT_CHAT_OWN_LISTING":    {400, "No puedes iniciar un chat en tu propia publicación."},
	"CONVERSATION_READ_ONLY":     {409, "Esta conversación quedó en modo de solo lectura."},
	"PROMOTION_ALREADY_PENDING":  {409, "Esta publicación ya tiene una promoción pendiente o vigente."},
	"ZONE_HAS_USERS":             {409, "No se puede borrar una zona que ya tiene usuarios; desactívala en su lugar."},
	"ZONE_UNAVAILABLE":           {400, "Tu zona aún no está disponible para registrarte."},
	"EMAIL_TAKEN":                {409, "Ese correo ya está registrado."},
	"TOKEN_INVALID_OR_EXPIRED":   {400, "El enlace venció o ya se usó. Solicita uno nuevo."},
	"VERIFICATION_LINK_INVALID":  {400, "Este enlace de verificación ya no sirve. Entra a tu cuenta y pide uno nuevo."},
	"RATE_LIMITED":               {429, "Demasiados intentos. Espera unos minutos e inténtalo de nuevo."},
	"TOO_MANY_REQUESTS":          {429, "Estás haciendo demasiadas acciones muy rápido. Espera un momento e inténtalo de nuevo."},
	"INTERNAL":                   {500, "Algo salió mal de nuestro lado. Inténtalo de nuevo."},
}

// Error es un error de aplicación con código del catálogo.
type Error struct {
	Code       string
	Fields     map[string]string
	RetryAfter int // segundos; si es mayor a 0 se envía como error.retryAfter y Retry-After
}

func (e *Error) Error() string { return e.Code }

func Err(code string) *Error { return &Error{Code: code} }

// RetryErr es un error de límite con el tiempo de espera en segundos (contracts/rate-limits.md).
func RetryErr(code string, seconds int) *Error { return &Error{Code: code, RetryAfter: seconds} }

func Invalid(fields map[string]string) *Error { return &Error{Code: "VALIDATION", Fields: fields} }

func InvalidField(field, msg string) *Error { return Invalid(map[string]string{field: msg}) }

// Fail escribe la respuesta de error con el formato de contracts/api.md.
func Fail(c *gin.Context, err error) {
	var ae *Error
	if !errors.As(err, &ae) {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			fields := map[string]string{}
			for _, f := range ve {
				fields[lowerFirst(f.Field())] = fieldMessage(f)
			}
			ae = Invalid(fields)
		} else {
			c.Error(err) //nolint:errcheck
			ae = Err("INTERNAL")
		}
	}
	def, ok := catalog[ae.Code]
	if !ok {
		def = catalog["INTERNAL"]
	}
	body := gin.H{"code": ae.Code, "message": def.Message}
	if len(ae.Fields) > 0 {
		body["fields"] = ae.Fields
	}
	if ae.RetryAfter > 0 {
		body["retryAfter"] = ae.RetryAfter
		c.Header("Retry-After", strconv.Itoa(ae.RetryAfter))
	}
	c.AbortWithStatusJSON(def.Status, gin.H{"error": body})
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return string(append([]byte{s[0] | 0x20}, s[1:]...))
}

func fieldMessage(f validator.FieldError) string {
	switch f.Tag() {
	case "required":
		return "Este dato es obligatorio."
	case "email":
		return "Escribe un correo válido."
	case "min":
		return "Es demasiado corto (mínimo " + f.Param() + ")."
	case "max":
		return "Es demasiado largo (máximo " + f.Param() + ")."
	case "oneof":
		return "Elige una opción válida."
	case "gt", "gte":
		return "El valor debe ser mayor."
	}
	return "El valor no es válido."
}

func OK(c *gin.Context, code int, body any) { c.JSON(code, body) }

func NoContent(c *gin.Context) { c.Status(http.StatusNoContent) }
