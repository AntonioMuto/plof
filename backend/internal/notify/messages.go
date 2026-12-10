package notify

import (
	"fmt"
	"strings"
)

// Tipi di notifica. Il client riceve kind e dati e apre la schermata giusta; il testo lo compone
// il server nella lingua dell'interfaccia (spec §4.5).
const (
	KindTurn           = "turn"            // tocca a te
	KindInvite         = "invite"          // un amico ti ha sfidato (ha giocato il round 1)
	KindTurnReminder   = "turn_reminder"   // 24 ore alla scadenza
	KindTurnLastCall   = "turn_last_call"  // 2 ore alla scadenza
	KindResult         = "result"          // match concluso
	KindExpiredWin     = "expired_win"     // l'avversario non ha giocato in tempo
	KindExpiredLoss    = "expired_loss"    // non hai giocato in tempo
	KindDailyPrize     = "daily_prize"     // premio della sfida di ieri
	KindFriendRequest  = "friend_request"  // richiesta di amicizia
	KindFriendAccepted = "friend_accepted" // richiesta accettata
	KindLevelUp        = "level_up"        // nuovo livello
	KindAchievement    = "achievement"     // obiettivo sbloccato
)

// pref è la preferenza che controlla ciascun tipo (colonna di notify_prefs).
var pref = map[string]string{
	KindTurn: "turns", KindTurnReminder: "turns", KindTurnLastCall: "turns",
	KindInvite: "invites",
	KindResult: "results", KindExpiredWin: "results", KindExpiredLoss: "results",
	KindDailyPrize:    "daily",
	KindFriendRequest: "social", KindFriendAccepted: "social",
	KindLevelUp: "results", KindAchievement: "results",
}

type text struct{ title, body string }

// testi: {chiave} viene sostituita con il valore dei dati.
var texts = map[string]map[string]text{
	"it": {
		KindTurn:             {"Tocca a te!", "{opponent} ha giocato: ora tocca a te nel round {round}."},
		KindInvite:           {"Nuova sfida", "{opponent} ti ha sfidato a Plof!"},
		KindTurnReminder:     {"Il tuo turno scade domani", "La partita con {opponent} ti aspetta: hai ancora 24 ore."},
		KindTurnLastCall:     {"Ultime 2 ore!", "Gioca il tuo turno con {opponent} o perderai il match."},
		KindResult + ":win":  {"Hai vinto!", "Hai battuto {opponent} {won}-{lost}."},
		KindResult + ":loss": {"Match concluso", "{opponent} ha vinto {lost}-{won}. Rivincita?"},
		KindResult + ":draw": {"Pareggio!", "Con {opponent} finisce {won}-{lost}."},
		KindExpiredWin:       {"Vittoria a tavolino", "{opponent} non ha giocato in tempo: il match è tuo."},
		KindExpiredLoss:      {"Match perso", "Il tempo per giocare con {opponent} è scaduto."},
		KindDailyPrize:       {"Sfida di ieri: sei {rank}°!", "Hai vinto {rubies} rubini."},
		KindFriendRequest:    {"Richiesta di amicizia", "{opponent} vuole essere tuo amico."},
		KindFriendAccepted:   {"Nuovo amico", "{opponent} ha accettato la tua richiesta."},
		KindLevelUp:          {"Livello {level}!", "Sei salito di livello: +{rubies} rubini."},
		KindAchievement:      {"Obiettivo sbloccato!", "Hai guadagnato {rubies} rubini: guarda il tuo profilo."},
	},
	"en": {
		KindTurn:             {"Your turn!", "{opponent} has played: it's your turn in round {round}."},
		KindInvite:           {"New challenge", "{opponent} challenged you to Plof!"},
		KindTurnReminder:     {"Your turn ends tomorrow", "Your game with {opponent} is waiting: 24 hours left."},
		KindTurnLastCall:     {"Last 2 hours!", "Play your turn with {opponent} or you'll lose the match."},
		KindResult + ":win":  {"You won!", "You beat {opponent} {won}-{lost}."},
		KindResult + ":loss": {"Match over", "{opponent} won {lost}-{won}. Rematch?"},
		KindResult + ":draw": {"It's a draw!", "{won}-{lost} with {opponent}."},
		KindExpiredWin:       {"Win by timeout", "{opponent} didn't play in time: the match is yours."},
		KindExpiredLoss:      {"Match lost", "Time ran out for your game with {opponent}."},
		KindDailyPrize:       {"Yesterday's challenge: you placed #{rank}!", "You won {rubies} rubies."},
		KindFriendRequest:    {"Friend request", "{opponent} wants to be your friend."},
		KindFriendAccepted:   {"New friend", "{opponent} accepted your request."},
		KindLevelUp:          {"Level {level}!", "You levelled up: +{rubies} rubies."},
		KindAchievement:      {"Achievement unlocked!", "You earned {rubies} rubies: check your profile."},
	},
}

// compose restituisce titolo e testo nella lingua indicata (inglese se manca).
func compose(lang, kind string, data map[string]string) (string, string) {
	key := kind
	if kind == KindResult {
		key += ":" + data["result"]
	}
	t, ok := texts[lang][key]
	if !ok {
		t, ok = texts["en"][key]
	}
	if !ok {
		return "Plof!", ""
	}
	return fill(t.title, data), fill(t.body, data)
}

func fill(s string, data map[string]string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(s, '{')
		j := strings.IndexByte(s, '}')
		if i < 0 || j < i {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i])
		b.WriteString(data[s[i+1:j]])
		s = s[j+1:]
	}
}

// Data costruisce i dati di una notifica (FCM vuole solo stringhe).
func Data(kv ...any) map[string]string {
	m := make(map[string]string, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		m[fmt.Sprint(kv[i])] = fmt.Sprint(kv[i+1])
	}
	return m
}
