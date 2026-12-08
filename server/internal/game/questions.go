package game

// Question is one trivia item. Answer indexes Choices.
type Question struct {
	Text     string
	Choices  []string
	Answer   int
	Category string // topic label shown with the question
	Pack     Category
}

// AvatarCount must match the avatars bundled in the app (src/avatars.ts).
const AvatarCount = 12

var BotNames = []string{
	"Budi", "Sari", "Joko", "Rina", "Agus", "Dewi", "Bayu", "Putri",
	"Eko", "Lestari", "Fajar", "Wulan", "Andi", "Mega", "Rizky", "Intan",
}

// QuestionBank is the built-in set: every pack, tagged with its category.
var QuestionBank = concat(
	pack(CategoryGeneral, generalQuestions),
	pack(CategoryIT, itQuestions),
	pack(CategoryFootball, footballQuestions),
)

// rawQuestion is how packs are written: the first choice is the correct one
// (Answer is always 0 here) and choices are shuffled per match.
type rawQuestion struct {
	Text     string
	Choices  []string
	Answer   int
	Category string
}

func pack(c Category, qs []rawQuestion) []Question {
	out := make([]Question, len(qs))
	for i, q := range qs {
		out[i] = Question{Text: q.Text, Choices: q.Choices, Answer: q.Answer, Category: q.Category, Pack: c}
	}
	return out
}

func concat(packs ...[]Question) (out []Question) {
	for _, p := range packs {
		out = append(out, p...)
	}
	return out
}

var generalQuestions = []rawQuestion{
	// Geografi
	{"Apa ibu kota provinsi Sumatera Utara?", []string{"Medan", "Padang", "Pekanbaru", "Banda Aceh"}, 0, "Geografi"},
	{"Danau vulkanik terbesar di Indonesia adalah…", []string{"Danau Toba", "Danau Maninjau", "Danau Singkarak", "Danau Poso"}, 0, "Geografi"},
	{"Puncak tertinggi di Indonesia adalah…", []string{"Puncak Jaya", "Gunung Kerinci", "Gunung Rinjani", "Gunung Semeru"}, 0, "Geografi"},
	{"Pulau terbesar di Indonesia (seluruhnya atau sebagian) adalah…", []string{"Papua", "Kalimantan", "Sumatera", "Sulawesi"}, 0, "Geografi"},
	{"Gunung tertinggi di Pulau Jawa adalah…", []string{"Semeru", "Merapi", "Slamet", "Lawu"}, 0, "Geografi"},
	{"Benua terluas di dunia adalah…", []string{"Asia", "Afrika", "Amerika Utara", "Eropa"}, 0, "Geografi"},
	{"Samudra terluas di dunia adalah…", []string{"Pasifik", "Atlantik", "Hindia", "Arktik"}, 0, "Geografi"},
	{"Ibu kota Jepang adalah…", []string{"Tokyo", "Osaka", "Kyoto", "Nagoya"}, 0, "Geografi"},
	{"Ibu kota Australia adalah…", []string{"Canberra", "Sydney", "Melbourne", "Perth"}, 0, "Geografi"},
	{"Sungai terpanjang di Indonesia adalah…", []string{"Kapuas", "Mahakam", "Barito", "Musi"}, 0, "Geografi"},
	{"Selat yang memisahkan Pulau Jawa dan Sumatera adalah…", []string{"Selat Sunda", "Selat Bali", "Selat Malaka", "Selat Lombok"}, 0, "Geografi"},
	{"Kota Makassar terletak di pulau…", []string{"Sulawesi", "Kalimantan", "Lombok", "Flores"}, 0, "Geografi"},
	{"Negara dengan jumlah penduduk terbanyak di dunia (sejak 2023) adalah…", []string{"India", "Tiongkok", "Amerika Serikat", "Indonesia"}, 0, "Geografi"},

	// Sejarah
	{"Tanggal berapa Proklamasi Kemerdekaan Indonesia dibacakan?", []string{"17 Agustus 1945", "1 Juni 1945", "28 Oktober 1928", "10 November 1945"}, 0, "Sejarah"},
	{"Presiden pertama Republik Indonesia adalah…", []string{"Soekarno", "Mohammad Hatta", "Soeharto", "B.J. Habibie"}, 0, "Sejarah"},
	{"Sumpah Pemuda diikrarkan pada tahun…", []string{"1928", "1908", "1945", "1918"}, 0, "Sejarah"},
	{"Kerajaan Hindu-Buddha yang dipimpin Hayam Wuruk adalah…", []string{"Majapahit", "Sriwijaya", "Singasari", "Kediri"}, 0, "Sejarah"},
	{"Pertempuran 10 November 1945 terjadi di kota…", []string{"Surabaya", "Bandung", "Semarang", "Ambarawa"}, 0, "Sejarah"},
	{"Siapa yang menjahit Bendera Pusaka Merah Putih?", []string{"Fatmawati", "Kartini", "Cut Nyak Dhien", "Dewi Sartika"}, 0, "Sejarah"},
	{"Candi Borobudur dibangun oleh wangsa…", []string{"Syailendra", "Sanjaya", "Rajasa", "Isyana"}, 0, "Sejarah"},
	{"Hari Kebangkitan Nasional diperingati setiap tanggal…", []string{"20 Mei", "2 Mei", "21 April", "1 Oktober"}, 0, "Sejarah"},
	{"Perang Diponegoro berlangsung pada tahun…", []string{"1825–1830", "1945–1949", "1873–1904", "1811–1816"}, 0, "Sejarah"},
	{"Presiden ketiga Republik Indonesia adalah…", []string{"B.J. Habibie", "Abdurrahman Wahid", "Megawati Soekarnoputri", "Soeharto"}, 0, "Sejarah"},

	// Sains
	{"Planet terbesar di tata surya adalah…", []string{"Jupiter", "Saturnus", "Neptunus", "Bumi"}, 0, "Sains"},
	{"Rumus kimia air adalah…", []string{"H₂O", "CO₂", "O₂", "NaCl"}, 0, "Sains"},
	{"Gas yang paling banyak di atmosfer Bumi adalah…", []string{"Nitrogen", "Oksigen", "Karbon dioksida", "Argon"}, 0, "Sains"},
	{"Planet yang dijuluki Planet Merah adalah…", []string{"Mars", "Venus", "Merkurius", "Jupiter"}, 0, "Sains"},
	{"Organ tubuh yang memompa darah adalah…", []string{"Jantung", "Paru-paru", "Hati", "Ginjal"}, 0, "Sains"},
	{"Satuan SI untuk gaya adalah…", []string{"Newton", "Joule", "Watt", "Pascal"}, 0, "Sains"},
	{"Proses tumbuhan membuat makanan dengan bantuan cahaya disebut…", []string{"Fotosintesis", "Respirasi", "Transpirasi", "Osmosis"}, 0, "Sains"},
	{"Air mendidih pada suhu berapa (tekanan 1 atm)?", []string{"100 °C", "90 °C", "80 °C", "120 °C"}, 0, "Sains"},
	{"Hewan mamalia terbesar di dunia adalah…", []string{"Paus biru", "Gajah Afrika", "Hiu paus", "Jerapah"}, 0, "Sains"},
	{"Simbol kimia untuk emas adalah…", []string{"Au", "Ag", "Fe", "Em"}, 0, "Sains"},
	{"Berapa jumlah kromosom pada sel tubuh manusia normal?", []string{"46", "23", "48", "44"}, 0, "Sains"},
	{"Planet yang paling dekat dengan Matahari adalah…", []string{"Merkurius", "Venus", "Mars", "Bumi"}, 0, "Sains"},
	{"Komodo secara alami hidup di provinsi…", []string{"Nusa Tenggara Timur", "Bali", "Nusa Tenggara Barat", "Sulawesi Selatan"}, 0, "Sains"},

	// Matematika
	{"Berapa hasil 12 × 12?", []string{"144", "124", "142", "132"}, 0, "Matematika"},
	{"Akar kuadrat dari 225 adalah…", []string{"15", "25", "14", "16"}, 0, "Matematika"},
	{"Berapa jumlah sudut dalam sebuah segitiga?", []string{"180°", "360°", "90°", "270°"}, 0, "Matematika"},
	{"Bilangan prima terkecil adalah…", []string{"2", "1", "3", "0"}, 0, "Matematika"},
	{"25% dari 80 adalah…", []string{"20", "25", "16", "40"}, 0, "Matematika"},
	{"Berapa sisi yang dimiliki segi enam?", []string{"6", "5", "7", "8"}, 0, "Matematika"},
	{"Hasil dari 7 + 8 × 2 adalah…", []string{"23", "30", "22", "32"}, 0, "Matematika"},

	// Budaya & umum
	{"Lagu kebangsaan Indonesia Raya diciptakan oleh…", []string{"W.R. Supratman", "Ismail Marzuki", "C. Simanjuntak", "Ibu Sud"}, 0, "Budaya"},
	{"Semboyan negara Indonesia adalah…", []string{"Bhinneka Tunggal Ika", "Tut Wuri Handayani", "Gemah Ripah Loh Jinawi", "Jalesveva Jayamahe"}, 0, "Budaya"},
	{"Rendang adalah masakan khas dari…", []string{"Sumatera Barat", "Jawa Tengah", "Sulawesi Selatan", "Aceh"}, 0, "Budaya"},
	{"Tari Kecak berasal dari…", []string{"Bali", "Jawa Barat", "Papua", "Kalimantan"}, 0, "Budaya"},
	{"Alat musik angklung terbuat dari…", []string{"Bambu", "Kayu jati", "Logam", "Kulit hewan"}, 0, "Budaya"},
	{"Rumah adat Gadang berasal dari suku…", []string{"Minangkabau", "Batak", "Dayak", "Toraja"}, 0, "Budaya"},
	{"Batik ditetapkan UNESCO sebagai warisan budaya takbenda pada tahun…", []string{"2009", "2001", "2015", "1999"}, 0, "Budaya"},
	{"Mata uang Jepang adalah…", []string{"Yen", "Won", "Yuan", "Ringgit"}, 0, "Umum"},
	{"Berapa jumlah pemain satu tim sepak bola di lapangan?", []string{"11", "10", "9", "12"}, 0, "Olahraga"},
	{"Cabang olahraga yang mempopulerkan nama Susi Susanti adalah…", []string{"Bulu tangkis", "Tenis", "Renang", "Atletik"}, 0, "Olahraga"},
	{"Olimpiade modern pertama diadakan di kota…", []string{"Athena", "Paris", "London", "Roma"}, 0, "Olahraga"},
	{"Berapa jumlah provinsi di Indonesia per 2024?", []string{"38", "34", "36", "37"}, 0, "Umum"},
}
