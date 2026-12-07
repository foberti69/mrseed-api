package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

type autoSeedEntry struct {
	bankSlug   string
	brand      string
	name       string
	slug       string
	sku        string
	pres       string
	priceList  float64
	stock      int
	lineage    string
	sativa     int
	indica     int
	thcMin     float64
	thcMax     float64
	flower     string
	yieldIn    string
	terpenes   []string
	flavors    []string
	effects    map[string]int
	shortDesc  string
}

func seedAutoInventory(tx *sql.Tx, bankIDs map[string]int64, added map[string]int) error {
	// Ensure all additional banks from the real Mar del Plata stock list exist
	extraBanks := []struct {
		name, slug, origin, country, tagline, desc string
		inase                                      bool
	}{
		{"Jaque Mate Seeds", "jaque-mate", "nacional", "Argentina", "Autoflorecientes · Selección Nacional", "Banco argentino con líneas autoflorecientes modernas de alto rendimiento y perfil terpénico intenso.", true},
		{"Se+ Genetics", "se-mas", "nacional", "Argentina", "Semillas Nacionales · Alta Resina", "Criadero argentino especializado en autoflorecientes dulces, cítricas y cruces californianos estabilizados.", true},
		{"Royal Queen Seeds", "royal-queen-seeds", "importado", "Países Bajos / España", "Genética Europea Premiada", "Uno de los bancos europeos más reconocidos del mundo por la estabilidad y potencia de sus líneas automáticas y feminizadas.", true},
		{"ADN Genetics", "adn-genetics", "nacional", "Argentina", "Selección Nacional · Indoor & Exterior", "Banco argentino con genéticas estables, aromáticas y de fácil cultivo para todo el país.", true},
		{"Green House Seed Co.", "green-house-seeds", "importado", "Países Bajos", "The King of Cannabis · Ámsterdam", "Legendario banco de Ámsterdam ganador de múltiples Cannabis Cups internacionales.", true},
		{"Satánico Seeds", "satanico-seeds", "nacional", "Argentina", "Línea Auto · Gran Relación Precio/Calidad", "Banco argentino popular por sus autoflorecientes vigorosas, resistentes y accesibles en pesos argentinos.", true},
		{"Skull Genetik", "skull-genetik", "nacional", "Argentina", "Cruces Potentes · Selección Argentina", "Criadero nacional enfocado en autoflorecientes de alta potencia y gran producción de tricomas.", true},
		{"Humboldt Seed Company", "humboldt-seed-company", "importado", "EE.UU.", "California · Condado de Humboldt", "Banco californiano pionero en genética estabilizada de primera línea desde el Triángulo Esmeralda.", true},
	}

	for _, b := range extraBanks {
		var id int64
		err := tx.QueryRow(`
			INSERT INTO banks (name, slug, origin_type, country, inase_registered, logo_url, description, tagline, is_active)
			VALUES ($1, $2, $3, $4, $5, '', $6, $7, TRUE)
			ON CONFLICT (slug) DO NOTHING
			RETURNING id`,
			b.name, b.slug, b.origin, b.country, b.inase, b.desc, b.tagline,
		).Scan(&id)
		if err == sql.ErrNoRows {
			if err2 := tx.QueryRow(`SELECT id FROM banks WHERE slug = $1`, b.slug).Scan(&id); err2 != nil {
				return err2
			}
		} else if err != nil {
			return fmt.Errorf("insert extra bank %s: %w", b.slug, err)
		} else {
			added["banks"]++
		}
		bankIDs[b.slug] = id
	}

	imgBuds := []string{
		"https://images.unsplash.com/photo-1603909223429-69bb7101f420?auto=format&fit=crop&w=900&q=80",
		"https://images.unsplash.com/photo-1536819114556-1e10f967fb61?auto=format&fit=crop&w=900&q=80",
		"https://images.unsplash.com/photo-1589140915708-20ff586fe767?auto=format&fit=crop&w=900&q=80",
		"https://images.unsplash.com/photo-1616690002178-84539d425c6b?auto=format&fit=crop&w=900&q=80",
	}

	autos := []autoSeedEntry{
		// ===== JAQUE MATE =====
		{"jaque-mate", "Jaque Mate Seeds", "Bazooka Auto", "jm-bazooka-auto", "JM-BAZ-A", "Blíster x4", 34000, 3, "Bubblegum x Gorilla Auto", 40, 60, 20, 23, "9 semanas ciclo completo", "450 - 520 g/m²", []string{"Mirceno", "Cariofileno", "Limoneno"}, []string{"Chicle", "Frutal", "Dulce"}, map[string]int{"Euforia": 85, "Relajación": 82}, "Autofloreciente nacional de sabor dulce intenso a chicle frutal y flores compactas."},
		{"jaque-mate", "Jaque Mate Seeds", "Fizz Auto", "jm-fizz-auto", "JM-FIZ-A", "Blíster x4", 34000, 2, "Citrus Skunk x Ruderalis Selecta", 65, 35, 19, 22, "8 - 9 semanas ciclo completo", "420 - 490 g/m²", []string{"Limoneno", "Terpinoleno"}, []string{"Cítrico", "Gaseosa", "Dulce"}, map[string]int{"Energía": 88, "Alegría": 86}, "Perfil efervescente y cítrico de rápida floración ideal para indoor y balcón."},
		{"jaque-mate", "Jaque Mate Seeds", "Mandarine Cream Auto", "jm-mandarine-cream-auto", "JM-MCR-A", "Blíster x4", 35500, 1, "Mandarine Cookies x Cream Auto", 50, 50, 20, 23, "9 semanas ciclo completo", "440 - 500 g/m²", []string{"Limoneno", "Valenceno", "Linalool"}, []string{"Mandarina", "Crema", "Dulce"}, map[string]int{"Bienestar": 88, "Relajación": 80}, "Aroma cremoso a mandarina dulce con abundante producción de resina."},
		{"jaque-mate", "Jaque Mate Seeds", "Bananita Punch Auto", "jm-bananita-punch-auto", "JM-BPU-A", "Blíster x4", 35500, 2, "Banana OG x Purple Punch Auto", 35, 65, 21, 24, "9 semanas ciclo completo", "460 - 530 g/m²", []string{"Mirceno", "Cariofileno", "Pineno"}, []string{"Banana", "Frutal", "Dulce"}, map[string]int{"Relajación": 89, "Euforia": 80}, "Híbrido autofloreciente frutal con notas de banana madura y final relajante."},
		{"jaque-mate", "Jaque Mate Seeds", "Black Cherry Auto", "jm-black-cherry-auto", "JM-BCH-A", "Blíster x4", 36000, 1, "Black Cherry Punch x Ruderalis", 30, 70, 21, 24, "9 semanas ciclo completo", "430 - 500 g/m²", []string{"Cariofileno", "Linalool", "Mirceno"}, []string{"Cereza", "Frutos Rojos", "Tierra"}, map[string]int{"Relajación": 90, "Bienestar": 84}, "Tonos oscuros violáceos y aroma penetrante a cereza madura."},

		// ===== SE+ =====
		{"se-mas", "Se+ Genetics", "Cannoli Cream Auto", "semas-cannoli-cream-auto", "SEM-CNC-A", "Blíster x4", 36000, 3, "Gelato x Biscotti Auto", 40, 60, 21, 24, "9 semanas ciclo completo", "450 - 520 g/m²", []string{"Cariofileno", "Limoneno", "Linalool"}, []string{"Crema", "Vainilla", "Galleta"}, map[string]int{"Euforia": 86, "Relajación": 88}, "Perfil pastelero a crema y vainilla con cogollos densos y resinosos."},
		{"se-mas", "Se+ Genetics", "Guggi Lemon Auto", "semas-guggi-lemon-auto", "SEM-GGL-A", "Blíster x4", 35000, 1, "Gucci OG x Lemon Haze Auto", 60, 40, 20, 23, "8 - 9 semanas ciclo completo", "440 - 510 g/m²", []string{"Limoneno", "Pineno"}, []string{"Limón", "Kush", "Cítrico"}, map[string]int{"Energía": 86, "Euforia": 85}, "Explosión cítrica con fondo Kush clásico y ciclo ágil."},
		{"se-mas", "Se+ Genetics", "Citric Galatic Auto", "semas-citric-galatic-auto", "SEM-CGA-A", "Blíster x4", 35000, 2, "Tangie x Space Queen Auto", 65, 35, 20, 22, "9 semanas ciclo completo", "450 - 500 g/m²", []string{"Limoneno", "Terpinoleno"}, []string{"Naranja", "Pomelo", "Herbal"}, map[string]int{"Creatividad": 88, "Energía": 85}, "Autofloreciente sativa-dominante de aroma cítrico intenso."},
		{"se-mas", "Se+ Genetics", "Tutti Purple Auto", "semas-tutti-purple-auto", "SEM-TPU-A", "Blíster x4", 36500, 2, "Purple Punch x Zkittlez Auto", 35, 65, 20, 23, "8 - 9 semanas ciclo completo", "430 - 490 g/m²", []string{"Mirceno", "Linalool", "Cariofileno"}, []string{"Frutal", "Caramelo", "Uva"}, map[string]int{"Relajación": 87, "Alegría": 84}, "Flores violetas y perfil tutti-frutti dulce muy aromático."},
		{"se-mas", "Se+ Genetics", "OG Kush Auto (Se+)", "semas-og-kush-auto", "SEM-OGK-A", "Blíster x4", 34500, 1, "OG Kush California x Ruderalis", 25, 75, 20, 23, "8 - 9 semanas ciclo completo", "420 - 480 g/m²", []string{"Mirceno", "Limoneno", "Cariofileno"}, []string{"Tierra", "Pino", "Combustible"}, map[string]int{"Relajación": 91, "Descanso": 85}, "Versión automática del clásico OG Kush californiano."},

		// ===== ROYAL QUEEN SEEDS =====
		{"royal-queen-seeds", "Royal Queen Seeds", "Fat Banana Auto", "rqs-fat-banana-auto", "RQS-FBA-A", "Blíster x3", 54000, 1, "Fat Banana x Cookies Auto", 20, 70, 21, 22, "9 - 10 semanas ciclo completo", "375 - 450 g/m²", []string{"Mirceno", "Limoneno", "Cariofileno"}, []string{"Banana", "Dulce", "Tierra"}, map[string]int{"Relajación": 92, "Bienestar": 86}, "Índica automática premiada de sabor tropical a banana dulce y gran potencia."},
		{"royal-queen-seeds", "Royal Queen Seeds", "Royal Cheese Auto", "rqs-royal-cheese-auto", "RQS-RCH-A", "Blíster x3", 52000, 1, "Cheese x Royal Critical x Ruderalis", 30, 50, 15, 17, "10 - 11 semanas ciclo completo", "425 - 475 g/m²", []string{"Cariofileno", "Mirceno"}, []string{"Queso", "Especias", "Skunk"}, map[string]int{"Relajación": 85, "Euforia": 78}, "Clásico aroma intenso a queso curado con producción generosa."},
		{"royal-queen-seeds", "Royal Queen Seeds", "Do-Si-Dos Auto", "rqs-dosidos-auto", "RQS-DSD-A", "Blíster x3", 55000, 1, "Do-Si-Dos x Cookies Auto", 35, 60, 20, 22, "9 - 10 semanas ciclo completo", "350 - 400 g/m²", []string{"Limoneno", "Cariofileno", "Linalool"}, []string{"Cítrico", "Galleta", "Dulce"}, map[string]int{"Relajación": 88, "Creatividad": 80}, "Híbrido Cali automático de sabor dulce-cítrico y efecto equilibrado."},

		// ===== ADN GENETICS =====
		{"adn-genetics", "ADN Genetics", "Somango Auto", "adn-somango-auto", "ADN-SOM-A", "Blíster x4", 33500, 1, "Somango x Ruderalis Selecta", 25, 75, 18, 21, "9 semanas ciclo completo", "420 - 480 g/m²", []string{"Mirceno", "Limoneno"}, []string{"Mango", "Tropical", "Dulce"}, map[string]int{"Relajación": 84, "Alegría": 86}, "Aroma tropical a mango maduro y cultivo súper amigable."},
		{"adn-genetics", "ADN Genetics", "Deep Haze Auto", "adn-deep-haze-auto", "ADN-DHZ-A", "Blíster x4", 34000, 1, "Amnesia Haze x Deep Chunk Auto", 75, 25, 20, 22, "9 - 10 semanas ciclo completo", "450 - 520 g/m²", []string{"Terpinoleno", "Pineno"}, []string{"Incienso", "Cítrico", "Madera"}, map[string]int{"Energía": 90, "Creatividad": 88}, "Sativa automática de efecto cerebral claro y notas inciensadas."},

		// ===== DUTCH PASSION =====
		{"dutch-passion", "Dutch Passion", "Frozen Biscotti Auto", "dp-frozen-biscotti-auto", "DP-FBC-A", "Blíster x3", 59000, 1, "Auto Oreoz x Biscotti", 40, 60, 22, 25, "11 semanas ciclo completo", "450 - 550 g/m²", []string{"Cariofileno", "Limoneno", "Linalool"}, []string{"Galleta", "Diésel", "Crema", "Frutal"}, map[string]int{"Euforia": 90, "Relajación": 89}, "Autofloreciente ultra resinosa con aspecto escarchado y perfil cookies-diésel."},

		// ===== GREEN HOUSE =====
		{"green-house-seeds", "Green House Seed Co.", "Gelato 41 Auto", "ghs-gelato-41-auto", "GHS-G41-A", "Blíster x3", 58000, 1, "Gelato #41 x Gelato #41 Auto", 40, 60, 21, 24, "9 - 10 semanas ciclo completo", "450 - 500 g/m²", []string{"Cariofileno", "Limoneno", "Mirceno"}, []string{"Helado", "Dulce", "Kush", "Cremoso"}, map[string]int{"Relajación": 88, "Bienestar": 90}, "Versión automática oficial de Green House del famoso fenotipo Gelato #41."},

		// ===== BSF SEEDS (AUTO STOCK REAL) =====
		{"bsf-seeds", "BSF Seeds", "Gorilla Faster XXL Auto", "bsf-gorilla-faster-xxl-auto", "BSF-GFX-A", "Blíster x4", 56000, 1, "Gorilla Glue #4 x Ruderalis XXL", 40, 60, 22, 25, "8 - 9 semanas ciclo completo", "500 - 600 g/m²", []string{"Cariofileno", "Mirceno", "Limoneno"}, []string{"Diésel", "Pino", "Chocolate"}, map[string]int{"Euforia": 91, "Relajación": 88}, "Versión XXL rápida y automática de la Gorilla Glue con producción sobresaliente."},
		{"bsf-seeds", "BSF Seeds", "Critical +2 Auto", "bsf-critical-auto", "BSF-CRT-A", "Blíster x4", 48500, 2, "Critical +2 x Ruderalis Selecta", 30, 70, 18, 20, "8 - 9 semanas ciclo completo", "450 - 550 g/m²", []string{"Mirceno", "Pineno", "Limoneno"}, []string{"Skunk", "Dulce", "Cítrico"}, map[string]int{"Relajación": 86, "Bienestar": 84}, "Clásica Critical automática: rápida, rendidora y resistente."},
		{"bsf-seeds", "BSF Seeds", "Orange Blossom XXL Auto", "bsf-orange-blossom-auto", "BSF-OBL-A", "Blíster x4", 52000, 1, "California Orange x Skunk Auto", 70, 30, 19, 21, "10 - 11 semanas ciclo completo", "400 - 600 g/m²", []string{"Limoneno", "Valenceno"}, []string{"Naranja", "Mandarina", "Frutal"}, map[string]int{"Alegría": 92, "Energía": 87}, "Autofloreciente de intenso sabor a naranja dulce y efecto alegre."},
		{"bsf-seeds", "BSF Seeds", "Moby-D XXL Auto", "bsf-moby-d-auto", "BSF-MBD-A", "Blíster x4", 51000, 1, "Moby-D x Haze Auto", 80, 20, 19, 22, "10 - 11 semanas ciclo completo", "450 - 550 g/m²", []string{"Terpinoleno", "Pineno", "Limoneno"}, []string{"Pino", "Limón", "Incienso"}, map[string]int{"Energía": 91, "Creatividad": 86}, "Versión automática XXL de la icónica Moby-D de BSF Seeds."},
		{"bsf-seeds", "BSF Seeds", "Gorilla Glue #4 Auto", "bsf-gorilla-glue-auto-x4", "BSF-GG4A-X4", "Blíster x4", 54500, 1, "Gorilla Glue #4 x 3rd Gen Auto", 35, 65, 22, 24, "9 semanas ciclo completo", "450 - 550 g/m²", []string{"Cariofileno", "Mirceno", "Limoneno"}, []string{"Diésel", "Tierra", "Chocolate"}, map[string]int{"Euforia": 90, "Relajación": 86}, "Blíster x4 de Gorilla Glue Auto de BSF: resina extrema en ciclo automático."},

		// ===== SATÁNICO SEEDS =====
		{"satanico-seeds", "Satánico Seeds", "Zomango Auto", "sat-zomango-auto", "SAT-ZOM-A", "Blíster x4", 29500, 2, "Somango x Zkittlez Auto", 35, 65, 19, 22, "9 semanas ciclo completo", "420 - 480 g/m²", []string{"Mirceno", "Limoneno"}, []string{"Mango", "Caramelo", "Frutal"}, map[string]int{"Relajación": 85, "Alegría": 84}, "Autofloreciente tropical dulce de gran rendimiento y precio accesible."},
		{"satanico-seeds", "Satánico Seeds", "Mix Auto Satánico", "sat-mix-auto", "SAT-MIX-A", "Blíster x4", 27500, 3, "Selección Mix Autofloreciente", 50, 50, 18, 22, "8 - 9 semanas ciclo completo", "400 - 500 g/m²", []string{"Mirceno", "Limoneno", "Cariofileno"}, []string{"Frutal", "Cítrico", "Dulce"}, map[string]int{"Euforia": 82, "Relajación": 82}, "Pack surtido de las mejores autoflorecientes de Satánico Seeds."},
		{"satanico-seeds", "Satánico Seeds", "Master Mint Auto", "sat-master-mint-auto", "SAT-MMT-A", "Blíster x4", 30000, 7, "Kush Mints x Ruderalis", 40, 60, 20, 23, "9 semanas ciclo completo", "440 - 510 g/m²", []string{"Limoneno", "Cariofileno", "Pineno"}, []string{"Menta", "Kush", "Galleta"}, map[string]int{"Relajación": 87, "Bienestar": 85}, "Fresco perfil mentolado con fondo cremoso y alta producción."},
		{"satanico-seeds", "Satánico Seeds", "Cheese Auto", "sat-cheese-auto", "SAT-CHS-A", "Blíster x4", 29000, 1, "UK Cheese x Ruderalis", 30, 70, 18, 20, "8 - 9 semanas ciclo completo", "410 - 470 g/m²", []string{"Cariofileno", "Mirceno"}, []string{"Queso", "Skunk", "Tierra"}, map[string]int{"Relajación": 86, "Calma": 84}, "Aroma clásico Cheese muy marcado y floración veloz."},
		{"satanico-seeds", "Satánico Seeds", "Cherry Auto", "sat-cherry-auto", "SAT-CHR-A", "Blíster x4", 29500, 3, "Cherry Pie x Ruderalis", 40, 60, 19, 22, "9 semanas ciclo completo", "420 - 490 g/m²", []string{"Mirceno", "Linalool"}, []string{"Cereza", "Dulce", "Tarta"}, map[string]int{"Alegría": 85, "Relajación": 83}, "Notas dulces de cereza y repostería en ciclo completo de 65 días."},
		{"satanico-seeds", "Satánico Seeds", "Berry Auto", "sat-berry-auto", "SAT-BRY-A", "Blíster x4", 29500, 4, "Blueberry x Ruderalis", 25, 75, 18, 21, "8 - 9 semanas ciclo completo", "420 - 480 g/m²", []string{"Mirceno", "Pineno"}, []string{"Arándanos", "Frutos del Bosque", "Dulce"}, map[string]int{"Relajación": 88, "Descanso": 84}, "Clásico perfil Blueberry con tonos azulados al final de floración."},
		{"satanico-seeds", "Satánico Seeds", "Bubble Auto", "sat-bubble-auto", "SAT-BBL-A", "Blíster x4", 29500, 4, "Bubblegum x Ruderalis", 45, 55, 18, 21, "8 - 9 semanas ciclo completo", "430 - 490 g/m²", []string{"Mirceno", "Cariofileno"}, []string{"Chicle", "Fresa", "Dulce"}, map[string]int{"Euforia": 84, "Relajación": 80}, "Sabor clásico a chicle dulce con estructura compacta."},

		// ===== SKULL GENETIK =====
		{"skull-genetik", "Skull Genetik", "Gorilla Ghost Auto", "skg-gorilla-ghost-auto", "SKG-GGH-A", "Blíster x4", 35000, 2, "Gorilla Glue #4 x Ghost OG Auto", 50, 50, 22, 25, "9 semanas ciclo completo", "460 - 540 g/m²", []string{"Cariofileno", "Limoneno", "Mirceno"}, []string{"Cítrico", "Diésel", "Floral"}, map[string]int{"Euforia": 90, "Relajación": 86}, "Cruce de altísima potencia y tricomas gruesos."},
		{"skull-genetik", "Skull Genetik", "Gorilla Ice Auto", "skg-gorilla-ice-auto", "SKG-GIC-A", "Blíster x4", 35000, 3, "Gorilla Glue x Ice Cream Auto", 35, 65, 21, 24, "9 semanas ciclo completo", "450 - 520 g/m²", []string{"Cariofileno", "Linalool"}, []string{"Helado", "Pino", "Tierra"}, map[string]int{"Relajación": 89, "Bienestar": 85}, "Cogollos blancos de resina con toque cremoso y terroso."},
		{"skull-genetik", "Skull Genetik", "Super Lemon Haze Auto (Skull)", "skg-super-lemon-haze-auto", "SKG-SLH-A", "Blíster x4", 34000, 2, "Super Lemon Haze x Ruderalis", 75, 25, 20, 23, "9 semanas ciclo completo", "450 - 520 g/m²", []string{"Limoneno", "Terpinoleno"}, []string{"Limón", "Incienso", "Dulce"}, map[string]int{"Energía": 90, "Creatividad": 86}, "Sativa cítrica estimulante en formato automático rápido."},
		{"skull-genetik", "Skull Genetik", "Mágnum Cookies Auto", "skg-magnum-cookies-auto", "SKG-MGC-A", "Blíster x4", 35500, 2, "Magnum Auto x Girl Scout Cookies", 55, 45, 21, 24, "10 semanas ciclo completo", "500 - 580 g/m²", []string{"Cariofileno", "Limoneno"}, []string{"Galleta", "Especias", "Dulce"}, map[string]int{"Euforia": 88, "Relajación": 82}, "Gran tamaño y producción gracias a la genética Magnum combinada con Cookies."},
		{"skull-genetik", "Skull Genetik", "Tangie Auto", "skg-tangie-auto", "SKG-TNG-A", "Blíster x4", 34500, 2, "Tangie x Ruderalis Selecta", 70, 30, 19, 22, "9 semanas ciclo completo", "440 - 500 g/m²", []string{"Limoneno", "Valenceno"}, []string{"Mandarina", "Naranja", "Cítrico"}, map[string]int{"Energía": 89, "Alegría": 90}, "Intenso perfil terpénico de mandarina fresca."},
		{"skull-genetik", "Skull Genetik", "Animal Cookies Auto", "skg-animal-auto", "SKG-ANM-A", "Blíster x4", 36000, 1, "Animal Cookies x Ruderalis", 30, 70, 22, 25, "9 semanas ciclo completo", "430 - 500 g/m²", []string{"Cariofileno", "Mirceno"}, []string{"Galleta", "Tierra", "Dulce"}, map[string]int{"Relajación": 92, "Bienestar": 86}, "Índica potente ideal para el descanso nocturno."},

		// ===== PACHAMAMA =====
		{"pachamama", "Pachamama", "Gorilla Auto (Pachamama)", "pac-gorilla-auto", "PAC-GOR-A", "Blíster x4", 33000, 1, "Gorilla Glue #4 x Ruderalis Orgánica", 40, 60, 21, 24, "9 semanas ciclo completo", "450 - 520 g/m²", []string{"Cariofileno", "Mirceno"}, []string{"Pino", "Diésel", "Tierra"}, map[string]int{"Euforia": 88, "Relajación": 86}, "Versión orgánica nacional de Gorilla Auto con abundante resina."},
		{"pachamama", "Pachamama", "Critical Kush Auto", "pac-critical-kush-auto", "PAC-CKU-A", "Blíster x4", 32500, 1, "Critical Mass x OG Kush Auto", 20, 80, 19, 22, "8 - 9 semanas ciclo completo", "450 - 520 g/m²", []string{"Mirceno", "Pineno"}, []string{"Tierra", "Especias", "Limón"}, map[string]int{"Relajación": 90, "Calma": 88}, "Índica rápida y compacta con excelente respuesta en cultivo orgánico."},
		{"pachamama", "Pachamama", "Strawberry Auto", "pac-strawberry-auto", "PAC-STR-A", "Blíster x4", 33000, 1, "Strawberry Cough x Ruderalis", 60, 40, 19, 21, "9 semanas ciclo completo", "420 - 480 g/m²", []string{"Mirceno", "Pineno", "Limoneno"}, []string{"Frutilla", "Dulce", "Floral"}, map[string]int{"Alegría": 89, "Creatividad": 84}, "Delicioso aroma a frutilla madura con efecto estimulante suave."},
		{"pachamama", "Pachamama", "Purple Kush Auto", "pac-purple-kush-auto", "PAC-PKU-A", "Blíster x4", 33500, 1, "Hindu Kush x Purple Afghani Auto", 15, 85, 19, 22, "8 - 9 semanas ciclo completo", "410 - 470 g/m²", []string{"Mirceno", "Linalool"}, []string{"Uva", "Tierra", "Dulce"}, map[string]int{"Relajación": 93, "Descanso": 90}, "Flores púrpuras aromáticas con relajación profunda."},
		{"pachamama", "Pachamama", "Lemon Auto", "pac-lemon-auto", "PAC-LEM-A", "Blíster x4", 32000, 1, "Lemon Skunk x Ruderalis", 65, 35, 18, 21, "8 - 9 semanas ciclo completo", "430 - 490 g/m²", []string{"Limoneno", "Terpinoleno"}, []string{"Limón", "Cítrico", "Herbal"}, map[string]int{"Energía": 86, "Claridad": 84}, "Fresca, cítrica y muy fácil de cultivar todo el año."},

		// ===== SILVER RIVER SEEDS =====
		{"silver-river-seeds", "Silver River Seeds", "Mohan Poison Auto", "srs-mohan-poison-auto", "SRS-MPO-A", "Blíster x4", 38500, 1, "Mohan Ram x Green Poison Auto", 25, 75, 20, 22, "8 semanas ciclo completo", "450 - 520 g/m²", []string{"Mirceno", "Cariofileno"}, []string{"Dulce", "Floral", "Frutal"}, map[string]int{"Relajación": 88, "Bienestar": 86}, "Cruce veloz y sumamente aromático del Río de la Plata."},
		{"silver-river-seeds", "Silver River Seeds", "Cherry Banana Auto", "srs-cherry-banana-auto", "SRS-CHB-A", "Blíster x4", 39500, 1, "Cherry Pie x Banana Kush Auto", 40, 60, 21, 24, "9 semanas ciclo completo", "460 - 530 g/m²", []string{"Mirceno", "Limoneno", "Linalool"}, []string{"Cereza", "Banana", "Dulce"}, map[string]int{"Euforia": 87, "Relajación": 85}, "Explosión frutal a cereza y banana con alta densidad de tricomas."},

		// ===== SWEET SEEDS =====
		{"sweet-seeds", "Sweet Seeds", "S.A.D. Sweet Afgani Delicious Auto", "sws-sad-auto", "SWS-SAD-A", "Blíster x3", 48000, 1, "Black Domina '98 x Ruderalis", 10, 90, 18, 20, "8 semanas ciclo completo", "400 - 500 g/m²", []string{"Mirceno", "Cariofileno"}, []string{"Almizcle", "Dulce", "Tierra"}, map[string]int{"Relajación": 92, "Calma": 89}, "Clásico de Sweet Seeds: índica afgana dulce, rápida y ultra resinosa."},
		{"sweet-seeds", "Sweet Seeds", "Crystal Candy Auto", "sws-crystal-candy-auto", "SWS-CCA-A", "Blíster x3", 49500, 1, "Crystal Candy x Sweet Special Auto", 40, 60, 18, 21, "8 semanas ciclo completo", "400 - 600 g/m²", []string{"Limoneno", "Mirceno"}, []string{"Chicle", "Gominolas", "Melón", "Fresa"}, map[string]int{"Alegría": 88, "Relajación": 82}, "Aroma inconfundible a tienda de golosinas con cristales de resina abundantes."},

		// ===== HUMBOLDT SEED COMPANY =====
		{"humboldt-seed-company", "Humboldt Seed Company", "Sour Diesel Auto", "hsc-diesel-auto-x5", "HSC-DSL-X5", "Blíster x5", 89000, 1, "Sour Diesel x Humboldt Auto", 70, 30, 22, 26, "10 semanas ciclo completo", "500 - 600 g/m²", []string{"Cariofileno", "Limoneno", "Mirceno"}, []string{"Diésel", "Combustible", "Cítrico", "Pino"}, map[string]int{"Energía": 93, "Euforia": 91, "Creatividad": 86}, "Blíster x5 oficial de Humboldt: potencia californiana con clásico perfil Sour Diesel."},
	}

	for idx, a := range autos {
		bankID, ok := bankIDs[a.bankSlug]
		if !ok {
			continue
		}
		img := imgBuds[idx%len(imgBuds)]
		galJSON, _ := json.Marshal([]string{img})

		var pid int64
		err := tx.QueryRow(`
			INSERT INTO products (category, subcategory, bank_id, brand, name, slug, main_image_url, gallery_urls, short_description, is_featured)
			VALUES ('semillas', 'Autoflorecientes', $1, $2, $3, $4, $5, $6::jsonb, $7, FALSE)
			ON CONFLICT (slug) DO NOTHING
			RETURNING id`,
			bankID, a.brand, a.name, a.slug, img, string(galJSON), a.shortDesc,
		).Scan(&pid)

		isNew := true
		if err == sql.ErrNoRows {
			isNew = false
			if err2 := tx.QueryRow(`SELECT id FROM products WHERE slug = $1`, a.slug).Scan(&pid); err2 != nil {
				return err2
			}
		} else if err != nil {
			return fmt.Errorf("insert auto %s: %w", a.slug, err)
		} else {
			added["products"]++
		}

		priceCash := float64(int(a.priceList * 0.8))
		var vid int64
		vErr := tx.QueryRow(`
			INSERT INTO product_variants (product_id, sku, presentation, price_list, price_cash, stock)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (sku) DO NOTHING
			RETURNING id`,
			pid, a.sku, a.pres, a.priceList, priceCash, a.stock,
		).Scan(&vid)
		if vErr == nil {
			added["variants"]++
		} else if vErr != sql.ErrNoRows {
			return fmt.Errorf("insert auto variant %s: %w", a.sku, vErr)
		}

		if isNew {
			tJSON, _ := json.Marshal(a.terpenes)
			fJSON, _ := json.Marshal(a.flavors)
			eJSON, _ := json.Marshal(a.effects)
			cJSON, _ := json.Marshal([]string{"maceta-15l", "sustrato-liviano", "engorde-flora"})
			if _, err := tx.Exec(`
				INSERT INTO seeds_tech_sheets (
					product_id, inase_code, lineage, seed_type, sativa_pct, indica_pct,
					thc_min, thc_max, cbd_pct, flowering_weeks, harvest_outdoor_sh,
					yield_indoor, yield_outdoor, height_indoor, height_outdoor,
					terpenes, flavors, effects, grow_difficulty, recommended_pot_l, cross_sell_tags
				) VALUES ($1, $2, $3, 'autofloreciente', $4, $5, $6, $7, 0.2, $8, 'Todo el año (Auto)', $9, '90 - 180 g/planta', '0.70 - 1.10 m', '0.85 - 1.30 m', $10::jsonb, $11::jsonb, $12::jsonb, 'facil', 11, $13::jsonb)
				ON CONFLICT (product_id) DO NOTHING`,
				pid, "INASE-AUTO-"+a.sku, a.lineage, a.sativa, a.indica, a.thcMin, a.thcMax,
				a.flower, a.yieldIn, string(tJSON), string(fJSON), string(eJSON), string(cJSON),
			); err != nil {
				return fmt.Errorf("insert auto tech sheet %s: %w", a.slug, err)
			}
		}
	}
	return nil
}
