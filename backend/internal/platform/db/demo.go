package db

import (
	"fmt"

	"gorm.io/gorm"
)

// SeedDemo carga publicaciones de demostración para validar el rendimiento de la búsqueda (SC-003).
// Es una herramienta de validación, no una función para usuarios: el llamador debe negarse a correr en producción.
func SeedDemo(g *gorm.DB, listings int) error {
	if listings < 1 {
		return fmt.Errorf("el número de publicaciones debe ser mayor a cero")
	}
	return g.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO zones (name) VALUES ('Demo Tepic'), ('Demo Xalisco') ON CONFLICT (name) DO NOTHING`).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO users (email, password_hash, role, status, zone_id, unlock_status)
			SELECT 'demo-vendedor@mercadito.local', '!sin-acceso', 'rider', 'active', z.id, 'admin' FROM zones z WHERE z.name = 'Demo Tepic'
			ON CONFLICT (email) DO NOTHING`).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO rider_profiles (user_id, display_name, label, phone)
			SELECT u.id, 'Vendedor Demo', 'ciclista', '3110000000' FROM users u WHERE u.email = 'demo-vendedor@mercadito.local'
			ON CONFLICT (user_id) DO NOTHING`).Error; err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO listings (seller_id, zone_id, title, description, category, condition, price_cents, published_at)
			SELECT u.id, z.id,
				(ARRAY['Cadena','Llanta','Manubrio','Sillín','Pedales','Cassette','Cambio trasero','Frenos de disco','Rin 29','Casco'])[1 + (g % 10)]
					|| ' ' || (ARRAY['Shimano','SRAM','Maxxis','Specialized','Trek','KMC','Giant','Race Face'])[1 + (g % 8)] || ' #' || g,
				'Pieza de demostración número ' || g || ' en buen estado, lista para entrega local.',
				(ARRAY['bicicleta','componente','accesorio','ropa_equipo'])[1 + (g % 4)]::listing_category,
				(ARRAY['nuevo','usado'])[1 + (g % 2)]::listing_condition,
				10000 + (g % 500) * 100,
				now() - (g || ' minutes')::interval
			FROM generate_series(1, ?) AS g
			JOIN users u ON u.email = 'demo-vendedor@mercadito.local'
			JOIN zones z ON z.name = CASE WHEN g % 2 = 0 THEN 'Demo Tepic' ELSE 'Demo Xalisco' END`, listings).Error
	})
}
