// Package cache envuelve Redis con degradación: si Redis falla, la app sigue sin caché.
package cache

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	rdb *redis.Client // nil = sin caché
}

// New acepta una URL vacía y devuelve una caché deshabilitada.
func New(url string) (*Cache, error) {
	if url == "" {
		return &Cache{}, nil
	}
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	return &Cache{rdb: redis.NewClient(opt)}, nil
}

func (c *Cache) Ping(ctx context.Context) bool {
	if c.rdb == nil {
		return false
	}
	return c.rdb.Ping(ctx).Err() == nil
}

// GetOrSetJSON lee la clave; si no existe, ejecuta load, guarda el resultado y lo devuelve.
func GetOrSetJSON[T any](ctx context.Context, c *Cache, key string, ttl time.Duration, load func() (T, error)) (T, error) {
	var zero T
	if c.rdb != nil {
		if raw, err := c.rdb.Get(ctx, key).Bytes(); err == nil {
			var v T
			if json.Unmarshal(raw, &v) == nil {
				return v, nil
			}
		} else if err != redis.Nil {
			slog.Warn("caché no disponible (lectura)", "error", err)
		}
	}
	v, err := load()
	if err != nil {
		return zero, err
	}
	if c.rdb != nil {
		if raw, err := json.Marshal(v); err == nil {
			if err := c.rdb.Set(ctx, key, raw, ttl).Err(); err != nil {
				slog.Warn("caché no disponible (escritura)", "error", err)
			}
		}
	}
	return v, nil
}

func (c *Cache) Delete(ctx context.Context, keys ...string) {
	if c.rdb == nil || len(keys) == 0 {
		return
	}
	if err := c.rdb.Del(ctx, keys...).Err(); err != nil {
		slog.Warn("caché no disponible (borrado)", "error", err)
	}
}

// Version devuelve el número de versión actual de una familia de claves ("search:v").
func (c *Cache) Version(ctx context.Context, name string) string {
	if c.rdb == nil {
		return "0"
	}
	v, err := c.rdb.Get(ctx, name).Result()
	if err != nil {
		return "0"
	}
	return v
}

// Bump incrementa la versión: deja obsoletas, de un golpe, todas las claves de esa familia.
func (c *Cache) Bump(ctx context.Context, name string) {
	if c.rdb == nil {
		return
	}
	if err := c.rdb.Incr(ctx, name).Err(); err != nil {
		slog.Warn("caché no disponible (versión)", "error", err)
	}
}

// Counter es el resultado de contar una petición en una ventana fija (data-model.md §4).
// El valor guardado en Redis es solo un entero: no se guardan rutas, cuerpos ni datos personales.
type Counter struct {
	Count   int64         // peticiones en la ventana actual, incluida esta
	ResetIn time.Duration // tiempo hasta que empiece una ventana nueva
	OK      bool          // false = Redis no respondió; quien llama debe dejar pasar
}

// Count suma una petición a la clave y devuelve el conteo y el tiempo restante de la ventana.
// La ventana se fija solo en la primera petición (EXPIRE NX), en la misma transacción que el
// INCR: así una clave nunca queda sin vencimiento.
func (c *Cache) Count(ctx context.Context, key string, window time.Duration) Counter {
	if c.rdb == nil {
		return Counter{}
	}
	var incr *redis.IntCmd
	var ttl *redis.DurationCmd
	_, err := c.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		incr = p.Incr(ctx, key)
		p.ExpireNX(ctx, key, window)
		ttl = p.PTTL(ctx, key)
		return nil
	})
	if err != nil {
		return Counter{}
	}
	reset := ttl.Val()
	if reset <= 0 {
		reset = window
	}
	return Counter{Count: incr.Val(), ResetIn: reset, OK: true}
}

// Hit cuenta un intento en una ventana y dice si ya se superó el límite.
// Si Redis no está disponible, no limita (degradación).
func (c *Cache) Hit(ctx context.Context, key string, limit int, window time.Duration) (exceeded bool) {
	r := c.Count(ctx, key, window)
	return r.OK && r.Count > int64(limit)
}

func (c *Cache) Reset(ctx context.Context, key string) { c.Delete(ctx, key) }

func Itoa(n int) string { return strconv.Itoa(n) }
