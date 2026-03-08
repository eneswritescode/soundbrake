// Package i18n provides localised strings for the SoundBrake UI.
//
// Language detection:
//   - Windows : reads HKCU\Software\SoundBrake → Language (set by the Inno Setup
//     installer from the {language} constant, e.g. "german").
//   - macOS / Linux : reads the LANG environment variable (e.g. "de_DE.UTF-8").
//
// Call i18n.Load() once at startup (before the tray is created).
// Afterwards access all strings via i18n.T.
package i18n

import "sync"

// Strings holds every user-visible string for a single language.
type Strings struct {
	// ── System tray ──────────────────────────────────────────────────────────
	Tooltip             string
	StatusActive        string
	StatusSilenced      string
	StatusSilencedUntil string // one %s placeholder → formatted time

	MenuSilence     string
	MenuResume      string
	MenuLaunchLogin string
	MenuAbout       string
	MenuQuit        string

	// ── Notification titles & bodies ─────────────────────────────────────────
	WarnLowTitle string
	WarnLowBody  string // long listening at moderate volume (no %d placeholder)
	WarnL1Title  string
	WarnL1Body   string // one %d placeholder → volume percent
	WarnL2Title  string
	WarnL2Body   string // one %d placeholder → volume percent
	CritTitle    string
	CritBody     string

	// ── Action buttons ────────────────────────────────────────────────────────
	BtnDismiss string
	BtnSilence string
}

var (
	once sync.Once
	// T is the active language strings. Always non-nil after Load().
	T *Strings
)

// Load detects the locale and initialises T. Safe to call multiple times.
func Load() {
	once.Do(func() {
		code := detectLocale() // platform-specific
		s, ok := all[code]
		if !ok {
			s = all["english"]
		}
		T = &s
	})
}

// all maps Inno Setup language names (and LANG prefixes) to their strings.
var all = map[string]Strings{

	// ── English ──────────────────────────────────────────────────────────────
	"english": {
		Tooltip:             "SoundBrake — Hearing Protection Active",
		StatusActive:        "Status: Active ✅",
		StatusSilenced:      "Status: Silenced 🔕",
		StatusSilencedUntil: "Status: Silenced until %s",
		MenuSilence:         "Silence 24h 🔕",
		MenuResume:          "Resume Notifications 🔔",
		MenuLaunchLogin:     "Launch at Login",
		MenuAbout:           "About SoundBrake v1.0",
		MenuQuit:            "Quit",
		WarnLowTitle:        "Hearing Protection — Reminder",
		WarnLowBody:         "You have been listening for over an hour. Take a break to protect your hearing.",
		WarnL1Title:         "Hearing Protection — Notice",
		WarnL1Body:          "Volume has been at %d%% for %d minutes. Prolonged exposure to high volume can cause hearing loss.",
		WarnL2Title:         "Hearing Protection — Warning",
		WarnL2Body:          "Volume has been at %d%% for %d minutes. Please lower the volume.",
		CritTitle:           "Hearing Protection — CRITICAL",
		CritBody:            "Volume was dangerously high and has been lowered to 70%.",
		BtnDismiss:          "Dismiss",
		BtnSilence:          "Silence 24h",
	},

	// ── Turkish ──────────────────────────────────────────────────────────────
	"turkish": {
		Tooltip:             "SoundBrake — İşitme Koruması Aktif",
		StatusActive:        "Durum: Aktif ✅",
		StatusSilenced:      "Durum: Susturuldu 🔕",
		StatusSilencedUntil: "Durum: Susturuldu, bitiş: %s",
		MenuSilence:         "24 Saat Sustur 🔕",
		MenuResume:          "Bildirimleri Aktifleştir 🔔",
		MenuLaunchLogin:     "Başlangıçta Otomatik Çalıştır",
		MenuAbout:           "SoundBrake v1.0 Hakkında",
		MenuQuit:            "Çıkış",
		WarnLowTitle:        "İşitme Koruması — Hatırlatma",
		WarnLowBody:         "1 saattir dinliyorsunuz. Kulağınızı korumak için mola verin.",
		WarnL1Title:         "İşitme Koruması — Dikkat",
		WarnL1Body:          "Ses %d%% seviyesinde %d dakikadır devam ediyor. Uzun süreli yüksek ses işitme kaybına yol açabilir.",
		WarnL2Title:         "İşitme Koruması — Uyarı",
		WarnL2Body:          "Ses %d%% seviyesinde %d dakikadır devam ediyor. Lütfen ses seviyesini azaltın.",
		CritTitle:           "İşitme Koruması — ACİL",
		CritBody:            "Ses çok tehlikeli seviyedeydi, %70'e çekildi.",
		BtnDismiss:          "Yok Say",
		BtnSilence:          "24 Saat Sustur",
	},

	// ── German ───────────────────────────────────────────────────────────────
	"german": {
		Tooltip:             "SoundBrake — Gehörschutz aktiv",
		StatusActive:        "Status: Aktiv ✅",
		StatusSilenced:      "Status: Stummgeschaltet 🔕",
		StatusSilencedUntil: "Status: Stummgeschaltet bis %s",
		MenuSilence:         "24h stumm schalten 🔕",
		MenuResume:          "Benachrichtigungen fortsetzen 🔔",
		MenuLaunchLogin:     "Bei Anmeldung starten",
		MenuAbout:           "Über SoundBrake v1.0",
		MenuQuit:            "Beenden",
		WarnLowTitle:        "Gehörschutz — Erinnerung",
		WarnLowBody:         "Sie hören seit über einer Stunde zu. Machen Sie eine Pause zum Schutz Ihres Gehörs.",
		WarnL1Title:         "Gehörschutz — Hinweis",
		WarnL1Body:          "Lautstärke ist bei %d%% – seit %d Minuten. Dauerhaft hohe Lautstärke kann zu Hörverlust führen.",
		WarnL2Title:         "Gehörschutz — Warnung",
		WarnL2Body:          "Lautstärke ist bei %d%% – seit %d Minuten. Bitte die Lautstärke reduzieren.",
		CritTitle:           "Gehörschutz — KRITISCH",
		CritBody:            "Lautstärke war gefährlich hoch und wurde auf 70% reduziert.",
		BtnDismiss:          "Schließen",
		BtnSilence:          "24h stumm",
	},

	// ── French ───────────────────────────────────────────────────────────────
	"french": {
		Tooltip:             "SoundBrake — Protection auditive active",
		StatusActive:        "Statut : Actif ✅",
		StatusSilenced:      "Statut : Silencieux 🔕",
		StatusSilencedUntil: "Statut : Silencieux jusqu'à %s",
		MenuSilence:         "Silence 24h 🔕",
		MenuResume:          "Reprendre les notifications 🔔",
		MenuLaunchLogin:     "Démarrer à la connexion",
		MenuAbout:           "À propos de SoundBrake v1.0",
		MenuQuit:            "Quitter",
		WarnLowTitle:        "Protection auditive — Rappel",
		WarnLowBody:         "Vous écoutez depuis plus d'une heure. Faites une pause pour protéger votre ouïe.",
		WarnL1Title:         "Protection auditive — Avis",
		WarnL1Body:          "Le volume est à %d%% depuis %d minutes. Une exposition prolongée peut causer des pertes auditives.",
		WarnL2Title:         "Protection auditive — Alerte",
		WarnL2Body:          "Le volume est à %d%% depuis %d minutes. Veuillez réduire le volume.",
		CritTitle:           "Protection auditive — CRITIQUE",
		CritBody:            "Le volume était dangereusement élevé et a été réduit à 70%.",
		BtnDismiss:          "Ignorer",
		BtnSilence:          "Silence 24h",
	},

	// ── Spanish ──────────────────────────────────────────────────────────────
	"spanish": {
		Tooltip:             "SoundBrake — Protección auditiva activa",
		StatusActive:        "Estado: Activo ✅",
		StatusSilenced:      "Estado: Silenciado 🔕",
		StatusSilencedUntil: "Estado: Silenciado hasta %s",
		MenuSilence:         "Silenciar 24h 🔕",
		MenuResume:          "Reanudar notificaciones 🔔",
		MenuLaunchLogin:     "Ejecutar al iniciar sesión",
		MenuAbout:           "Acerca de SoundBrake v1.0",
		MenuQuit:            "Salir",
		WarnLowTitle:        "Protección auditiva — Recordatorio",
		WarnLowBody:         "Llevas más de una hora escuchando. Tómate un descanso para proteger tu oído.",
		WarnL1Title:         "Protección auditiva — Aviso",
		WarnL1Body:          "El volumen está al %d%% desde hace %d minutos. La exposición prolongada puede causar pérdida auditiva.",
		WarnL2Title:         "Protección auditiva — Advertencia",
		WarnL2Body:          "El volumen está al %d%% desde hace %d minutos. Por favor, reduzca el volumen.",
		CritTitle:           "Protección auditiva — CRÍTICO",
		CritBody:            "El volumen era peligrosamente alto y se ha reducido al 70%.",
		BtnDismiss:          "Ignorar",
		BtnSilence:          "Silenciar 24h",
	},

	// ── Italian ──────────────────────────────────────────────────────────────
	"italian": {
		Tooltip:             "SoundBrake — Protezione uditiva attiva",
		StatusActive:        "Stato: Attivo ✅",
		StatusSilenced:      "Stato: Silenziato 🔕",
		StatusSilencedUntil: "Stato: Silenziato fino alle %s",
		MenuSilence:         "Silenzia 24h 🔕",
		MenuResume:          "Riprendi notifiche 🔔",
		MenuLaunchLogin:     "Avvia all'accesso",
		MenuAbout:           "Informazioni su SoundBrake v1.0",
		MenuQuit:            "Esci",
		WarnLowTitle:        "Protezione uditiva — Promemoria",
		WarnLowBody:         "Stai ascoltando da oltre un'ora. Fai una pausa per proteggere il tuo udito.",
		WarnL1Title:         "Protezione uditiva — Avviso",
		WarnL1Body:          "Il volume è al %d%% da %d minuti. L'esposizione prolungata può causare perdita dell'udito.",
		WarnL2Title:         "Protezione uditiva — Attenzione",
		WarnL2Body:          "Il volume è al %d%% da %d minuti. Si prega di abbassare il volume.",
		CritTitle:           "Protezione uditiva — CRITICO",
		CritBody:            "Il volume era pericolosamente alto ed è stato ridotto al 70%.",
		BtnDismiss:          "Ignora",
		BtnSilence:          "Silenzia 24h",
	},

	// ── Russian ──────────────────────────────────────────────────────────────
	"russian": {
		Tooltip:             "SoundBrake — Защита слуха активна",
		StatusActive:        "Статус: Активен ✅",
		StatusSilenced:      "Статус: Отключён 🔕",
		StatusSilencedUntil: "Статус: Отключён до %s",
		MenuSilence:         "Замолчать на 24ч 🔕",
		MenuResume:          "Возобновить уведомления 🔔",
		MenuLaunchLogin:     "Запускать при входе",
		MenuAbout:           "О программе SoundBrake v1.0",
		MenuQuit:            "Выйти",
		WarnLowTitle:        "Защита слуха — Напоминание",
		WarnLowBody:         "Вы слушаете уже более часа. Сделайте перерыв для защиты слуха.",
		WarnL1Title:         "Защита слуха — Внимание",
		WarnL1Body:          "Громкость на уровне %d%% уже %d минут. Длительное воздействие может привести к потере слуха.",
		WarnL2Title:         "Защита слуха — Предупреждение",
		WarnL2Body:          "Громкость на уровне %d%% уже %d минут. Пожалуйста, уменьшите громкость.",
		CritTitle:           "Защита слуха — КРИТИЧНО",
		CritBody:            "Громкость была опасно высокой и снижена до 70%.",
		BtnDismiss:          "Закрыть",
		BtnSilence:          "Замолчать 24ч",
	},

	// ── Portuguese ───────────────────────────────────────────────────────────
	"portuguese": {
		Tooltip:             "SoundBrake — Proteção auditiva ativa",
		StatusActive:        "Estado: Ativo ✅",
		StatusSilenced:      "Estado: Silenciado 🔕",
		StatusSilencedUntil: "Estado: Silenciado até %s",
		MenuSilence:         "Silenciar 24h 🔕",
		MenuResume:          "Retomar notificações 🔔",
		MenuLaunchLogin:     "Iniciar ao fazer login",
		MenuAbout:           "Sobre o SoundBrake v1.0",
		MenuQuit:            "Sair",
		WarnLowTitle:        "Proteção auditiva — Lembrete",
		WarnLowBody:         "Você está ouvindo há mais de uma hora. Faça uma pausa para proteger sua audição.",
		WarnL1Title:         "Proteção auditiva — Aviso",
		WarnL1Body:          "O volume está em %d%% há %d minutos. A exposição prolongada pode causar perda auditiva.",
		WarnL2Title:         "Proteção auditiva — Alerta",
		WarnL2Body:          "O volume está em %d%% há %d minutos. Por favor, reduza o volume.",
		CritTitle:           "Proteção auditiva — CRÍTICO",
		CritBody:            "O volume estava perigosamente alto e foi reduzido para 70%.",
		BtnDismiss:          "Ignorar",
		BtnSilence:          "Silenciar 24h",
	},

	// ── Dutch ────────────────────────────────────────────────────────────────
	"dutch": {
		Tooltip:             "SoundBrake — Gehoorbescherming actief",
		StatusActive:        "Status: Actief ✅",
		StatusSilenced:      "Status: Gedempt 🔕",
		StatusSilencedUntil: "Status: Gedempt tot %s",
		MenuSilence:         "24u dempen 🔕",
		MenuResume:          "Meldingen hervatten 🔔",
		MenuLaunchLogin:     "Starten bij aanmelden",
		MenuAbout:           "Over SoundBrake v1.0",
		MenuQuit:            "Afsluiten",
		WarnLowTitle:        "Gehoorbescherming — Herinnering",
		WarnLowBody:         "U luistert al meer dan een uur. Neem een pauze om uw gehoor te beschermen.",
		WarnL1Title:         "Gehoorbescherming — Melding",
		WarnL1Body:          "Volume staat op %d%% al %d minuten. Langdurige blootstelling kan gehoorverlies veroorzaken.",
		WarnL2Title:         "Gehoorbescherming — Waarschuwing",
		WarnL2Body:          "Volume staat op %d%% al %d minuten. Verlaag het volume.",
		CritTitle:           "Gehoorbescherming — KRITIEK",
		CritBody:            "Volume was gevaarlijk hoog en is verlaagd naar 70%.",
		BtnDismiss:          "Sluiten",
		BtnSilence:          "24u dempen",
	},

	// ── Polish ───────────────────────────────────────────────────────────────
	"polish": {
		Tooltip:             "SoundBrake — Ochrona słuchu aktywna",
		StatusActive:        "Status: Aktywny ✅",
		StatusSilenced:      "Status: Wyciszony 🔕",
		StatusSilencedUntil: "Status: Wyciszony do %s",
		MenuSilence:         "Wycisz na 24h 🔕",
		MenuResume:          "Wznów powiadomienia 🔔",
		MenuLaunchLogin:     "Uruchom przy logowaniu",
		MenuAbout:           "O programie SoundBrake v1.0",
		MenuQuit:            "Wyjdź",
		WarnLowTitle:        "Ochrona słuchu — Przypomnienie",
		WarnLowBody:         "Słuchasz już od ponad godziny. Zrób przerwę, aby chronić słuch.",
		WarnL1Title:         "Ochrona słuchu — Uwaga",
		WarnL1Body:          "Głośność wynosi %d%% od %d minut. Długotrwałe narażenie może powodować utratę słuchu.",
		WarnL2Title:         "Ochrona słuchu — Ostrzeżenie",
		WarnL2Body:          "Głośność wynosi %d%% od %d minut. Proszę obniżyć głośność.",
		CritTitle:           "Ochrona słuchu — KRYTYCZNY",
		CritBody:            "Głośność była niebezpiecznie wysoka i została obniżona do 70%.",
		BtnDismiss:          "Zamknij",
		BtnSilence:          "Wycisz 24h",
	},

	// ── Japanese ─────────────────────────────────────────────────────────────
	"japanese": {
		Tooltip:             "SoundBrake — 聴覚保護が有効",
		StatusActive:        "状態: 有効 ✅",
		StatusSilenced:      "状態: 消音中 🔕",
		StatusSilencedUntil: "状態: %s まで消音中",
		MenuSilence:         "24時間消音 🔕",
		MenuResume:          "通知を再開 🔔",
		MenuLaunchLogin:     "ログイン時に起動",
		MenuAbout:           "SoundBrake v1.0 について",
		MenuQuit:            "終了",
		WarnLowTitle:        "聴覚保護 — リマインダー",
		WarnLowBody:         "1時間以上聴き続けています。耳を守るために休憩してください。",
		WarnL1Title:         "聴覚保護 — 注意",
		WarnL1Body:          "音量が %d%% のまま %d 分が経過しました。長時間の大音量は聴力低下を引き起こす可能性があります。",
		WarnL2Title:         "聴覚保護 — 警告",
		WarnL2Body:          "音量が %d%% のまま %d 分が経過しました。音量を下げてください。",
		CritTitle:           "聴覚保護 — 緊急",
		CritBody:            "音量が危険なほど高かったため、70%に下げました。",
		BtnDismiss:          "閉じる",
		BtnSilence:          "24時間消音",
	},

	// ── Korean ───────────────────────────────────────────────────────────────
	"korean": {
		Tooltip:             "SoundBrake — 청각 보호 활성",
		StatusActive:        "상태: 활성 ✅",
		StatusSilenced:      "상태: 무음 🔕",
		StatusSilencedUntil: "상태: %s 까지 무음",
		MenuSilence:         "24시간 무음 🔕",
		MenuResume:          "알림 재개 🔔",
		MenuLaunchLogin:     "로그인 시 시작",
		MenuAbout:           "SoundBrake v1.0 정보",
		MenuQuit:            "종료",
		WarnLowTitle:        "청각 보호 — 알림",
		WarnLowBody:         "1시간 이상 청취 중입니다. 청각을 보호하기 위해 휴식을 취하세요.",
		WarnL1Title:         "청각 보호 — 주의",
		WarnL1Body:          "볼륨이 %d%%로 %d분째 지속되고 있습니다. 장시간 높은 볼륨에 노출되면 청각 손실이 발생할 수 있습니다.",
		WarnL2Title:         "청각 보호 — 경고",
		WarnL2Body:          "볼륨이 %d%%로 %d분째 지속되고 있습니다. 볼륨을 낮춰 주세요.",
		CritTitle:           "청각 보호 — 긴급",
		CritBody:            "볼륨이 위험할 정도로 높아 70%로 낮췄습니다.",
		BtnDismiss:          "닫기",
		BtnSilence:          "24시간 무음",
	},

	// ── Chinese (Simplified) ──────────────────────────────────────────────
	"chinese": {
		Tooltip:             "SoundBrake — 听力保护已启用",
		StatusActive:        "状态：已启用 ✅",
		StatusSilenced:      "状态：已静音 🔕",
		StatusSilencedUntil: "状态：静音至 %s",
		MenuSilence:         "静音 24 小时 🔕",
		MenuResume:          "恢复通知 🔔",
		MenuLaunchLogin:     "开机自启",
		MenuAbout:           "关于 SoundBrake v1.0",
		MenuQuit:            "退出",
		WarnLowTitle:        "听力保护 — 提醒",
		WarnLowBody:         "您已持续收听超过一小时，请休息片刻保护听力。",
		WarnL1Title:         "听力保护 — 提示",
		WarnL1Body:          "音量已在 %d%% 持续 %d 分钟。长时间高音量可能导致听力损伤。",
		WarnL2Title:         "听力保护 — 警告",
		WarnL2Body:          "音量已在 %d%% 持续 %d 分钟。请降低音量。",
		CritTitle:           "听力保护 — 紧急",
		CritBody:            "音量过高，已自动降至 70%。",
		BtnDismiss:          "忽略",
		BtnSilence:          "静音 24 小时",
	},
}
