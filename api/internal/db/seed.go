package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

func (s *Store) SeedIfEmpty() error {
	var count int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM banks`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	_, err := s.SeedArgentinaCatalog()
	return err
}

// SeedArgentinaCatalog idempotently inserts real Argentine & imported seed banks,
// genetics with INASE codes & ARS prices, growshop supplies, and sample orders.
// Existing rows (matched by slug/sku) are preserved.
func (s *Store) SeedArgentinaCatalog() (map[string]int, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	added := map[string]int{"banks": 0, "products": 0, "variants": 0}

	type seedBank struct {
		name, slug, origin, country, tagline, desc string
		inase                                      bool
	}
	banks := []seedBank{
		{"El Riqui Genetics", "el-riqui-genetics", "nacional", "Argentina", "Auto & Fotoperiódicas · Argentina", "Banco argentino pionero en genéticas accesibles y estabilizadas con trazabilidad oficial INASE y excelente respuesta en indoor y exterior.", true},
		{"Silver River Seeds", "silver-river-seeds", "nacional", "Argentina", "Selección INASE · Río de la Plata", "Criadero nacional con selecciones élite del Río de la Plata, alto perfil terpénico y germinación garantizada.", true},
		{"Sweed Lab", "sweed-lab", "nacional", "Argentina", "Laboratorio Genético · Buenos Aires", "Laboratorio botánico bonaerense enfocado en cruces norteamericanos modernos, estabilidad fenotípica y alto contenido de resina.", true},
		{"Kame Seeds", "kame-seeds", "nacional", "Argentina", "Edición Limitada · Feminizadas", "Lotes pequeños de cruces californianos seleccionados bajo condiciones controladas en Argentina.", true},
		{"Yerutí Seeds", "yeruti-seeds", "nacional", "Argentina", "Litoral Argentino · Alto Rendimiento", "Genéticas seleccionadas para tolerar alta humedad y calor, ideales para exterior subtropical e indoor exigente.", true},
		{"Anfibio Cultivares", "anfibio-cultivares", "nacional", "Argentina", "Cepa Patagónica · Exterior & Indoor", "Cultivares resistentes seleccionados en la Patagonia argentina con floración rápida y vigor híbrido.", true},
		{"La Maga", "la-maga", "nacional", "Argentina", "Terpenos Cítricos · Certificación INASE", "Criadero artesanal registrado en INASE con énfasis en perfiles aromáticos cítricos, dulces y florales.", true},
		{"Pachamama", "pachamama", "nacional", "Argentina", "Orgánico & CBD Balanceado", "Especialistas en genéticas ricas en CBD y líneas terapéuticas equilibradas aptas para cultivo orgánico.", true},
		{"BSF Seeds", "bsf-seeds", "importado", "España / EE.UU.", "Bigger, Stronger, Faster", "Bigger, Stronger, Faster. Banco internacional especializado en cruces californianos y europeos de alta producción de resina, estabilidad genética y germinación certificada en Argentina.", true},
		{"Dutch Passion", "dutch-passion", "importado", "Países Bajos", "Clásicos Holandeses desde 1987", "Referente europeo en semillas feminizadas y autoflorecientes de alto rendimiento con casi cuatro décadas de investigación genética.", true},
		{"Sweet Seeds", "sweet-seeds", "importado", "España", "F1 Fast Version & Red Family", "Banco español reconocido mundialmente por sus líneas F1 Fast Version de floración ultrarrápida y la exclusiva Red Family.", true},
		{"Fast Buds", "fast-buds", "importado", "EE.UU.", "Especialistas en Autoflorecientes", "Genética californiana autofloreciente de ciclo rápido con niveles de THC superiores al 25% y producción comercial.", true},
	}

	bankIDs := map[string]int64{}
	for _, b := range banks {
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
				return nil, err2
			}
		} else if err != nil {
			return nil, fmt.Errorf("insert bank %s: %w", b.slug, err)
		} else {
			added["banks"]++
		}
		bankIDs[b.slug] = id
	}

	type seedVariant struct {
		sku, pres       string
		priceList, cash float64
		stock           int
	}
	type seedProduct struct {
		category, subcategory, bankSlug, brand, name, slug, img, shortDesc string
		gallery                                                            []string
		featured                                                           bool
		variants                                                           []seedVariant
		inaseCode, lineage, seedType, flower, harvest, yIn, yOut, hIn, hOut, diff string
		sativa, indica, potL                                                      int
		thcMin, thcMax, cbd                                                       float64
		terpenes, flavors, crossTags                                              []string
		effects                                                                   map[string]int
		stage, comp                                                               string
		organic                                                                   bool
		specs                                                                     map[string]string
	}

	imgBud1 := "https://images.unsplash.com/photo-1603909223429-69bb7101f420?auto=format&fit=crop&w=900&q=80"
	imgBud2 := "https://images.unsplash.com/photo-1536819114556-1e10f967fb61?auto=format&fit=crop&w=900&q=80"
	imgBud3 := "https://images.unsplash.com/photo-1589140915708-20ff586fe767?auto=format&fit=crop&w=900&q=80"
	imgBud4 := "https://images.unsplash.com/photo-1616690002178-84539d425c6b?auto=format&fit=crop&w=900&q=80"
	imgLab := "https://images.unsplash.com/photo-1530836369250-ef72a3f5cda8?auto=format&fit=crop&w=900&q=80"
	imgSoil := "https://images.unsplash.com/photo-1416879595882-3373a0480b5b?auto=format&fit=crop&w=900&q=80"
	imgFert := "https://images.unsplash.com/photo-1585320806297-9794b3e4eeae?auto=format&fit=crop&w=900&q=80"
	imgPot := "https://images.unsplash.com/photo-1459411552884-841db9b3cc2a?auto=format&fit=crop&w=900&q=80"
	imgLED := "https://images.unsplash.com/photo-1558618666-fcd25c85cd64?auto=format&fit=crop&w=900&q=80"

	products := []seedProduct{
		// ===== BSF SEEDS =====
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "bsf-seeds", brand: "BSF Seeds",
			name: "Gorilla Glue #4", slug: "gorilla-glue-4", img: imgBud1,
			gallery:   []string{imgBud1, imgLab, imgBud2},
			shortDesc: "Híbrido californiano de resina extrema, potencia de hasta 27% THC y perfil aromático diésel-chocolate.",
			featured:  true,
			variants: []seedVariant{
				{"BSF-GG4-X2", "Blíster x2", 34800, 27840, 14},
				{"BSF-GG4-X4", "Blíster x4", 63200, 50560, 8},
				{"BSF-GG4-X7", "Blíster x7", 98500, 78800, 5},
				{"BSF-GG4-X12", "Blíster x12", 154000, 123200, 3},
			},
			inaseCode: "INASE-REG-2026-GG4", lineage: "Chem's Sister x Sour Dubb x Chocolate Diesel",
			seedType: "fotoperiodica", sativa: 70, indica: 30, thcMin: 24.0, thcMax: 27.0, cbd: 0.1,
			flower: "9 - 10 semanas", harvest: "Principios de Abril",
			yIn: "500 - 600 g/m²", yOut: "1000 - 1200 g/planta", hIn: "1.00 - 1.30 m", hOut: "2.00 - 2.50 m",
			terpenes: []string{"Cariofileno", "Mirceno", "Limoneno"},
			flavors:  []string{"Diésel", "Tierra", "Chocolate", "Pino"},
			effects:  map[string]int{"Euforia": 90, "Relajación": 85, "Creatividad": 70},
			diff:     "media", potL: 15, crossTags: []string{"maceta-15l", "sustrato-liviano", "engorde-flora"},
		},
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "bsf-seeds", brand: "BSF Seeds",
			name: "Moby-D", slug: "moby-d", img: imgBud2,
			gallery:   []string{imgBud2, imgLab},
			shortDesc: "Producción descomunal y vigor híbrido sativa con aromas a madera de pino, incienso y limón.",
			featured:  true,
			variants: []seedVariant{
				{"BSF-MBD-X2", "Blíster x2", 31200, 24960, 10},
				{"BSF-MBD-X4", "Blíster x4", 53700, 42960, 12},
				{"BSF-MBD-X7", "Blíster x7", 86500, 69200, 4},
			},
			inaseCode: "INASE-REG-2026-MBD", lineage: "Jack Herer x White Widow",
			seedType: "fotoperiodica", sativa: 80, indica: 20, thcMin: 20.0, thcMax: 22.0, cbd: 0.2,
			flower: "9 - 10 semanas", harvest: "Mediados de Abril",
			yIn: "600 g/m²", yOut: "1000 - 1200 g/planta", hIn: "1.10 - 1.40 m", hOut: "2.20 - 2.80 m",
			terpenes: []string{"Terpinoleno", "Pineno", "Limoneno"},
			flavors:  []string{"Pino", "Cítrico", "Incienso", "Madera"},
			effects:  map[string]int{"Energía": 92, "Creatividad": 88, "Euforia": 80},
			diff:     "facil", potL: 15, crossTags: []string{"maceta-15l", "sustrato-liviano"},
		},
		{
			category: "semillas", subcategory: "Fast Version", bankSlug: "bsf-seeds", brand: "BSF Seeds",
			name: "OG Kush Faster", slug: "og-kush-bsf", img: imgBud3,
			gallery:   []string{imgBud3, imgLab},
			shortDesc: "Versión rápida del clásico californiano. Flores compactas en apenas 7 a 8 semanas de floración.",
			featured:  false,
			variants: []seedVariant{
				{"BSF-OGK-X2", "Blíster x2", 28900, 23120, 15},
				{"BSF-OGK-X4", "Blíster x4", 49900, 39920, 9},
				{"BSF-OGK-X7", "Blíster x7", 79800, 63840, 3},
			},
			inaseCode: "INASE-REG-2026-OGK", lineage: "Chemdawg x Lemon Thai x Pakistani Kush",
			seedType: "fast", sativa: 25, indica: 75, thcMin: 22.0, thcMax: 24.0, cbd: 0.1,
			flower: "7 - 8 semanas", harvest: "Mediados de Marzo",
			yIn: "450 - 550 g/m²", yOut: "700 - 900 g/planta", hIn: "0.90 - 1.20 m", hOut: "1.80 - 2.10 m",
			terpenes: []string{"Limoneno", "Mirceno", "Cariofileno"},
			flavors:  []string{"Limón", "Combustible", "Tierra", "Especias"},
			effects:  map[string]int{"Relajación": 90, "Bienestar": 85, "Euforia": 65},
			diff:     "facil", potL: 11, crossTags: []string{"maceta-15l", "engorde-flora"},
		},
		{
			category: "semillas", subcategory: "Autoflorecientes", bankSlug: "bsf-seeds", brand: "BSF Seeds",
			name: "Super Lemon Haze Auto", slug: "super-lemon-haze-auto", img: imgBud4,
			gallery:   []string{imgBud4, imgLab},
			shortDesc: "Autofloreciente cítrica de ciclo completo de 9 semanas, ideal para balcones e indoor compacto.",
			featured:  false,
			variants: []seedVariant{
				{"BSF-SLHA-X2", "Blíster x2", 26800, 21440, 18},
				{"BSF-SLHA-X4", "Blíster x4", 47200, 37760, 11},
				{"BSF-SLHA-X7", "Blíster x7", 74500, 59600, 2},
			},
			inaseCode: "INASE-REG-2026-SLHA", lineage: "Super Lemon Haze x Ruderalis Selecta",
			seedType: "autofloreciente", sativa: 75, indica: 25, thcMin: 19.0, thcMax: 21.0, cbd: 0.2,
			flower: "9 semanas ciclo completo", harvest: "Todo el año (Auto)",
			yIn: "500 g/m²", yOut: "120 - 180 g/planta", hIn: "0.75 - 1.00 m", hOut: "0.90 - 1.20 m",
			terpenes: []string{"Limoneno", "Terpinoleno", "Ocimeno"},
			flavors:  []string{"Limón", "Pomelo", "Dulce", "Haze"},
			effects:  map[string]int{"Energía": 88, "Enfoque": 80, "Euforia": 85},
			diff:     "facil", potL: 11, crossTags: []string{"sustrato-liviano", "engorde-flora"},
		},
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "bsf-seeds", brand: "BSF Seeds",
			name: "Double Cookies", slug: "double-cookies", img: imgBud1,
			gallery:   []string{imgBud1, imgBud3},
			shortDesc: "Cruce élite Do-Si-Dos x Girl Scout Cookies Forum Cut con aromas a galleta dulce y menta fresca.",
			featured:  false,
			variants: []seedVariant{
				{"BSF-DCK-X2", "Blíster x2", 33500, 26800, 9},
				{"BSF-DCK-X4", "Blíster x4", 58900, 47120, 6},
			},
			inaseCode: "INASE-REG-2026-DCK", lineage: "Do-Si-Dos x Girl Scout Cookies",
			seedType: "fotoperiodica", sativa: 30, indica: 70, thcMin: 23.0, thcMax: 25.0, cbd: 0.1,
			flower: "8 - 9 semanas", harvest: "Fines de Marzo",
			yIn: "450 - 500 g/m²", yOut: "600 - 800 g/planta", hIn: "0.90 - 1.15 m", hOut: "1.70 - 2.00 m",
			terpenes: []string{"Cariofileno", "Limoneno", "Linalool"},
			flavors:  []string{"Galleta", "Menta", "Pino", "Dulce"},
			effects:  map[string]int{"Relajación": 89, "Euforia": 82, "Creatividad": 70},
			diff:     "media", potL: 15, crossTags: []string{"maceta-15l", "engorde-flora"},
		},
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "bsf-seeds", brand: "BSF Seeds",
			name: "Lebron Haze", slug: "lebron-haze-bsf", img: imgBud2,
			gallery:   []string{imgBud2, imgBud4},
			shortDesc: "Sativa rápida de 7 a 8 semanas de floración con perfil cítrico-inciensado y efecto eufórico.",
			featured:  false,
			variants: []seedVariant{
				{"BSF-LBH-X2", "Blíster x2", 32900, 26320, 12},
				{"BSF-LBH-X4", "Blíster x4", 57500, 46000, 8},
			},
			inaseCode: "INASE-REG-2026-LBH", lineage: "Elite Haze x Lemon Thai",
			seedType: "fotoperiodica", sativa: 85, indica: 15, thcMin: 21.0, thcMax: 24.0, cbd: 0.1,
			flower: "7 - 8 semanas", harvest: "Fines de Marzo",
			yIn: "500 - 650 g/m²", yOut: "700 - 1200 g/planta", hIn: "1.10 - 1.40 m", hOut: "2.10 - 2.60 m",
			terpenes: []string{"Terpinoleno", "Limoneno", "Pineno"},
			flavors:  []string{"Limón", "Incienso", "Cedro"},
			effects:  map[string]int{"Energía": 95, "Euforia": 90, "Creatividad": 86},
			diff:     "facil", potL: 15, crossTags: []string{"maceta-15l", "sustrato-liviano"},
		},
		// ===== DUTCH PASSION =====
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "dutch-passion", brand: "Dutch Passion",
			name: "Orange Bud", slug: "orange-bud-dp", img: imgBud4,
			gallery:   []string{imgBud4, imgLab},
			shortDesc: "Clásico 100% Skunk holandés de los años 80 con pistilos naranja intenso y aroma a mandarina dulce.",
			featured:  false,
			variants: []seedVariant{
				{"DP-OB-X3", "Blíster x3", 48500, 38800, 11},
				{"DP-OB-X5", "Blíster x5", 74000, 59200, 5},
			},
			inaseCode: "INASE-IMP-DP-01", lineage: "Selección Skunk Original (1980s)",
			seedType: "fotoperiodica", sativa: 80, indica: 20, thcMin: 18.0, thcMax: 21.0, cbd: 0.3,
			flower: "7 - 8 semanas", harvest: "Fines de Marzo",
			yIn: "450 - 500 g/m²", yOut: "700 - 900 g/planta", hIn: "0.95 - 1.25 m", hOut: "1.80 - 2.20 m",
			terpenes: []string{"Limoneno", "Mirceno", "Cariofileno"},
			flavors:  []string{"Naranja", "Mandarina", "Skunk", "Dulce"},
			effects:  map[string]int{"Energía": 86, "Alegría": 91, "Creatividad": 78},
			diff:     "facil", potL: 15, crossTags: []string{"sustrato-liviano", "maceta-15l"},
		},
		{
			category: "semillas", subcategory: "Autoflorecientes", bankSlug: "dutch-passion", brand: "Dutch Passion",
			name: "Auto Mazar", slug: "auto-mazar-dp", img: imgBud3,
			gallery:   []string{imgBud3, imgLab},
			shortDesc: "Autofloreciente afgana ultra resistente de estructura compacta y cosechas generosas en 10 semanas.",
			featured:  false,
			variants: []seedVariant{
				{"DP-AMZ-X3", "Blíster x3", 49500, 39600, 9},
				{"DP-AMZ-X7", "Blíster x7", 94000, 75200, 3},
			},
			inaseCode: "INASE-IMP-DP-14", lineage: "Mazar x Ruderalis Índica",
			seedType: "autofloreciente", sativa: 15, indica: 85, thcMin: 18.0, thcMax: 20.0, cbd: 0.4,
			flower: "10 semanas ciclo completo", harvest: "Todo el año (Auto)",
			yIn: "450 - 550 g/m²", yOut: "120 - 200 g/planta", hIn: "0.70 - 0.90 m", hOut: "0.80 - 1.10 m",
			terpenes: []string{"Mirceno", "Cariofileno", "Pineno"},
			flavors:  []string{"Tierra", "Pino", "Especias", "Hachís"},
			effects:  map[string]int{"Relajación": 93, "Descanso": 88, "Calma": 85},
			diff:     "facil", potL: 15, crossTags: []string{"maceta-15l", "sustrato-liviano"},
		},
		// ===== SWEET SEEDS =====
		{
			category: "semillas", subcategory: "Fast Version", bankSlug: "sweet-seeds", brand: "Sweet Seeds",
			name: "Green Poison F1 Fast Version", slug: "green-poison-f1-fast", img: imgBud2,
			gallery:   []string{imgBud2, imgBud1},
			shortDesc: "Floración ultrarrápida de solo 6 semanas. Ideal para evitar lluvias de otoño en exterior argentino.",
			featured:  false,
			variants: []seedVariant{
				{"SWS-GPF-X3", "Blíster x3", 46000, 36800, 13},
				{"SWS-GPF-X5", "Blíster x5", 69500, 55600, 4},
			},
			inaseCode: "INASE-IMP-SWS-41", lineage: "Green Poison x Green Poison Auto",
			seedType: "fast", sativa: 30, indica: 70, thcMin: 18.0, thcMax: 20.0, cbd: 0.9,
			flower: "6 semanas", harvest: "Principios de Marzo",
			yIn: "500 - 600 g/m²", yOut: "500 - 700 g/planta", hIn: "0.85 - 1.15 m", hOut: "1.70 - 2.10 m",
			terpenes: []string{"Mirceno", "Cariofileno", "Pineno"},
			flavors:  []string{"Frutal", "Dulce", "Floral", "Rúcula"},
			effects:  map[string]int{"Relajación": 85, "Bienestar": 88, "Creatividad": 68},
			diff:     "facil", potL: 15, crossTags: []string{"maceta-15l", "engorde-flora"},
		},
		{
			category: "semillas", subcategory: "Autoflorecientes", bankSlug: "sweet-seeds", brand: "Sweet Seeds",
			name: "Red Poison Auto", slug: "red-poison-auto", img: imgBud1,
			gallery:   []string{imgBud1, imgBud4},
			shortDesc: "Red Family: 80% de fenotipos con flores púrpura oscuro y aroma dulce a frutos rojos y Skunk.",
			featured:  false,
			variants: []seedVariant{
				{"SWS-RPA-X3", "Blíster x3", 47500, 38000, 10},
				{"SWS-RPA-X5", "Blíster x5", 72000, 57600, 4},
			},
			inaseCode: "INASE-IMP-SWS-39", lineage: "Green Poison x Hindu Kush Purple",
			seedType: "autofloreciente", sativa: 20, indica: 80, thcMin: 17.0, thcMax: 19.5, cbd: 0.8,
			flower: "8 semanas ciclo completo", harvest: "Todo el año (Auto)",
			yIn: "400 - 550 g/m²", yOut: "60 - 175 g/planta", hIn: "0.60 - 1.00 m", hOut: "0.80 - 1.20 m",
			terpenes: []string{"Mirceno", "Linalool", "Cariofileno"},
			flavors:  []string{"Frutos Rojos", "Dulce", "Skunk"},
			effects:  map[string]int{"Relajación": 86, "Alegría": 80, "Creatividad": 72},
			diff:     "facil", potL: 11, crossTags: []string{"maceta-15l", "sustrato-liviano"},
		},
		// ===== FAST BUDS =====
		{
			category: "semillas", subcategory: "Autoflorecientes", bankSlug: "fast-buds", brand: "Fast Buds",
			name: "Gorilla Cookies Auto", slug: "gorilla-cookies-auto", img: imgBud3,
			gallery:   []string{imgBud3, imgBud1},
			shortDesc: "Una de las autoflorecientes más potentes del mercado (28.5% THC) con ciclo completo de 10 semanas.",
			featured:  false,
			variants: []seedVariant{
				{"FB-GCA-X3", "Blíster x3", 52000, 41600, 10},
				{"FB-GCA-X5", "Blíster x5", 79000, 63200, 4},
			},
			inaseCode: "INASE-IMP-FB-88", lineage: "Gorilla Glue #4 x Girl Scout Cookies Auto",
			seedType: "autofloreciente", sativa: 45, indica: 55, thcMin: 26.0, thcMax: 28.5, cbd: 0.1,
			flower: "10 semanas ciclo completo", harvest: "Todo el año (Auto)",
			yIn: "550 - 650 g/m²", yOut: "150 - 300 g/planta", hIn: "0.90 - 1.20 m", hOut: "1.00 - 1.50 m",
			terpenes: []string{"Cariofileno", "Limoneno", "Mirceno"},
			flavors:  []string{"Galleta", "Kush", "Diésel", "Limón"},
			effects:  map[string]int{"Euforia": 94, "Relajación": 88, "Creatividad": 76},
			diff:     "facil", potL: 15, crossTags: []string{"maceta-15l", "sustrato-liviano", "engorde-flora"},
		},
		{
			category: "semillas", subcategory: "Autoflorecientes", bankSlug: "fast-buds", brand: "Fast Buds",
			name: "Purple Lemonade Auto", slug: "purple-lemonade-auto", img: imgBud4,
			gallery:   []string{imgBud4, imgBud1},
			shortDesc: "Cogollos violeta intenso con sabor a limonada dulce y acidez cítrica en 9 a 10 semanas.",
			featured:  false,
			variants: []seedVariant{
				{"FB-PLA-X3", "Blíster x3", 51000, 40800, 12},
				{"FB-PLA-X5", "Blíster x5", 77500, 62000, 5},
			},
			inaseCode: "INASE-IMP-FB-92", lineage: "Purple Cali x Citrus Auto",
			seedType: "autofloreciente", sativa: 30, indica: 70, thcMin: 22.0, thcMax: 25.5, cbd: 0.1,
			flower: "9 - 10 semanas ciclo completo", harvest: "Todo el año (Auto)",
			yIn: "450 - 550 g/m²", yOut: "100 - 250 g/planta", hIn: "0.80 - 1.15 m", hOut: "0.90 - 1.30 m",
			terpenes: []string{"Limoneno", "Mirceno", "Cariofileno"},
			flavors:  []string{"Limonada", "Dulce", "Cítrico", "Bayas"},
			effects:  map[string]int{"Alegría": 90, "Relajación": 82, "Euforia": 85},
			diff:     "facil", potL: 11, crossTags: []string{"sustrato-liviano", "engorde-flora"},
		},
		// ===== EL RIQUI GENETICS (NACIONAL) =====
		{
			category: "semillas", subcategory: "Autoflorecientes", bankSlug: "el-riqui-genetics", brand: "El Riqui Genetics",
			name: "La Dotora OG", slug: "la-dotora-og", img: imgBud3,
			gallery:   []string{imgBud3, imgBud1},
			shortDesc: "Autofloreciente nacional registrada en INASE. Robusta, rápida y con notas terrosas y pino fresco.",
			featured:  true,
			variants: []seedVariant{
				{"RIQ-DOT-X4", "Blíster x4", 30500, 24400, 22},
				{"RIQ-DOT-X7", "Blíster x7", 48900, 39120, 10},
			},
			inaseCode: "INASE-ARG-4412", lineage: "OG Kush x Ruderalis Argentina",
			seedType: "autofloreciente", sativa: 30, indica: 70, thcMin: 19.0, thcMax: 21.0, cbd: 0.3,
			flower: "8 semanas ciclo completo", harvest: "Todo el año (Auto)",
			yIn: "420 - 480 g/m²", yOut: "90 - 150 g/planta", hIn: "0.70 - 0.95 m", hOut: "0.85 - 1.15 m",
			terpenes: []string{"Mirceno", "Cariofileno", "Humuleno"},
			flavors:  []string{"Tierra", "Pino", "Cítrico"},
			effects:  map[string]int{"Relajación": 88, "Descanso": 82, "Euforia": 60},
			diff:     "facil", potL: 11, crossTags: []string{"maceta-15l", "sustrato-liviano"},
		},
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "el-riqui-genetics", brand: "El Riqui Genetics",
			name: "Tutankhamon Nacional", slug: "tutankhamon-el-riqui", img: imgBud2,
			gallery:   []string{imgBud2, imgLab},
			shortDesc: "Selección nacional AK-47 de gran vigor vegetativo, ideal para principiantes en indoor o exterior.",
			featured:  false,
			variants: []seedVariant{
				{"RIQ-TUT-X4", "Blíster x4", 29800, 23840, 19},
				{"RIQ-TUT-X7", "Blíster x7", 47500, 38000, 8},
			},
			inaseCode: "INASE-ARG-4419", lineage: "AK-47 Selección F3",
			seedType: "fotoperiodica", sativa: 60, indica: 40, thcMin: 20.0, thcMax: 23.0, cbd: 0.2,
			flower: "8 - 9 semanas", harvest: "Principios de Abril",
			yIn: "480 - 540 g/m²", yOut: "700 - 950 g/planta", hIn: "0.95 - 1.25 m", hOut: "1.90 - 2.30 m",
			terpenes: []string{"Mirceno", "Pineno", "Cariofileno"},
			flavors:  []string{"Frutal", "Skunk", "Madera"},
			effects:  map[string]int{"Euforia": 85, "Energía": 82, "Relajación": 70},
			diff:     "facil", potL: 15, crossTags: []string{"sustrato-liviano", "maceta-15l"},
		},
		{
			category: "semillas", subcategory: "Autoflorecientes", bankSlug: "el-riqui-genetics", brand: "El Riqui Genetics",
			name: "Acab 1312 Auto", slug: "acab-1312-auto", img: imgBud1,
			gallery:   []string{imgBud1, imgLab},
			shortDesc: "Autofloreciente nacional de ciclo veloz (65 días) con aromas cítricos dulces y excelente precio ARS.",
			featured:  false,
			variants: []seedVariant{
				{"RIQ-ACB-X4", "Blíster x4", 28500, 22800, 26},
				{"RIQ-ACB-X7", "Blíster x7", 45900, 36720, 11},
			},
			inaseCode: "INASE-ARG-4425", lineage: "Moby Dick x Critical Auto",
			seedType: "autofloreciente", sativa: 60, indica: 40, thcMin: 18.0, thcMax: 20.5, cbd: 0.2,
			flower: "9 semanas ciclo completo", harvest: "Todo el año (Auto)",
			yIn: "430 - 500 g/m²", yOut: "80 - 140 g/planta", hIn: "0.75 - 1.00 m", hOut: "0.90 - 1.20 m",
			terpenes: []string{"Limoneno", "Pineno", "Mirceno"},
			flavors:  []string{"Cítrico", "Pino", "Dulce"},
			effects:  map[string]int{"Energía": 84, "Alegría": 86, "Creatividad": 78},
			diff:     "facil", potL: 11, crossTags: []string{"maceta-15l", "sustrato-liviano"},
		},
		// ===== SILVER RIVER SEEDS =====
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "silver-river-seeds", brand: "Silver River Seeds",
			name: "Super Lemon Haze", slug: "super-lemon-haze-srs", img: imgBud4,
			gallery:   []string{imgBud4, imgBud2},
			shortDesc: "Selección nacional INASE del clásico Haze cítrico. Alta producción de tricomas y aroma penetrante.",
			featured:  true,
			variants: []seedVariant{
				{"SRS-SLH-X4", "Blíster x4", 39000, 31200, 16},
				{"SRS-SLH-X7", "Blíster x7", 62500, 50000, 6},
			},
			inaseCode: "INASE-ARG-7789", lineage: "Lemon Skunk x Super Silver Haze",
			seedType: "fotoperiodica", sativa: 80, indica: 20, thcMin: 21.0, thcMax: 23.0, cbd: 0.2,
			flower: "9 semanas", harvest: "Mediados de Abril",
			yIn: "500 - 580 g/m²", yOut: "800 - 1000 g/planta", hIn: "1.05 - 1.35 m", hOut: "2.00 - 2.40 m",
			terpenes: []string{"Limoneno", "Terpinoleno", "Cariofileno"},
			flavors:  []string{"Limón", "Caramelo", "Incienso"},
			effects:  map[string]int{"Euforia": 90, "Creatividad": 86, "Energía": 88},
			diff:     "media", potL: 15, crossTags: []string{"maceta-15l", "engorde-flora"},
		},
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "silver-river-seeds", brand: "Silver River Seeds",
			name: "Destroyer Río de la Plata", slug: "destroyer-srs", img: imgBud2,
			gallery:   []string{imgBud2, imgLab},
			shortDesc: "Sativa pura de colección argentina, efecto cerebral limpio y notas de lavanda y mango maduro.",
			featured:  false,
			variants: []seedVariant{
				{"SRS-DST-X4", "Blíster x4", 41500, 33200, 10},
				{"SRS-DST-X7", "Blíster x7", 66000, 52800, 4},
			},
			inaseCode: "INASE-ARG-7794", lineage: "Meao Thai x México/Colombia",
			seedType: "fotoperiodica", sativa: 95, indica: 5, thcMin: 20.0, thcMax: 22.5, cbd: 0.1,
			flower: "10 - 11 semanas", harvest: "Fines de Abril",
			yIn: "450 - 520 g/m²", yOut: "900 - 1200 g/planta", hIn: "1.20 - 1.50 m", hOut: "2.30 - 3.00 m",
			terpenes: []string{"Terpinoleno", "Linalool", "Ocimeno"},
			flavors:  []string{"Lavanda", "Mango", "Floral", "Incienso"},
			effects:  map[string]int{"Energía": 95, "Creatividad": 92, "Claridad": 89},
			diff:     "avanzada", potL: 20, crossTags: []string{"maceta-15l", "sustrato-liviano"},
		},
		// ===== SWEED LAB =====
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "sweed-lab", brand: "Sweed Lab",
			name: "Tropicanna Cookies", slug: "tropicanna-cookies", img: imgBud1,
			gallery:   []string{imgBud1, imgBud4},
			shortDesc: "Fenotipo violeta de laboratorio bonaerense con perfil de naranja dulce y galleta recién horneada.",
			featured:  false,
			variants: []seedVariant{
				{"SWL-TRC-X4", "Blíster x4", 44000, 35200, 7},
				{"SWL-TRC-X7", "Blíster x7", 69900, 55920, 2},
			},
			inaseCode: "INASE-ARG-5120", lineage: "Girl Scout Cookies x Tangie",
			seedType: "fotoperiodica", sativa: 65, indica: 35, thcMin: 23.0, thcMax: 26.0, cbd: 0.1,
			flower: "8 - 9 semanas", harvest: "Principios de Abril",
			yIn: "480 - 550 g/m²", yOut: "750 - 950 g/planta", hIn: "1.00 - 1.25 m", hOut: "1.90 - 2.20 m",
			terpenes: []string{"Limoneno", "Cariofileno", "Valenceno"},
			flavors:  []string{"Naranja", "Galleta", "Frutos Rojos"},
			effects:  map[string]int{"Euforia": 91, "Creatividad": 85, "Bienestar": 82},
			diff:     "media", potL: 15, crossTags: []string{"maceta-15l", "engorde-flora"},
		},
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "sweed-lab", brand: "Sweed Lab",
			name: "Runtz Muffin", slug: "runtz-muffin-sweed", img: imgBud3,
			gallery:   []string{imgBud3, imgBud4},
			shortDesc: "Híbrido gourmet de caramelo frutal, crema de naranja y hasta 27% de THC seleccionado en Buenos Aires.",
			featured:  false,
			variants: []seedVariant{
				{"SWL-RZM-X4", "Blíster x4", 46500, 37200, 9},
				{"SWL-RZM-X7", "Blíster x7", 74000, 59200, 3},
			},
			inaseCode: "INASE-ARG-5133", lineage: "Zkittlez x Gelato #33 x Orange Punch",
			seedType: "fotoperiodica", sativa: 30, indica: 70, thcMin: 25.0, thcMax: 27.5, cbd: 0.1,
			flower: "8 - 9 semanas", harvest: "Fines de Marzo",
			yIn: "500 - 580 g/m²", yOut: "800 - 1000 g/planta", hIn: "0.95 - 1.20 m", hOut: "1.80 - 2.10 m",
			terpenes: []string{"Cariofileno", "Limoneno", "Linalool"},
			flavors:  []string{"Caramelo", "Crema", "Naranja", "Lavanda"},
			effects:  map[string]int{"Euforia": 92, "Relajación": 88, "Bienestar": 90},
			diff:     "media", potL: 15, crossTags: []string{"maceta-15l", "engorde-flora"},
		},
		// ===== KAME, YERUTÍ, ANFIBIO, LA MAGA, PACHAMAMA =====
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "kame-seeds", brand: "Kame Seeds",
			name: "Gelato 41", slug: "gelato-41-kame", img: imgBud3,
			gallery:   []string{imgBud3, imgLab},
			shortDesc: "Edición limitada con cogollos densos bañados en resina y perfil cremoso a vainilla y frutos del bosque.",
			featured:  false,
			variants: []seedVariant{
				{"KAM-G41-X4", "Blíster x4", 45500, 36400, 8},
				{"KAM-G41-X7", "Blíster x7", 72000, 57600, 3},
			},
			inaseCode: "INASE-ARG-6041", lineage: "Sunset Sherbet x Thin Mint GSC",
			seedType: "fotoperiodica", sativa: 45, indica: 55, thcMin: 24.0, thcMax: 26.5, cbd: 0.1,
			flower: "8 - 9 semanas", harvest: "Fines de Marzo",
			yIn: "450 - 520 g/m²", yOut: "650 - 850 g/planta", hIn: "0.95 - 1.20 m", hOut: "1.75 - 2.05 m",
			terpenes: []string{"Cariofileno", "Limoneno", "Linalool"},
			flavors:  []string{"Vainilla", "Crema", "Frutos del Bosque", "Lavanda"},
			effects:  map[string]int{"Relajación": 86, "Euforia": 88, "Creatividad": 80},
			diff:     "media", potL: 15, crossTags: []string{"maceta-15l", "engorde-flora"},
		},
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "yeruti-seeds", brand: "Yerutí Seeds",
			name: "Guaraní Kush", slug: "guarani-kush", img: imgBud2,
			gallery:   []string{imgBud2, imgBud3},
			shortDesc: "Genética del Litoral resistente a hongos y altas temperaturas, con aroma terroso y especiado.",
			featured:  false,
			variants: []seedVariant{
				{"YER-GUK-X4", "Blíster x4", 34000, 27200, 15},
				{"YER-GUK-X7", "Blíster x7", 54500, 43600, 6},
			},
			inaseCode: "INASE-ARG-3108", lineage: "Hindu Kush x Sativa Misionera",
			seedType: "fotoperiodica", sativa: 40, indica: 60, thcMin: 19.0, thcMax: 22.0, cbd: 0.4,
			flower: "8 semanas", harvest: "Fines de Marzo",
			yIn: "500 - 560 g/m²", yOut: "850 - 1100 g/planta", hIn: "1.00 - 1.30 m", hOut: "2.10 - 2.60 m",
			terpenes: []string{"Mirceno", "Humuleno", "Pineno"},
			flavors:  []string{"Tierra", "Especias", "Madera", "Herbal"},
			effects:  map[string]int{"Relajación": 89, "Bienestar": 84, "Calma": 86},
			diff:     "facil", potL: 20, crossTags: []string{"sustrato-liviano", "maceta-15l"},
		},
		{
			category: "semillas", subcategory: "Fast Version", bankSlug: "anfibio-cultivares", brand: "Anfibio Cultivares",
			name: "Patagonia Haze Fast", slug: "patagonia-haze-fast", img: imgBud4,
			gallery:   []string{imgBud4, imgLab},
			shortDesc: "Cepa patagónica de floración acelerada resistente al frío nocturno y vientos fuertes en exterior.",
			featured:  false,
			variants: []seedVariant{
				{"ANF-PHF-X4", "Blíster x4", 37500, 30000, 12},
				{"ANF-PHF-X7", "Blíster x7", 59000, 47200, 5},
			},
			inaseCode: "INASE-ARG-8210", lineage: "Amnesia Haze x Early Skunk Patagónica",
			seedType: "fast", sativa: 70, indica: 30, thcMin: 21.0, thcMax: 23.5, cbd: 0.2,
			flower: "7 semanas", harvest: "Mediados de Marzo",
			yIn: "480 - 550 g/m²", yOut: "750 - 950 g/planta", hIn: "0.95 - 1.25 m", hOut: "1.80 - 2.30 m",
			terpenes: []string{"Terpinoleno", "Pineno", "Limoneno"},
			flavors:  []string{"Pino", "Cítrico", "Incienso"},
			effects:  map[string]int{"Energía": 90, "Enfoque": 84, "Euforia": 85},
			diff:     "facil", potL: 15, crossTags: []string{"maceta-15l", "sustrato-liviano"},
		},
		{
			category: "semillas", subcategory: "Feminizadas", bankSlug: "la-maga", brand: "La Maga",
			name: "Mandarina Skunk", slug: "mandarina-skunk", img: imgBud4,
			gallery:   []string{imgBud4, imgBud1},
			shortDesc: "Explosión de terpenos cítricos con registro oficial INASE y estructura ramificada ideal para SCROG.",
			featured:  false,
			variants: []seedVariant{
				{"MAG-MSK-X4", "Blíster x4", 38200, 30560, 11},
				{"MAG-MSK-X7", "Blíster x7", 61000, 48800, 4},
			},
			inaseCode: "INASE-ARG-6890", lineage: "Tangie x Super Skunk",
			seedType: "fotoperiodica", sativa: 65, indica: 35, thcMin: 20.0, thcMax: 22.5, cbd: 0.2,
			flower: "8 - 9 semanas", harvest: "Principios de Abril",
			yIn: "470 - 530 g/m²", yOut: "700 - 900 g/planta", hIn: "1.00 - 1.30 m", hOut: "1.90 - 2.25 m",
			terpenes: []string{"Limoneno", "Valenceno", "Mirceno"},
			flavors:  []string{"Mandarina", "Naranja", "Dulce"},
			effects:  map[string]int{"Alegría": 92, "Creatividad": 85, "Energía": 80},
			diff:     "facil", potL: 15, crossTags: []string{"maceta-15l", "engorde-flora"},
		},
		{
			category: "semillas", subcategory: "CBD", bankSlug: "pachamama", brand: "Pachamama",
			name: "Andes CBD 1:1", slug: "andes-cbd-1-1", img: imgBud2,
			gallery:   []string{imgBud2, imgLab},
			shortDesc: "Ratio equilibrado THC/CBD 1:1 para uso terapéutico suave y cultivo orgánico en exterior o indoor.",
			featured:  false,
			variants: []seedVariant{
				{"PAC-CBD-X4", "Blíster x4", 36500, 29200, 14},
				{"PAC-CBD-X7", "Blíster x7", 58000, 46400, 4},
			},
			inaseCode: "INASE-ARG-9021", lineage: "Cannatonic x Selección Andina",
			seedType: "cbd", sativa: 50, indica: 50, thcMin: 9.0, thcMax: 11.0, cbd: 10.5,
			flower: "8 - 9 semanas", harvest: "Fines de Marzo",
			yIn: "450 - 520 g/m²", yOut: "650 - 800 g/planta", hIn: "0.90 - 1.15 m", hOut: "1.60 - 2.00 m",
			terpenes: []string{"Mirceno", "Pineno", "Linalool"},
			flavors:  []string{"Floral", "Herbal", "Cítrico", "Miel"},
			effects:  map[string]int{"Calma": 94, "Claridad": 88, "Relajación": 80},
			diff:     "facil", potL: 15, crossTags: []string{"sustrato-liviano", "maceta-15l"},
		},
		// ===== SUSTRATOS (ARGENTINA) =====
		{
			category: "sustratos", subcategory: "Turba y Perlita", brand: "Cultivate",
			name: "Sustrato Light Mix 50L", slug: "sustrato-light-mix-50l", img: imgSoil,
			gallery:   []string{imgSoil},
			shortDesc: "Mezcla aireada de turba Sphagnum, perlita volcánica y humus de lombriz con drenaje óptimo.",
			featured:  true,
			variants: []seedVariant{
				{"SUS-LM-25L", "Bolsa 25L", 10900, 8720, 28},
				{"SUS-LM-50L", "Bolsa 50L", 18400, 14720, 19},
				{"SUS-LM-80L", "Bolsa 80L", 27500, 22000, 9},
			},
			stage: "todo_ciclo", comp: "Turba Sphagnum canadiense, perlita agrícola expandida, fibra de coco, humus de lombriz y dolomita",
			organic: true, specs: map[string]string{"pH": "6.0 - 6.3", "EC": "0.9 - 1.1 mS/cm", "Volumen": "50L"},
		},
		{
			category: "sustratos", subcategory: "Completo", brand: "Cultivate",
			name: "Cultivate Complete 50L", slug: "cultivate-complete-50l", img: imgSoil,
			gallery:   []string{imgSoil},
			shortDesc: "Sustrato enriquecido con guano, micorrizas y trichodermas para cubrir las primeras 4 semanas sin fertilizar.",
			featured:  false,
			variants: []seedVariant{
				{"SUS-CC-25L", "Bolsa 25L", 12800, 10240, 20},
				{"SUS-CC-50L", "Bolsa 50L", 21500, 17200, 15},
			},
			stage: "todo_ciclo", comp: "Turba, perlita, fibra de coco, humus, compost orgánico, micorrizas y guano",
			organic: true, specs: map[string]string{"pH": "6.2", "EC": "1.3 mS/cm", "Volumen": "50L"},
		},
		{
			category: "sustratos", subcategory: "Profesional", brand: "Growmix",
			name: "Growmix Multipro 80L", slug: "growmix-multipro-80l", img: imgSoil,
			gallery:   []string{imgSoil},
			shortDesc: "Sustrato profesional liviano a base de turba de musgo Sphagnum de fibras medias, perlita y calcita.",
			featured:  false,
			variants: []seedVariant{
				{"SUS-GM-20L", "Bolsa 20L", 9800, 7840, 22},
				{"SUS-GM-80L", "Bolsa 80L", 29900, 23920, 14},
			},
			stage: "todo_ciclo", comp: "Turba de musgo Sphagnum de fibras medias, compost de corteza, perlita, agente humectante",
			organic: true, specs: map[string]string{"pH": "5.8 - 6.2", "EC": "0.8 mS/cm", "Retención de agua": "60%"},
		},
		{
			category: "sustratos", subcategory: "Turba Alemana", brand: "Klasmann",
			name: "Klasmann TS3 70L", slug: "klasmann-ts3-70l", img: imgSoil,
			gallery:   []string{imgSoil},
			shortDesc: "Turba rubia alemana premium de granulometría fina-media con fertilización base equilibrada.",
			featured:  false,
			variants: []seedVariant{
				{"SUS-KL-70L", "Bolsa 70L", 34500, 27600, 7},
			},
			stage: "todo_ciclo", comp: "100% Turba rubia Sphagnum alemana tamizada + microelementos quelatados",
			organic: false, specs: map[string]string{"pH": "6.0", "Origen": "Alemania", "Volumen": "70L"},
		},
		// ===== FERTILIZANTES (ARGENTINA) =====
		{
			category: "fertilizantes", subcategory: "Floración", brand: "Top Crop",
			name: "Top Bloom Floración 500ml", slug: "fertilizante-floracion-500ml", img: imgFert,
			gallery:   []string{imgFert},
			shortDesc: "Bio-estimulador de floración rico en fósforo, potasio y ácidos húmicos para engorde de flores.",
			featured:  true,
			variants: []seedVariant{
				{"FER-FL-250", "Botella 250 ml", 9200, 7360, 24},
				{"FER-FL-500", "Botella 500 ml", 14900, 11920, 18},
				{"FER-FL-1000", "Botella 1 L", 25400, 20320, 6},
			},
			stage: "floracion", comp: "NPK 4-8-8 + ácidos húmicos y fúlvicos naturales + micronutrientes quelatados",
			organic: true, specs: map[string]string{"NPK": "4-8-8", "Dosis": "2 - 4 ml / L", "Etapa": "Floración"},
		},
		{
			category: "fertilizantes", subcategory: "Vegetativo", brand: "Top Crop",
			name: "Top Veg Crecimiento 500ml", slug: "top-veg-crecimiento-500ml", img: imgFert,
			gallery:   []string{imgFert},
			shortDesc: "Fertilizante líquido completo rico en nitrógeno y aminoácidos para un follaje verde intenso.",
			featured:  false,
			variants: []seedVariant{
				{"FER-VG-250", "Botella 250 ml", 8400, 6720, 15},
				{"FER-VG-500", "Botella 500 ml", 13200, 10560, 12},
			},
			stage: "vegetativo", comp: "NPK 9-4-8 + ácidos húmicos + microelementos",
			organic: true, specs: map[string]string{"NPK": "9-4-8", "Dosis": "2 - 3 ml / L", "Etapa": "Vegetativo"},
		},
		{
			category: "fertilizantes", subcategory: "Enraizamiento", brand: "Top Crop",
			name: "Deeper Underground 250ml", slug: "deeper-underground-250ml", img: imgFert,
			gallery:   []string{imgFert},
			shortDesc: "Estimulador radicular concentrado para trasplantes y primeras semanas de desarrollo.",
			featured:  false,
			variants: []seedVariant{
				{"FER-DU-250", "Botella 250 ml", 11800, 9440, 16},
			},
			stage: "enraizamiento", comp: "Ácidos húmicos y fúlvicos orgánicos + extracto de algas Ascophyllum",
			organic: true, specs: map[string]string{"Dosis": "1 - 2 ml / L", "Etapa": "Enraizamiento", "Apto Orgánico": "Sí"},
		},
		{
			category: "fertilizantes", subcategory: "Resina y Sabor", brand: "Top Crop",
			name: "Top Candy Carbohidratos 250ml", slug: "top-candy-250ml", img: imgFert,
			gallery:   []string{imgFert},
			shortDesc: "Extracto natural de azúcares y carbohidratos que aumenta el peso, densidad y aroma de las flores.",
			featured:  false,
			variants: []seedVariant{
				{"FER-TC-250", "Botella 250 ml", 12400, 9920, 18},
				{"FER-TC-1000", "Botella 1 L", 32900, 26320, 5},
			},
			stage: "floracion", comp: "32.5% azúcares naturales de origen vegetal y extractos botánicos",
			organic: true, specs: map[string]string{"Dosis": "1 - 2 ml / L", "Etapa": "Floración", "Orgánico": "100%"},
		},
		{
			category: "fertilizantes", subcategory: "Floración", brand: "Namaste Nutrientes",
			name: "Namaste Flora Booster 500ml", slug: "namaste-flora-booster-500ml", img: imgFert,
			gallery:   []string{imgFert},
			shortDesc: "Fórmula argentina líder para engorde explosivo en floración con fósforo y potasio de rápida absorción.",
			featured:  false,
			variants: []seedVariant{
				{"FER-NFB-250", "Botella 250 ml", 8200, 6560, 20},
				{"FER-NFB-500", "Botella 500 ml", 13900, 11120, 14},
			},
			stage: "floracion", comp: "Fósforo 12%, Potasio 14% + extracto de algas marinas patagónicas",
			organic: false, specs: map[string]string{"NPK": "0-12-14", "Dosis": "2 ml / L", "Origen": "Argentina"},
		},
		{
			category: "fertilizantes", subcategory: "Vegetativo", brand: "Namaste Nutrientes",
			name: "Namaste Oro Negro 500ml", slug: "namaste-oro-negro-500ml", img: imgFert,
			gallery:   []string{imgFert},
			shortDesc: "Fertilizante base nacional de crecimiento vegetativo enriquecido con melaza y aminoácidos.",
			featured:  false,
			variants: []seedVariant{
				{"FER-NON-500", "Botella 500 ml", 14500, 11600, 16},
			},
			stage: "vegetativo", comp: "Nitrógeno orgánico, ácidos húmicos, melaza deshidratada y microelementos",
			organic: true, specs: map[string]string{"Dosis": "2 - 3 ml / L", "Etapa": "Vegetativo", "Origen": "Argentina"},
		},
		// ===== ACCESORIOS E INDOOR =====
		{
			category: "accesorios", subcategory: "Macetas", brand: "MrSeed Pro",
			name: "Maceta Geotextil 15L", slug: "maceta-geotextil-15l", img: imgPot,
			gallery:   []string{imgPot},
			shortDesc: "Tela geotextil respirable de 300g/m² que promueve autopoda aérea y máxima oxigenación radicular.",
			featured:  true,
			variants: []seedVariant{
				{"ACC-GEO-11L", "Maceta 11L", 5600, 4480, 45},
				{"ACC-GEO-15L", "Maceta 15L", 6800, 5440, 38},
				{"ACC-GEO-20L", "Maceta 20L", 8200, 6560, 20},
			},
			stage: "todo_ciclo", comp: "Geotextil de polipropileno no tejido 300g/m² con manijas reforzadas",
			organic: true, specs: map[string]string{"Volumen": "15 Litros", "Material": "Geotextil 300g", "Reutilizable": "Sí (lavable)"},
		},
		{
			category: "accesorios", subcategory: "Iluminación LED", brand: "Quantum Lab",
			name: "Panel LED Full Spectrum 150W", slug: "panel-led-full-spectrum-150w", img: imgLED,
			gallery:   []string{imgLED},
			shortDesc: "Luminaria Samsung LM301H de alta eficiencia con dimmer integrado para carpas de 80x80 cm.",
			featured:  false,
			variants: []seedVariant{
				{"ACC-LED-150", "150W (80x80)", 189000, 151200, 4},
				{"ACC-LED-240", "240W (100x100)", 278000, 222400, 2},
			},
			stage: "todo_ciclo", comp: "Diodos Samsung LM301H + Osram 660nm Deep Red, driver MeanWell con dimmer",
			organic: false, specs: map[string]string{"Potencia": "150W reales", "Eficiencia": "2.8 µmol/J", "Cobertura": "80x80 cm"},
		},
		{
			category: "accesorios", subcategory: "Carpas Indoor", brand: "ProBox",
			name: "Carpa Indoor 80x80x160 Mylar 600D", slug: "carpa-indoor-80x80", img: imgLED,
			gallery:   []string{imgLED},
			shortDesc: "Armario de cultivo interior con Mylar 600D reflectivo al 97%, estructura metálica y mangas de extracción.",
			featured:  false,
			variants: []seedVariant{
				{"ACC-CRP-80", "80×80×160 cm", 142000, 113600, 6},
				{"ACC-CRP-100", "100×100×200 cm", 185000, 148000, 3},
			},
			stage: "todo_ciclo", comp: "Tela Nylon 600D + Mylar Premium 97% reflectividad + estructura acero epoxi",
			organic: false, specs: map[string]string{"Medidas": "80x80x160 cm", "Reflectividad": "97%", "Carga máx": "28 kg"},
		},
		{
			category: "accesorios", subcategory: "Ventilación", brand: "Hydra Grow",
			name: "Extractor Lineal 4\" 100mm + Filtro Carbón", slug: "kit-extraccion-4-pulgadas", img: imgLED,
			gallery:   []string{imgLED},
			shortDesc: "Turbina silenciosa 100mm con filtro de carbón activado australiano para control total de olores.",
			featured:  false,
			variants: []seedVariant{
				{"ACC-EXT-100", "Solo Extractor 4\"", 32500, 26000, 14},
				{"ACC-KIT-100", "Extractor + Filtro 4\"", 78900, 63120, 7},
			},
			stage: "todo_ciclo", comp: "Extractor axial 100mm 130 m³/h + filtro carbón activado recargable",
			organic: false, specs: map[string]string{"Diámetro": "100 mm (4\")", "Caudal": "130 m³/h", "Ruido": "34 dB"},
		},
		{
			category: "accesorios", subcategory: "Medición", brand: "MrSeed Lab",
			name: "Termohigrómetro Digital con Sonda", slug: "termohigrometro-digital-sonda", img: imgLab,
			gallery:   []string{imgLab},
			shortDesc: "Medidor digital de temperatura y humedad relativa con memoria de máximas/mínimas y sonda externa.",
			featured:  false,
			variants: []seedVariant{
				{"ACC-TH-01", "Unidad + Pilas", 12500, 10000, 25},
			},
			stage: "todo_ciclo", comp: "Sensor digital de alta precisión con cable sonda de 1.5m",
			organic: false, specs: map[string]string{"Rango Temp": "-10°C a 50°C", "Humedad": "10% - 99% HR", "Sonda": "1.5 metros"},
		},
		{
			category: "accesorios", subcategory: "Medición", brand: "MrSeed Lab",
			name: "Medidor de pH Digital + Buffers", slug: "medidor-ph-digital", img: imgLab,
			gallery:   []string{imgLab},
			shortDesc: "Peachímetro digital ATC de precisión 0.01 pH con sobres de calibración 4.01 y 6.86 incluidos.",
			featured:  false,
			variants: []seedVariant{
				{"ACC-PH-01", "Kit pH + Buffers", 16800, 13440, 18},
			},
			stage: "todo_ciclo", comp: "Medidor digital ATC rango 0.00-14.00 pH + 2 sobres calibradores",
			organic: false, specs: map[string]string{"Precisión": "±0.01 pH", "Calibración": "Automática ATC", "Incluye": "Estuche + Buffers"},
		},
	}

	variantIDs := map[string]int64{}
	productIDs := map[string]int64{}

	for _, p := range products {
		var bankID any = nil
		if p.bankSlug != "" {
			if id, ok := bankIDs[p.bankSlug]; ok {
				bankID = id
			}
		}
		galJSON, _ := json.Marshal(p.gallery)
		var pid int64
		err := tx.QueryRow(`
			INSERT INTO products (category, subcategory, bank_id, brand, name, slug, main_image_url, gallery_urls, short_description, is_featured)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9, $10)
			ON CONFLICT (slug) DO NOTHING
			RETURNING id`,
			p.category, p.subcategory, bankID, p.brand, p.name, p.slug, p.img, string(galJSON), p.shortDesc, p.featured,
		).Scan(&pid)
		isNewProduct := true
		if err == sql.ErrNoRows {
			isNewProduct = false
			if err2 := tx.QueryRow(`SELECT id FROM products WHERE slug = $1`, p.slug).Scan(&pid); err2 != nil {
				return nil, err2
			}
		} else if err != nil {
			return nil, fmt.Errorf("insert product %s: %w", p.slug, err)
		} else {
			added["products"]++
		}
		productIDs[p.slug] = pid

		for _, v := range p.variants {
			var vid int64
			err := tx.QueryRow(`
				INSERT INTO product_variants (product_id, sku, presentation, price_list, price_cash, stock)
				VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (sku) DO NOTHING
				RETURNING id`,
				pid, v.sku, v.pres, v.priceList, v.cash, v.stock,
			).Scan(&vid)
			if err == sql.ErrNoRows {
				_ = tx.QueryRow(`SELECT id FROM product_variants WHERE sku = $1`, v.sku).Scan(&vid)
			} else if err != nil {
				return nil, fmt.Errorf("insert variant %s: %w", v.sku, err)
			} else {
				added["variants"]++
			}
			variantIDs[v.sku] = vid
		}

		if isNewProduct {
			if p.category == "semillas" {
				tJSON, _ := json.Marshal(p.terpenes)
				fJSON, _ := json.Marshal(p.flavors)
				eJSON, _ := json.Marshal(p.effects)
				cJSON, _ := json.Marshal(p.crossTags)
				if _, err := tx.Exec(`
					INSERT INTO seeds_tech_sheets (
						product_id, inase_code, lineage, seed_type, sativa_pct, indica_pct,
						thc_min, thc_max, cbd_pct, flowering_weeks, harvest_outdoor_sh,
						yield_indoor, yield_outdoor, height_indoor, height_outdoor,
						terpenes, flavors, effects, grow_difficulty, recommended_pot_l, cross_sell_tags
					) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16::jsonb, $17::jsonb, $18::jsonb, $19, $20, $21::jsonb)
					ON CONFLICT (product_id) DO NOTHING`,
					pid, p.inaseCode, p.lineage, p.seedType, p.sativa, p.indica,
					p.thcMin, p.thcMax, p.cbd, p.flower, p.harvest,
					p.yIn, p.yOut, p.hIn, p.hOut,
					string(tJSON), string(fJSON), string(eJSON), p.diff, p.potL, string(cJSON),
				); err != nil {
					return nil, fmt.Errorf("insert seed tech sheet %s: %w", p.slug, err)
				}
			} else {
				spJSON, _ := json.Marshal(p.specs)
				if _, err := tx.Exec(`
					INSERT INTO supplies_tech_sheets (product_id, stage, composition, is_organic, specs_json)
					VALUES ($1, $2, $3, $4, $5::jsonb)
					ON CONFLICT (product_id) DO NOTHING`,
					pid, p.stage, p.comp, p.organic, string(spJSON),
				); err != nil {
					return nil, fmt.Errorf("insert supply tech sheet %s: %w", p.slug, err)
				}
			}
		}
	}

	// Sample orders from Mar del Plata, Buenos Aires (only if they don't exist yet)
	var oid1, oid2, oid3, oid4 int64
	if err := tx.QueryRow(`
		INSERT INTO orders (order_number, customer_name, customer_email, customer_phone, shipping_address, city, province, payment_method, status, subtotal_list, total_paid, discount_amount, notes)
		VALUES ('MRS-2026-0001', 'Martín González', 'martin.mdp@ejemplo.com.ar', '+54 9 223 541-8820', 'Calle Güemes 3120, Piso 2', 'Mar del Plata', 'Buenos Aires', 'transferencia', 'confirmado', 81600, 65280, 16320, 'Envío moto en el día por zona Güemes, paquete discreto')
		ON CONFLICT (order_number) DO NOTHING
		RETURNING id`).Scan(&oid1); err == nil {
		_, _ = tx.Exec(`
			INSERT INTO order_items (order_id, product_id, variant_id, product_name, presentation, sku, quantity, unit_price)
			VALUES ($1, $2, $3, 'Gorilla Glue #4', 'Blíster x4', 'BSF-GG4-X4', 1, 50560),
			       ($1, $4, $5, 'Sustrato Light Mix 50L', 'Bolsa 50L', 'SUS-LM-50L', 1, 14720)`,
			oid1, productIDs["gorilla-glue-4"], variantIDs["BSF-GG4-X4"], productIDs["sustrato-light-mix-50l"], variantIDs["SUS-LM-50L"])
	}

	if err := tx.QueryRow(`
		INSERT INTO orders (order_number, customer_name, customer_email, customer_phone, shipping_address, city, province, payment_method, status, subtotal_list, total_paid, discount_amount, notes)
		VALUES ('MRS-2026-0002', 'Lucía Fernández', 'lucia.f@ejemplo.com.ar', '+54 9 223 618-4490', 'Av. Colón 2840, Depto 6B', 'Mar del Plata', 'Buenos Aires', 'tarjeta', 'pendiente', 53900, 53900, 0, 'Retiro por zona Centro o envío después de las 17 hs')
		ON CONFLICT (order_number) DO NOTHING
		RETURNING id`).Scan(&oid2); err == nil {
		_, _ = tx.Exec(`
			INSERT INTO order_items (order_id, product_id, variant_id, product_name, presentation, sku, quantity, unit_price)
			VALUES ($1, $2, $3, 'Super Lemon Haze', 'Blíster x4', 'SRS-SLH-X4', 1, 39000),
			       ($1, $4, $5, 'Top Bloom Floración 500ml', 'Botella 500 ml', 'FER-FL-500', 1, 14900)`,
			oid2, productIDs["super-lemon-haze-srs"], variantIDs["SRS-SLH-X4"], productIDs["fertilizante-floracion-500ml"], variantIDs["FER-FL-500"])
	}

	if err := tx.QueryRow(`
		INSERT INTO orders (order_number, customer_name, customer_email, customer_phone, shipping_address, city, province, payment_method, status, subtotal_list, total_paid, discount_amount, notes)
		VALUES ('MRS-2026-0003', 'Santiago Pereyra', 'santi.pereyra@ejemplo.com.ar', '+54 9 223 502-7731', 'Av. Constitución 4650', 'Mar del Plata', 'Buenos Aires', 'transferencia', 'enviado', 210700, 168560, 42140, 'Kit indoor para zona Constitución, avisar por WhatsApp al llegar')
		ON CONFLICT (order_number) DO NOTHING
		RETURNING id`).Scan(&oid3); err == nil {
		_, _ = tx.Exec(`
			INSERT INTO order_items (order_id, product_id, variant_id, product_name, presentation, sku, quantity, unit_price)
			VALUES ($1, $2, $3, 'Panel LED Full Spectrum 150W', '150W (80x80)', 'ACC-LED-150', 1, 151200),
			       ($1, $4, $5, 'Maceta Geotextil 15L', 'Maceta 15L', 'ACC-GEO-15L', 2, 5440)`,
			oid3, productIDs["panel-led-full-spectrum-150w"], variantIDs["ACC-LED-150"], productIDs["maceta-geotextil-15l"], variantIDs["ACC-GEO-15L"])
	}

	if err := tx.QueryRow(`
		INSERT INTO orders (order_number, customer_name, customer_email, customer_phone, shipping_address, city, province, payment_method, status, subtotal_list, total_paid, discount_amount, notes)
		VALUES ('MRS-2026-0004', 'Camila Álvarez', 'cami.alvarez@ejemplo.com.ar', '+54 9 223 495-1102', 'Bernardo de Irigoyen 3680 (Playa Grande)', 'Mar del Plata', 'Buenos Aires', 'transferencia', 'entregado', 60400, 48320, 12080, 'Entregado en portería Playa Grande')
		ON CONFLICT (order_number) DO NOTHING
		RETURNING id`).Scan(&oid4); err == nil {
		_, _ = tx.Exec(`
			INSERT INTO order_items (order_id, product_id, variant_id, product_name, presentation, sku, quantity, unit_price)
			VALUES ($1, $2, $3, 'La Dotora OG', 'Blíster x4', 'RIQ-DOT-X4', 1, 24400),
			       ($1, $4, $5, 'Growmix Multipro 80L', 'Bolsa 80L', 'SUS-GM-80L', 1, 23920)`,
			oid4, productIDs["la-dotora-og"], variantIDs["RIQ-DOT-X4"], productIDs["growmix-multipro-80l"], variantIDs["SUS-GM-80L"])
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return added, nil
}
