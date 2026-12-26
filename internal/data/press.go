package data

// GetPress returns the two spotlight stories shown on Home.
func GetPress() []Press {
	return []Press{
		{
			Title:    "Dicoding told my story",
			Body:     "From zero tech background to shipping under real deadlines.",
			CTALabel: "Read the story",
			URL:      "https://www.dicoding.com/blog/lulus-coding-camp-bentuk-keyakinan-habibi-untuk-melangkah-di-dunia-teknologi/",
		},
		{
			Title:    "Intel picked Agrify for Indonesia",
			Body:     "Country award, AI Global Impact Festival 2025. Built by a team of three.",
			CTALabel: "See the winners list",
			URL:      "https://www.intel.com/content/www/us/en/corporate/artificial-intelligence/winner2025.html",
		},
	}
}
