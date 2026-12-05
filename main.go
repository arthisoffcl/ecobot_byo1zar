package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	_ "modernc.org/sqlite"
)

const DB = "ecobot.db"

type User struct {
	ID                int64
	City              string
	WaitingForCity    bool
	LastCheck         time.Time
	WeeklyAQI         []float64
	CompletedMissions int
	Level             string
	AlertsEnabled     bool
	LastMission       string
	CurrentMission    string
	Language          string
}

type geoResponse struct {
	Results []struct {
		Name      string  `json:"name"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"results"`
}

type weatherResponse struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		WeatherCode int     `json:"weather_code"`
	} `json:"current"`
}

type airResponse struct {
	Current struct {
		EuropeanAQI int `json:"european_aqi"`
	} `json:"current"`
}

var (
	users   = make(map[int64]*User)
	usersMu sync.RWMutex
	db      *sql.DB

	ecoMissionsUA = []string{
		"Відмовся від пластикової пляшки сьогодні", "Вимкни непотрібне світло в кімнаті",
		"Використовуй громадський транспорт", "Збери сміття на вулиці", "Посади квітку або дерево",
		"Відсортуй відходи", "З'їж вегетаріанський обід", "Принеси в магазин власну торбинку",
		"Використовуй багаторазову пляшку для води", "Провітри кімнату замість кондиціонера",
		"Не друкуй зайвих паперів сьогодні", "Піди на прогулянку до парку", "Здай батарейки на переробку",
		"Вимкни воду під час чищення зубів", "Прочитай статтю про екологію", "Поділись еко-порадою з другом",
		"Зроби компост з органічних відходів", "Заміни лампочку на LED", "Пройди пішки замість авто",
		"Збери макулатуру", "Вимкни Wi-Fi на ніч", "Використай екосумку", "Послухай подкаст про природу",
		"Зроби фото природи", "Вимкни зарядку з розетки", "Поділись їжею замість викидання",
		"Посади насіння", "Зроби пташину годівничку", "Пройди еко-челендж у соцмережах", "Вимкни комп'ютер на ніч",
	}

	ecoMissionsEN = []string{
		"Refuse a plastic bottle today", "Turn off unnecessary lights", "Use public transport",
		"Pick up trash on the street", "Plant a flower or tree", "Sort your waste", "Have a vegetarian lunch",
		"Bring your own bag to the store", "Use a reusable water bottle", "Air out the room instead of AC",
		"Don't print unnecessary papers", "Go for a walk in the park", "Recycle old batteries",
		"Turn off water while brushing teeth", "Read an article about ecology", "Share an eco-tip with a friend",
		"Make compost from food scraps", "Replace bulb with LED", "Walk instead of driving",
		"Collect paper for recycling", "Turn off Wi-Fi at night", "Use an eco-bag", "Listen to a nature podcast",
		"Take a photo of nature", "Unplug chargers", "Share food instead of throwing it away",
		"Plant seeds", "Make a bird feeder", "Do an eco-challenge online", "Turn off your computer at night",
	}

	factsUA = []string{
		"Україна має понад 70 тисяч річок і струмків.", "У Карпатах росте понад 100 видів лікарських рослин.",
		"Заповідник Асканія-Нова має понад 200 видів птахів.", "Шацькі озера — це понад 30 озер з кришталево чистою водою.",
		"В Україні є понад 600 видів птахів.", "Біля Херсона росте пустеля — Олешківські піски.",
		"На півдні України можна зустріти фламінго.", "Чорнобильська зона — найбільший природний заповідник Європи.",
		"Дніпро — третя за довжиною річка Європи.", "Україна має 7 об'єктів ЮНЕСКО.",
		"Карпатські букові праліси — частина найбільшого масиву букових лісів Європи.",
		"У Чорному морі живе понад 180 видів риб.", "Степи України — один з останніх збережених степових регіонів Європи.",
		"У Криму росте понад 1500 видів рослин, з яких 300 — ендеміки.",
		"Озеро Синевир — найглибше озеро українських Карпат.",
		"Україна — одна з найбагатших країн Європи за кількістю видів рослин і тварин.",
		"Заповідник «Меотида» — унікальне місце гніздування чайок і крячків.",
		"Дунайський біосферний заповідник — найбільший у дельті Європи.",
		"У Карпатах живе найбільша популяція бурого ведмедя в Європі поза Росією.",
		"Українські торфовища — важливий резервуар вуглецю для клімату планети.",
		"На Поліссі збереглися найбільші в Європі масиви низинних боліт.",
		"Україна має понад 1200 видів судинних рослин.",
		"Річка Дністер — одна з найчистіших великих річок Європи.",
		"У національному парку «Гуцульщина» живе понад 1000 видів комах.",
		"Кримські гори — єдиний регіон України з альпійськими луками.",
		"Заповідник «Кам'яні Могили» — унікальний природний феномен гранітних скель.",
		"Україна має понад 70 видів ссавців, занесених до Червоної книги.",
		"Чорноморський біосферний заповідник — один з найбільших у світі.",
		"Українські степи — батьківщина багатьох видів ковили.",
		"У Карпатах росте найвища ялина Європи — 62 метри.",
		"Річка Тиса — одна з найчистіших річок Європи.",
		"Україна має найбільшу кількість видів орхідей у Європі поза Середземномор'ям.",
		"Національний парк «Святі Гори» має унікальні крейдові відслонення.",
		"Україна має понад 400 видів мохів і лишайників.",
		"Заповідник «Михайлівська цілина» — один з останніх ділянок цілинного степу.",
		"Річка Західний Буг — природний кордон з Польщею і дуже чиста.",
		"У Карпатах є понад 50 видів рідкісних метеликів.",
		"Українське Полісся — один з найбільших масивів мішаних лісів Європи.",
	}

	factsEN = []string{
		"Ukraine has over 70,000 rivers and streams.", "Over 100 medicinal plants grow in the Carpathians.",
		"Askania-Nova reserve has over 200 bird species.", "Shatsk Lakes — 30+ crystal-clear lakes.",
		"Ukraine is home to over 600 bird species.", "Oleshky Sands — a desert near Kherson.",
		"Flamingos winter in southern Ukraine.", "Chornobyl zone is Europe's largest nature reserve.",
		"Dnipro is the 3rd longest river in Europe.", "Ukraine has 7 UNESCO sites.",
		"Carpathian beech primeval forests are part of the largest beech forest massif in Europe.",
		"The Black Sea is home to over 180 fish species.", "Ukraine's steppes are one of the last preserved steppe regions in Europe.",
		"Crimea has over 1,500 plant species, 300 of which are endemic.",
		"Synevyr Lake is the deepest lake in the Ukrainian Carpathians.",
		"Ukraine is one of Europe's richest countries in plant and animal species.",
		"Meotyda reserve — a unique nesting site for gulls and terns.",
		"Danube Biosphere Reserve — the largest delta reserve in Europe.",
		"The Carpathians host the largest brown bear population in Europe outside Russia.",
		"Ukrainian peatlands are a major carbon reservoir for the planet.",
		"Polissia has the largest lowland bogs in Europe.",
		"Ukraine has over 1,200 vascular plant species.",
		"The Dnister River is one of Europe's cleanest large rivers.",
		"Hutsulshchyna National Park is home to over 1,000 insect species.",
		"Crimean mountains are the only region in Ukraine with alpine meadows.",
		"Kamyani Mohyly reserve — a unique granite rock phenomenon.",
		"Ukraine has over 70 mammal species listed in the Red Data Book.",
		"Black Sea Biosphere Reserve is one of the world's largest.",
		"Ukrainian steppes are the homeland of many feather grass species.",
		"The tallest spruce in Europe (62 meters) grows in the Carpathians.",
		"The Tysa River is one of Europe's cleanest rivers.",
		"Ukraine has the highest number of orchid species in Europe outside the Mediterranean.",
		"Sviati Hory National Park has unique chalk outcrops.",
		"Ukraine has over 400 species of mosses and lichens.",
		"Mykhailivska Tsilyna reserve — one of the last virgin steppe areas.",
		"The Western Bug River is a very clean natural border with Poland.",
		"The Carpathians have over 50 species of rare butterflies.",
		"Ukrainian Polissia is one of Europe's largest mixed forest areas.",
	}

	quizQuestionsUA = []struct {
		Q       string
		A       []string
		Correct int
	}{
		{"Яка найвища гора в Україні?", []string{"Говерла", "Піп Іван", "Бребенескуль", "Свидовець"}, 0},
		{"Яке море омиває південь України?", []string{"Біле", "Чорне", "Балтійське", "Баренцове"}, 1},
		{"Яка річка найдовша в Україні?", []string{"Дніпро", "Південний Буг", "Дністер", "Сіверський Донець"}, 0},
		{"Який національний парк має найбільшу кількість бурих ведмедів?", []string{"Карпати", "Шацький", "Асканія-Нова", "Меотида"}, 0},
		{"Де розташована найбільша пустеля Європи?", []string{"Херсонщина", "Крим", "Донбас", "Полісся"}, 0},
		{"Яке озеро вважається найглибшим в українських Карпатах?", []string{"Синевир", "Світязь", "Язно", "Несамовите"}, 0},
		{"Який заповідник є найбільшим у дельті Європи?", []string{"Дунайський", "Чорноморський", "Асканія-Нова", "Меотида"}, 0},
		{"Де в Україні можна зустріти фламінго?", []string{"Південь", "Карпати", "Полісся", "Степ"}, 0},
		{"Яка річка є однією з найчистіших великих річок Європи?", []string{"Дністер", "Дніпро", "Південний Буг", "Десна"}, 0},
		{"Який регіон України має найбільшу кількість ендемічних рослин?", []string{"Крим", "Карпати", "Полісся", "Степ"}, 0},
		{"Який заповідник має унікальні крейдові відслонення?", []string{"Святі Гори", "Асканія-Нова", "Меотида", "Кам'яні Могили"}, 0},
		{"Де знаходиться найбільша піщана арена Європи?", []string{"Олешківські піски", "Крим", "Полісся", "Карпати"}, 0},
		{"Яка річка є природним кордоном з Польщею?", []string{"Західний Буг", "Дністер", "Дніпро", "Тиса"}, 0},
		{"Який регіон України має найбільше альпійських лук?", []string{"Кримські гори", "Карпати", "Полісся", "Степ"}, 0},
		{"Який заповідник має найбільшу кількість видів орхідей?", []string{"Крим", "Карпати", "Полісся", "Степ"}, 0},
	}

	quizQuestionsEN = []struct {
		Q       string
		A       []string
		Correct int
	}{
		{"What is the highest mountain in Ukraine?", []string{"Hoverla", "Pip Ivan", "Brebeneskul", "Svydovets"}, 0},
		{"Which sea borders southern Ukraine?", []string{"White", "Black", "Baltic", "Barents"}, 1},
		{"What is the longest river in Ukraine?", []string{"Dnipro", "Southern Bug", "Dnister", "Siversky Donets"}, 0},
		{"Which national park has the largest brown bear population?", []string{"Carpathians", "Shatsky", "Askania-Nova", "Meotyda"}, 0},
		{"Where is Europe's largest desert located?", []string{"Kherson region", "Crimea", "Donbas", "Polissia"}, 0},
		{"Which lake is considered the deepest in the Ukrainian Carpathians?", []string{"Synevyr", "Svitiaz", "Yazno", "Nesamovyte"}, 0},
		{"Which reserve is the largest in Europe's delta?", []string{"Danube", "Black Sea", "Askania-Nova", "Meotyda"}, 0},
		{"Where in Ukraine can flamingos be found?", []string{"South", "Carpathians", "Polissia", "Steppe"}, 0},
		{"Which river is one of Europe's cleanest large rivers?", []string{"Dnister", "Dnipro", "Southern Bug", "Desna"}, 0},
		{"Which region of Ukraine has the most endemic plant species?", []string{"Crimea", "Carpathians", "Polissia", "Steppe"}, 0},
		{"Which reserve has unique chalk outcrops?", []string{"Sviati Hory", "Askania-Nova", "Meotyda", "Kamyani Mohyly"}, 0},
		{"Where is Europe's largest sandy arena located?", []string{"Oleshky Sands", "Crimea", "Polissia", "Carpathians"}, 0},
		{"Which river forms a natural border with Poland?", []string{"Western Bug", "Dnister", "Dnipro", "Tysa"}, 0},
		{"Which region of Ukraine has the most alpine meadows?", []string{"Crimean mountains", "Carpathians", "Polissia", "Steppe"}, 0},
		{"Which region has the highest number of orchid species?", []string{"Crimea", "Carpathians", "Polissia", "Steppe"}, 0},
	}
)

func startHealthServer() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("EcoBot Ukraine is running"))
	})
	log.Printf("HTTP server listening on :%s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Printf("HTTP server error: %v", err)
	}
}

func main() {
	go startHealthServer()

	token := os.Getenv("TOKEN")
	if token == "" {
		log.Fatal("TOKEN environment variable is not set")
	}

	initDB()
	loadUsersFromDB()

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	go runAlertChecker(bot)

	for update := range updates {
		if update.Message == nil && update.CallbackQuery == nil {
			continue
		}

		var userID int64
		var text string
		var msgID int

		if update.Message != nil {
			userID = update.Message.From.ID
			text = strings.TrimSpace(update.Message.Text)
		} else {
			userID = update.CallbackQuery.From.ID
			text = update.CallbackQuery.Data
			msgID = update.CallbackQuery.Message.MessageID
			_, _ = bot.Request(tgbotapi.NewCallback(update.CallbackQuery.ID, ""))
		}

		user := getOrCreateUser(userID)

		usersMu.RLock()
		lang := user.Language
		city := user.City
		waitingCity := user.WaitingForCity
		usersMu.RUnlock()

		if text == "/start" {
			if city == "" {
				usersMu.Lock()
				user.WaitingForCity = true
				usersMu.Unlock()
				msg := tgbotapi.NewMessage(userID, getText(lang, "start_city"))
				_, _ = bot.Send(msg)
				continue
			}
			handleStart(bot, userID)
			continue
		}

		if update.CallbackQuery != nil {
			handleQuizAnswer(bot, userID, text, msgID)
			continue
		}

		if (city == "" || waitingCity) && text != "" && !strings.HasPrefix(text, "/") {
			usersMu.Lock()
			user.City = text
			user.WaitingForCity = false
			usersMu.Unlock()
			saveUser(userID)
			handleCityUpdate(bot, userID, text)
			continue
		}

		switch text {
		case getText(lang, "weather"), "Погода та якість повітря", "Weather & Air Quality":
			handleCityUpdate(bot, userID, city)
		case getText(lang, "change_city"), "Змінити місто", "Change City":
			usersMu.Lock()
			user.WaitingForCity = true
			usersMu.Unlock()
			msg := tgbotapi.NewMessage(userID, getText(lang, "start_city"))
			_, _ = bot.Send(msg)
		case getText(lang, "mission"), "Еко-завдання", "Eco-Mission":
			handleMission(bot, userID)
		case getText(lang, "fact"), "Факт про природу", "Nature Fact":
			handleFact(bot, userID)
		case getText(lang, "quiz"), "Еко-вікторина", "Eco-Quiz":
			handleQuiz(bot, userID)
		case getText(lang, "profile"), "Мій профіль", "My Profile":
			handleProfile(bot, userID)
		case getText(lang, "alerts"), "Сповіщення", "Alerts":
			usersMu.Lock()
			user.AlertsEnabled = !user.AlertsEnabled
			enabled := user.AlertsEnabled
			usersMu.Unlock()

			status := getText(lang, "enabled")
			if !enabled {
				status = getText(lang, "disabled")
			}
			msg := tgbotapi.NewMessage(userID, getText(lang, "alerts_status")+" "+status)
			msg.ReplyMarkup = getMainMenu(lang)
			_, _ = bot.Send(msg)
			saveUser(userID)
		case "Мова", "Language":
			usersMu.Lock()
			user.Language = toggleLang(lang)
			newLang := user.Language
			usersMu.Unlock()

			saveUser(userID)
			msg := tgbotapi.NewMessage(userID, getText(newLang, "lang_changed"))
			msg.ReplyMarkup = getMainMenu(newLang)
			_, _ = bot.Send(msg)
		case "Про бота", "About Bot":
			handleAbout(bot, userID)
		case "/done":
			handleDone(bot, userID)
		case "/report":
			handleReport(bot, userID)
		default:
			msg := tgbotapi.NewMessage(userID, getText(lang, "choose_menu"))
			msg.ReplyMarkup = getMainMenu(lang)
			_, _ = bot.Send(msg)
		}
	}
}

func getOrCreateUser(userID int64) *User {
	usersMu.Lock()
	if u, ok := users[userID]; ok {
		usersMu.Unlock()
		return u
	}
	u := &User{ID: userID, Level: "Спостерігач", AlertsEnabled: true, Language: "ua"}
	users[userID] = u
	usersMu.Unlock()
	saveUser(userID)
	return u
}

func handleAbout(bot *tgbotapi.BotAPI, userID int64) {
	usersMu.RLock()
	lang := users[userID].Language
	usersMu.RUnlock()

	var text string
	if lang == "ua" {
		text = "Автор: Зарічний Олексій Володимирович\n\n" +
			"Наукові керівники:\nБобкова Наталія Олександрівна\nСкуба Оксана Михайлівна\n\n" +
			"В експерименті брало участь більше 150 учнів Черкаського ліцею ФІМЛІ"
	} else {
		text = "Author: Oleksiy Volodymyrovych Zarichnyi\n\n" +
			"Scientific supervisors:\nNataliya Oleksandrivna Bobkova\nOksana Mykhailivna Skuba\n\n" +
			"More than 150 students of Cherkasy FIMLI Lyceum participated in the experiment"
	}
	msg := tgbotapi.NewMessage(userID, text)
	msg.ReplyMarkup = getMainMenu(lang)
	_, _ = bot.Send(msg)
}

func getText(lang, key string) string {
	texts := map[string]map[string]string{
		"ua": {
			"start_city":    "Привіт! Напиши своє місто (наприклад: Черкаси, Київ, Львів):",
			"weather":       "Погода та якість повітря",
			"change_city":   "Змінити місто",
			"mission":       "Еко-завдання",
			"fact":          "Факт про природу",
			"quiz":          "Еко-вікторина",
			"profile":       "Мій профіль",
			"alerts":        "Сповіщення",
			"enabled":       "увімкнено",
			"disabled":      "вимкнено",
			"alerts_status": "Сповіщення",
			"lang_changed":  "Мову змінено на українську",
			"choose_menu":   "Обери дію з меню нижче:",
			"mission_done":  "Молодець! Завдання виконано (+1 до рейтингу)!",
			"get_mission":   "Спочатку отримай завдання через кнопку «Еко-завдання»",
			"already_done":  "Ти вже виконав завдання сьогодні. Повертайся завтра!",
			"mission_text":  "Твоє завдання на сьогодні: %s\n\nПісля виконання натисни або напиши /done",
			"aqi_label":     "Якість повітря (AQI)",
		},
		"en": {
			"start_city":    "Hi! Enter your city (e.g. Cherkasy, Kyiv, Lviv):",
			"weather":       "Weather & Air Quality",
			"change_city":   "Change City",
			"mission":       "Eco-Mission",
			"fact":          "Nature Fact",
			"quiz":          "Eco-Quiz",
			"profile":       "My Profile",
			"alerts":        "Alerts",
			"enabled":       "enabled",
			"disabled":      "disabled",
			"alerts_status": "Alerts",
			"lang_changed":  "Language changed to English",
			"choose_menu":   "Choose an option from the menu below:",
			"mission_done":  "Great job! Mission completed (+1 to rating)!",
			"get_mission":   "Get a mission first via «Eco-Mission»",
			"already_done":  "You already completed today's mission. Come back tomorrow!",
			"mission_text":  "Your mission for today: %s\n\nType /done when finished",
			"aqi_label":     "Air Quality (AQI)",
		},
	}
	return texts[lang][key]
}

func toggleLang(lang string) string {
	if lang == "ua" {
		return "en"
	}
	return "ua"
}

func weatherCodeToText(code int, lang string) string {
	switch {
	case code == 0:
		if lang == "en" {
			return "clear sky"
		}
		return "ясно"
	case code >= 1 && code <= 3:
		if lang == "en" {
			return "partly cloudy"
		}
		return "хмарно з проясненнями"
	case code == 45 || code == 48:
		if lang == "en" {
			return "fog"
		}
		return "туман"
	case (code >= 51 && code <= 67) || (code >= 80 && code <= 82):
		if lang == "en" {
			return "rain"
		}
		return "дощ"
	case (code >= 71 && code <= 77) || code == 85 || code == 86:
		if lang == "en" {
			return "snow"
		}
		return "сніг"
	case code >= 95:
		if lang == "en" {
			return "thunderstorm"
		}
		return "гроза"
	default:
		if lang == "en" {
			return "overcast"
		}
		return "похмуро"
	}
}

func getAQIDescription(aqi int, lang string) string {
	switch {
	case aqi <= 20:
		if lang == "en" {
			return "Good"
		}
		return "Добра"
	case aqi <= 40:
		if lang == "en" {
			return "Fair"
		}
		return "Задовільна"
	case aqi <= 60:
		if lang == "en" {
			return "Moderate"
		}
		return "Помірна"
	case aqi <= 80:
		if lang == "en" {
			return "Poor"
		}
		return "Погана"
	default:
		if lang == "en" {
			return "Very Poor"
		}
		return "Дуже погана"
	}
}

func getEcoTip(aqi int, temp float64, lang string) string {
	if aqi > 60 {
		if lang == "en" {
			return "Air quality is reduced — limit long outdoor workouts and ventilate briefly."
		}
		return "Якість повітря знижена — обмеж тривалі пробіжки на вулиці та провітрюй кімнату коротко."
	}
	if temp < 0 {
		if lang == "en" {
			return "Keep windows sealed well to save heating energy."
		}
		return "Перевір щільність вікон, щоб зберігати тепло та економити енергію."
	}
	if lang == "en" {
		return "Air is clean! Walk or cycle instead of using a car today."
	}
	return "Повітря чисте! Пройдися пішки або скористайся велосипедом замість авто."
}

func getWeatherAndAQI(city, lang string) (string, float64, string, int) {
	client := &http.Client{Timeout: 6 * time.Second}

	geoURL := fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=1&language=uk&format=json", url.QueryEscape(city))
	resp, err := client.Get(geoURL)
	if err != nil {
		return city, 2.0, weatherCodeToText(0, lang), 30
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var geo geoResponse
	if err := json.Unmarshal(body, &geo); err != nil || len(geo.Results) == 0 {
		return city, 2.0, weatherCodeToText(0, lang), 30
	}

	resolvedCity := geo.Results[0].Name
	if resolvedCity == "" {
		resolvedCity = city
	}
	lat := geo.Results[0].Latitude
	lon := geo.Results[0].Longitude

	temp := 2.0
	condition := weatherCodeToText(0, lang)
	wURL := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,weather_code", lat, lon)
	if wResp, err := client.Get(wURL); err == nil {
		defer wResp.Body.Close()
		wBody, _ := io.ReadAll(wResp.Body)
		var wData weatherResponse
		if json.Unmarshal(wBody, &wData) == nil {
			temp = wData.Current.Temperature
			condition = weatherCodeToText(wData.Current.WeatherCode, lang)
		}
	}

	aqi := 30
	aURL := fmt.Sprintf("https://air-quality-api.open-meteo.com/v1/air-quality?latitude=%.4f&longitude=%.4f&current=european_aqi", lat, lon)
	if aResp, err := client.Get(aURL); err == nil {
		defer aResp.Body.Close()
		aBody, _ := io.ReadAll(aResp.Body)
		var aData airResponse
		if json.Unmarshal(aBody, &aData) == nil && aData.Current.EuropeanAQI > 0 {
			aqi = aData.Current.EuropeanAQI
		}
	}

	return resolvedCity, temp, condition, aqi
}

func handleCityUpdate(bot *tgbotapi.BotAPI, userID int64, city string) {
	usersMu.RLock()
	lang := users[userID].Language
	usersMu.RUnlock()

	resolvedCity, temp, condition, aqi := getWeatherAndAQI(city, lang)
	aqiDesc := getAQIDescription(aqi, lang)
	tip := getEcoTip(aqi, temp, lang)

	usersMu.Lock()
	user := users[userID]
	user.City = resolvedCity
	user.WeeklyAQI = append(user.WeeklyAQI, float64(aqi))
	user.LastCheck = time.Now()
	usersMu.Unlock()

	var msgText string
	if lang == "ua" {
		msgText = fmt.Sprintf("Місто: %s\nТемпература: %.1f°C (%s)\n%s: %d (%s)\nЕко-порада: %s",
			resolvedCity, temp, condition, getText(lang, "aqi_label"), aqi, aqiDesc, tip)
	} else {
		msgText = fmt.Sprintf("City: %s\nTemperature: %.1f°C (%s)\n%s: %d (%s)\nEco-tip: %s",
			resolvedCity, temp, condition, getText(lang, "aqi_label"), aqi, aqiDesc, tip)
	}

	msg := tgbotapi.NewMessage(userID, msgText)
	msg.ReplyMarkup = getMainMenu(lang)
	_, _ = bot.Send(msg)

	saveUser(userID)
}

func handleMission(bot *tgbotapi.BotAPI, userID int64) {
	usersMu.Lock()
	user := users[userID]
	lang := user.Language
	today := time.Now().Format("2006-01-02")
	if user.LastMission == today {
		usersMu.Unlock()
		msg := tgbotapi.NewMessage(userID, getText(lang, "already_done"))
		msg.ReplyMarkup = getMainMenu(lang)
		_, _ = bot.Send(msg)
		return
	}
	missions := ecoMissionsUA
	if lang == "en" {
		missions = ecoMissionsEN
	}
	mission := missions[rand.Intn(len(missions))]
	user.CurrentMission = mission
	usersMu.Unlock()

	msg := tgbotapi.NewMessage(userID, fmt.Sprintf(getText(lang, "mission_text"), mission))
	msg.ReplyMarkup = getMainMenu(lang)
	_, _ = bot.Send(msg)
	saveUser(userID)
}

func handleDone(bot *tgbotapi.BotAPI, userID int64) {
	usersMu.Lock()
	user := users[userID]
	lang := user.Language
	if user.CurrentMission == "" {
		usersMu.Unlock()
		msg := tgbotapi.NewMessage(userID, getText(lang, "get_mission"))
		msg.ReplyMarkup = getMainMenu(lang)
		_, _ = bot.Send(msg)
		return
	}
	user.CompletedMissions++
	user.LastMission = time.Now().Format("2006-01-02")
	user.CurrentMission = ""
	user.Level = getLevel(user.CompletedMissions)
	usersMu.Unlock()

	saveUser(userID)
	msg := tgbotapi.NewMessage(userID, getText(lang, "mission_done"))
	msg.ReplyMarkup = getMainMenu(lang)
	_, _ = bot.Send(msg)
}

func handleFact(bot *tgbotapi.BotAPI, userID int64) {
	usersMu.RLock()
	lang := users[userID].Language
	usersMu.RUnlock()

	facts := factsUA
	if lang == "en" {
		facts = factsEN
	}
	fact := facts[rand.Intn(len(facts))]
	text := "Факт: " + fact
	if lang == "en" {
		text = "Fact: " + fact
	}
	msg := tgbotapi.NewMessage(userID, text)
	msg.ReplyMarkup = getMainMenu(lang)
	_, _ = bot.Send(msg)
}

func handleQuiz(bot *tgbotapi.BotAPI, userID int64) {
	usersMu.RLock()
	lang := users[userID].Language
	usersMu.RUnlock()

	questions := quizQuestionsUA
	if lang == "en" {
		questions = quizQuestionsEN
	}
	q := questions[rand.Intn(len(questions))]
	keyboard := tgbotapi.NewInlineKeyboardMarkup()
	for i, a := range q.A {
		keyboard.InlineKeyboard = append(keyboard.InlineKeyboard,
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData(a, strconv.Itoa(i)+":"+strconv.Itoa(q.Correct)),
			))
	}
	msg := tgbotapi.NewMessage(userID, q.Q)
	msg.ReplyMarkup = keyboard
	_, _ = bot.Send(msg)
}

func handleQuizAnswer(bot *tgbotapi.BotAPI, userID int64, data string, msgID int) {
	parts := strings.Split(data, ":")
	if len(parts) != 2 {
		return
	}
	ans, _ := strconv.Atoi(parts[0])
	correct, _ := strconv.Atoi(parts[1])

	usersMu.Lock()
	user := users[userID]
	lang := user.Language
	text := "Неправильно"
	if lang == "en" {
		text = "Wrong"
	}
	won := ans == correct
	if won {
		text = "Правильно! (+1 до рейтингу)"
		if lang == "en" {
			text = "Correct! (+1 to rating)"
		}
		user.CompletedMissions++
		user.Level = getLevel(user.CompletedMissions)
	}
	usersMu.Unlock()

	if won {
		saveUser(userID)
	}
	edit := tgbotapi.NewEditMessageText(userID, msgID, text)
	_, _ = bot.Send(edit)
}

func handleProfile(bot *tgbotapi.BotAPI, userID int64) {
	usersMu.RLock()
	user := users[userID]
	lang := user.Language
	city := user.City
	missions := user.CompletedMissions
	level := user.Level
	usersMu.RUnlock()

	text := fmt.Sprintf("Місто: %s\nВиконано завдань: %d\nЕко-рівень: %s", city, missions, level)
	if lang == "en" {
		text = fmt.Sprintf("City: %s\nCompleted missions: %d\nEco-level: %s", city, missions, level)
	}
	msg := tgbotapi.NewMessage(userID, text)
	msg.ReplyMarkup = getMainMenu(lang)
	_, _ = bot.Send(msg)
}

func handleReport(bot *tgbotapi.BotAPI, userID int64) {
	usersMu.RLock()
	user := users[userID]
	lang := user.Language
	missions := user.CompletedMissions
	level := user.Level
	avg := 0.0
	if len(user.WeeklyAQI) > 0 {
		sum := 0.0
		for _, v := range user.WeeklyAQI {
			sum += v
		}
		avg = sum / float64(len(user.WeeklyAQI))
	}
	usersMu.RUnlock()

	text := fmt.Sprintf("Середній %s: %.1f\nМісій: %d\nРівень: %s", getText(lang, "aqi_label"), avg, missions, level)
	if lang == "en" {
		text = fmt.Sprintf("Average %s: %.1f\nMissions: %d\nLevel: %s", getText(lang, "aqi_label"), avg, missions, level)
	}
	msg := tgbotapi.NewMessage(userID, text)
	msg.ReplyMarkup = getMainMenu(lang)
	_, _ = bot.Send(msg)
}

func handleStart(bot *tgbotapi.BotAPI, userID int64) {
	usersMu.RLock()
	missions := users[userID].CompletedMissions
	lang := users[userID].Language
	city := users[userID].City
	usersMu.RUnlock()

	level := getLevel(missions)
	text := fmt.Sprintf("Вітаю в EcoBot Україна!\nМісто: %s\nРівень: %s\nВиконано місій: %d", city, level, missions)
	if lang == "en" {
		text = fmt.Sprintf("Welcome to EcoBot Ukraine!\nCity: %s\nLevel: %s\nCompleted missions: %d", city, level, missions)
	}
	msg := tgbotapi.NewMessage(userID, text)
	msg.ReplyMarkup = getMainMenu(lang)
	_, _ = bot.Send(msg)
}

func runAlertChecker(bot *tgbotapi.BotAPI) {
	ticker := time.NewTicker(3 * time.Hour)
	for range ticker.C {
		usersMu.RLock()
		snapshot := make([]User, 0, len(users))
		for _, u := range users {
			snapshot = append(snapshot, *u)
		}
		usersMu.RUnlock()

		for _, u := range snapshot {
			if !u.AlertsEnabled || u.City == "" || time.Since(u.LastCheck) < 2*time.Hour {
				continue
			}
			_, _, _, aqi := getWeatherAndAQI(u.City, u.Language)
			if aqi > 80 {
				text := fmt.Sprintf("Попередження (%s): погіршення якості повітря (AQI: %d)!", u.City, aqi)
				if u.Language == "en" {
					text = fmt.Sprintf("Warning (%s): poor air quality (AQI: %d)!", u.City, aqi)
				}
				msg := tgbotapi.NewMessage(u.ID, text)
				_, _ = bot.Send(msg)
			}
		}
	}
}

func getMainMenu(lang string) tgbotapi.ReplyKeyboardMarkup {
	if lang == "en" {
		return tgbotapi.NewReplyKeyboard(
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("Weather & Air Quality"),
				tgbotapi.NewKeyboardButton("Change City"),
			),
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("Eco-Mission"),
				tgbotapi.NewKeyboardButton("Eco-Quiz"),
			),
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("Nature Fact"),
				tgbotapi.NewKeyboardButton("My Profile"),
			),
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("Alerts"),
				tgbotapi.NewKeyboardButton("About Bot"),
				tgbotapi.NewKeyboardButton("Language"),
			),
		)
	}
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Погода та якість повітря"),
			tgbotapi.NewKeyboardButton("Змінити місто"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Еко-завдання"),
			tgbotapi.NewKeyboardButton("Еко-вікторина"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Факт про природу"),
			tgbotapi.NewKeyboardButton("Мій профіль"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Сповіщення"),
			tgbotapi.NewKeyboardButton("Про бота"),
			tgbotapi.NewKeyboardButton("Мова"),
		),
	)
}

func getLevel(m int) string {
	switch {
	case m < 5:
		return "Спостерігач"
	case m < 15:
		return "Захисник"
	case m < 30:
		return "Амбасадор"
	case m < 50:
		return "Еко-воїн"
	default:
		return "Легенда"
	}
}

func initDB() {
	var err error
	db, err = sql.Open("sqlite", DB)
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		user_id INTEGER PRIMARY KEY,
		city TEXT, last_check TEXT, weekly_aqi TEXT,
		completed_missions INTEGER, level TEXT, alerts_enabled INTEGER,
		last_mission TEXT, current_mission TEXT, language TEXT
	)`)
	if err != nil {
		log.Fatal(err)
	}
}

func loadUsersFromDB() {
	rows, err := db.Query("SELECT user_id, city, last_check, weekly_aqi, completed_missions, level, alerts_enabled, last_mission, current_mission, language FROM users")
	if err != nil {
		return
	}
	defer rows.Close()

	usersMu.Lock()
	defer usersMu.Unlock()

	for rows.Next() {
		var u User
		var aqiStr, lastCheck string
		var alerts int
		_ = rows.Scan(&u.ID, &u.City, &lastCheck, &aqiStr, &u.CompletedMissions, &u.Level, &alerts, &u.LastMission, &u.CurrentMission, &u.Language)
		u.AlertsEnabled = alerts == 1
		if aqiStr != "" {
			_ = json.Unmarshal([]byte(aqiStr), &u.WeeklyAQI)
		}
		if lastCheck != "" {
			u.LastCheck, _ = time.Parse("2006-01-02T15:04:05Z", lastCheck)
		}
		if u.Language == "" {
			u.Language = "ua"
		}
		if u.Level == "" {
			u.Level = getLevel(u.CompletedMissions)
		}
		users[u.ID] = &u
	}
}

func saveUser(id int64) {
	usersMu.RLock()
	u, ok := users[id]
	if !ok {
		usersMu.RUnlock()
		return
	}
	city := u.City
	lastCheck := u.LastCheck.Format("2006-01-02T15:04:05Z")
	aqiJSON, _ := json.Marshal(u.WeeklyAQI)
	missions := u.CompletedMissions
	level := u.Level
	alerts := 0
	if u.AlertsEnabled {
		alerts = 1
	}
	lastMission := u.LastMission
	currentMission := u.CurrentMission
	lang := u.Language
	usersMu.RUnlock()

	_, err := db.Exec(`INSERT OR REPLACE INTO users VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, city, lastCheck, string(aqiJSON),
		missions, level, alerts, lastMission, currentMission, lang)
	if err != nil {
		log.Println(err)
	}
}