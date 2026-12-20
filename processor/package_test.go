package processor

import (
	"archive/zip"
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Synthetic packages: every id, name and value below is made up.

type entry struct{ name, body string }

func zipOf(t *testing.T, entries []entry) (r *bytes.Reader, size int64) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		method := zip.Deflate
		if strings.HasSuffix(e.name, "/") {
			method = zip.Store
		}
		w, err := zw.CreateHeader(&zip.FileHeader{Name: e.name, Method: method})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes()), int64(buf.Len())
}

func processWith(t *testing.T, entries []entry, opts Options) *Result {
	t.Helper()
	r, size := zipOf(t, entries)
	opts.PackageID = "pkg-test"
	res, err := Process(t.Context(), r, size, opts)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// ts is an analytics timestamp value, which keeps its own quotes.
func ts(s string) string { return `"\"` + s + `\""` }

// event is one activity line from key and raw JSON value pairs.
func event(eventType string, kv ...string) string {
	parts := []string{`"event_type":"` + eventType + `"`}
	for pair := range slices.Chunk(kv, 2) {
		parts = append(parts, `"`+pair[0]+`":`+pair[1])
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func lines(ls ...string) string { return strings.Join(ls, "\n") + "\n" }

type folders struct{ account, messages, servers, activity string }

var english = folders{"Account", "Messages", "Servers", "Activity"}

const (
	ownerID   = "100000000000000001"
	friend    = "200000000000000002"
	stranger  = "200000000000000009"
	guildOne  = "300000000000000001"
	guildTwo  = "300000000000000002"
	dmFriend  = "400000000000000001"
	dmOther   = "400000000000000002"
	general   = "400000000000000003"
	unindexed = "400000000000000004"
	group     = "400000000000000005"
	noMsgs    = "400000000000000007"
	news      = "400000000000000008"
	pairGroup = "400000000000000009"
	bareGroup = "400000000000000010"
	app       = "600000000000000001"
	voiceChan = "700000000000000001"
	// Channels and a guild the export lacks, known from `send_message`.
	deleted   = "400000000000000011"
	elsewhere = "400000000000000012"
	leftGroup = "400000000000000013"
	guildGone = "300000000000000003"
)

// sent is a `send_message` with a message id made at 2021-04-06T15:00:00Z,
// plus minutes.
func sent(channel, server string, minutes int) string {
	kv := []string{"channel", `"` + channel + `"`, "message_id", `"` + strconv.Itoa(829007541043200000+minutes*60_000<<22) + `"`}
	if server != "" {
		kv = append(kv, "server", `"`+server+`"`)
	}
	return event("send_message", kv...)
}

var userJSON = `{
  "id": "` + ownerID + `", "username": "owner_user", "global_name": "Owner Name",
  "email": "owner@example.invalid", "avatar_hash": "a_ownerhash",
  "relationships": [
    {"id": "` + friend + `", "type": 1, "nickname": null,
     "user": {"id": "` + friend + `", "username": "friend_one", "global_name": "Friend One", "avatar": "friendhash", "discriminator": "0"}},
    {"id": "200000000000000003", "type": 1, "nickname": null,
     "user": {"id": "200000000000000003", "username": "friend_two", "global_name": null, "avatar": null, "discriminator": "0"}}
  ]
}`

var paymentsJSON = `{"records": [
  {"id": "p1", "status": 1, "currency": "usd", "amount": 999, "created_at": "2022-03-04T05:06:07.000000+00:00", "description": "Nitro"},
  {"id": "p2", "status": 3, "currency": "usd", "amount": 999, "created_at": "2022-04-04T05:06:07.000000+00:00", "description": "Refunded"},
  {"id": "p3", "status": 1, "currency": "discord_orb", "amount": 700, "created_at": "2022-05-04T05:06:07.000000+00:00", "description": "Orbs"},
  {"id": "p4", "status": 1, "currency": "eur", "amount": 4.5, "created_at": "2022-12-31T23:59:59+00:00", "description": "Boost"}
]}`

func messages(timestamps ...string) string {
	ms := make([]string, 0, len(timestamps))
	for i, t := range timestamps {
		ms = append(ms, fmt.Sprintf(`{"ID": %d, "Timestamp": %q, "Contents": "text", "Attachments": ""}`, i+1, t))
	}
	return "[" + strings.Join(ms, ", ") + "]"
}

func channelFolder(l folders, id, channelJSON, messagesJSON string) []entry {
	dir := l.messages + "/c" + id + "/"
	es := []entry{{dir, ""}, {dir + "channel.json", channelJSON}}
	if messagesJSON != "" {
		es = append(es, entry{dir + "messages.json", messagesJSON})
	}
	return es
}

func dmChannel(id string, recipients ...string) string {
	return `{"id": "` + id + `", "type": 1, "recipients": ["` + strings.Join(recipients, `", "`) + `"]}`
}

// groupChannel is a group DM typed as real exports type it, `"GROUP_DM"`, or
// as synthetic ones do, `3`. typ and name are raw JSON, and a group given no
// recipients is written without the key, as real exports write some groups.
func groupChannel(id, typ, name string, recipients ...string) string {
	c := `{"id": "` + id + `", "type": ` + typ + `, "name": ` + name
	if len(recipients) > 0 {
		c += `, "recipients": ["` + strings.Join(recipients, `", "`) + `"]`
	}
	return c + "}"
}

func guildChannel(id, guild string) string {
	return `{"id": "` + id + `", "type": 0, "name": "chan", "guild": {"id": "` + guild + `", "name": "Guild"}}`
}

var activityLines = lines(
	event("session_start", "timestamp", ts("2021-04-06T10:00:30.123Z"), "os", `"Windows"`),
	event("session_start", "timestamp", ts("2021-04-06T10:05:00.000Z")),
	event("session_end", "timestamp", ts("2021-04-06T11:30:59.999Z"), "os", `"Windows"`),
	event("app_opened", "timestamp", ts("2021-04-06T10:00:00.000Z"), "os", `"Windows"`),
	event("app_opened", "timestamp", ts("2021-04-06T23:59:59.999Z"), "os", `"Windows"`),
	event("app_opened", "timestamp", ts("2021-04-07T00:00:00.000Z"), "os", `"Android"`),
	event("app_opened", "timestamp", ts("2021-04-07T00:00:00.000Z")),
	event("add_reaction", "timestamp", ts("2021-04-06T08:00:00.000Z"), "user_id", `"`+ownerID+`"`,
		"channel_id", `"`+general+`"`, "emoji_name", `"thumbsup"`),
	event("add_reaction", "timestamp", ts("2021-04-06T08:01:00.000Z"), "user_id", `"`+ownerID+`"`,
		"channel_id", `"`+general+`"`, "emoji_name", `"custom_emoji"`, "emoji_id", `"500000000000000001"`),
	event("guild_joined", "timestamp", ts("2021-04-06T08:15:00.000Z"), "guild_id", `"`+guildTwo+`"`),
	event("application_command_used", "timestamp", ts("2021-04-06T09:00:00.000Z"),
		"application_id", `"`+app+`"`, "guild_id", `"`+guildOne+`"`),
	event("application_command_used", "timestamp", ts("2021-04-06T09:00:00.000Z"),
		"application_id", `"-1"`, "guild_id", `"`+guildOne+`"`),
	event("application_command_used", "timestamp", ts("2021-04-06T09:00:00.000Z"), "application_id", `"`+app+`"`),
	event("join_voice_channel", "timestamp", ts("2021-04-06T20:00:00.000Z"),
		"client_track_timestamp", ts("2021-04-06T20:01:00.000Z"), "channel_id", `"`+voiceChan+`"`, "guild_id", `"`+guildOne+`"`),
	event("leave_voice_channel", "timestamp", ts("2021-04-06T20:45:00.000Z"),
		"client_track_timestamp", `"null"`, "channel_id", `"`+voiceChan+`"`, "guild_id", `"`+guildOne+`"`),
	event("email_opened", "timestamp", ts("2021-04-06T09:00:00.000Z")),
	event("oauth2_authorize_accepted", "timestamp", ts("2021-04-06T09:00:00.000Z"), "application_id", `"`+app+`"`),
	event("notification_clicked", "timestamp", ts("2021-04-06T09:00:00.000Z")),
	event("voice_message_recorded", "timestamp", ts("2021-04-06T09:00:00.000Z")),
	event("app_native_crash", "timestamp", ts("2021-04-06T09:00:00.000Z")),
	event("app_crashed", "timestamp", ts("2021-04-06T09:30:00.000Z")),
	event("channel_opened", "timestamp", ts("2021-04-06T08:30:00.000Z"), "channel_id", `"`+general+`"`, "guild_id", `"`+guildOne+`"`, "guild_size_total", `"40"`),
	event("channel_opened", "timestamp", ts("2021-04-06T23:59:00.000Z"), "channel_id", `"`+general+`"`, "guild_id", `"`+guildOne+`"`, "guild_size_total", `"42"`),
	event("channel_opened", "timestamp", ts("2021-04-06T12:00:00.000Z"), "channel_id", `"`+general+`"`, "guild_id", `"`+guildOne+`"`, "guild_size_total", `"41"`),
	event("channel_opened", "timestamp", ts("2021-04-06T09:00:00.000Z")),
	event("channel_opened", "timestamp", ts("2021-04-06T09:00:00.000Z"), "channel_id", `"`+dmFriend+`"`),
	event("some_unused_event", "timestamp", ts("2021-04-06T09:00:00.000Z")),
	`{"no_event_type": true}`,
	// The export counts the messages of every channel it has a folder for,
	// those the index leaves out included. Exports repeat some lines.
	sent(unindexed, guildOne, 0),
	sent(deleted, guildOne, 0),
	sent(deleted, guildOne, 30),
	sent(deleted, guildOne, 30),
	sent(elsewhere, guildGone, 11*60),
	sent(leftGroup, "", 45),
)

// fullPackage is a package with every section, in the given folders.
func fullPackage(l folders) []entry {
	return slices.Concat([]entry{
		{l.account + "/", ""},
		{l.account + "/user.json", userJSON},
		{l.account + "/user_data_exports/discord_billing/payments.json", paymentsJSON},
		// Another user.json deeper down must not be taken for the owner's.
		{"Activities/Activities_1/users/user.json", `{"id": "1"}`},
		{l.servers + "/index.json", `{"` + guildOne + `": "Guild One", "` + guildTwo + `": "Guild Two"}`},
		{l.servers + "/" + guildOne + "/guild.json", `{"id": "` + guildOne + `", "name": "Guild One"}`},
		{l.messages + "/index.json", `{
			"` + dmFriend + `": "Direct Message with friend_one#0000",
			"` + dmOther + `": "Direct Message with stranger",
			"` + general + `": "general",
			"` + group + `": "Group Chat",
			"` + pairGroup + `": "Unnamed Group",
			"` + bareGroup + `": "Unnamed Group",
			"` + news + `": "news#0000-old",
			"400000000000000006": null}`},
	},
		channelFolder(l, dmFriend, dmChannel(dmFriend, ownerID, friend),
			messages("2021-04-06 12:34:56", "2021-04-06 12:59:59", "2021-04-06 13:00:00")),
		channelFolder(l, dmOther, dmChannel(dmOther, stranger, ownerID), messages("2021-04-07 00:00:00")),
		channelFolder(l, general, guildChannel(general, guildOne),
			messages("2021-04-06 23:59:59.500", "2021-04-06 23:00:00.000")),
		channelFolder(l, unindexed, guildChannel(unindexed, guildOne),
			messages("2021-04-06 01:00:00", "2021-04-06 01:00:00", "2021-04-06 01:00:00", "2021-04-06 01:00:00", "2021-04-06 01:00:00")),
		// Exports write a deleted account's id as "Deleted User", and a group
		// of two is still a group, not a DM.
		channelFolder(l, group, groupChannel(group, `"GROUP_DM"`, `"Group Chat"`, ownerID, friend, "Deleted User"),
			messages("2021-04-06 12:00:00")),
		channelFolder(l, pairGroup, groupChannel(pairGroup, "3", "null", stranger, ownerID),
			messages("2021-04-07 10:00:00", "2021-04-07 10:30:00")),
		channelFolder(l, bareGroup, groupChannel(bareGroup, `"GROUP_DM"`, "null"), messages("2021-04-08 09:00:00")),
		channelFolder(l, noMsgs, guildChannel(noMsgs, guildOne), ""),
		channelFolder(l, news, guildChannel(news, guildTwo), messages("2021-04-06 12:00:00")),
		[]entry{
			{l.activity + "/", ""},
			{l.activity + "/analytics/events-2021-00000-of-00001.json", activityLines},
			{l.activity + "/tns/events-2021-00000-of-00001.json", lines(event("app_opened", "timestamp", ts("2020-01-01T00:00:00.000Z"), "os", `"tns"`))},
		},
	)
}

func ptr[S ~string](s *S) string {
	if s == nil {
		return "NULL"
	}
	return string(*s)
}

func amount(a Amount) string {
	switch a.Kind {
	case AmountInt:
		return strconv.FormatInt(a.Int, 10)
	case AmountFloat:
		return strconv.FormatFloat(a.Float, 'g', -1, 64)
	case AmountText:
		return a.Text
	case AmountNull:
	}
	return "NULL"
}

// tables formats every row of the model, each table sorted.
func tables(m *Model) map[string][]string {
	out := map[string][]string{}
	add := func(table, row string) { out[table] = append(out[table], row) }
	for _, r := range m.Activity {
		add("activity", fmt.Sprintf("%s|%s|%d|%d|%s|%s|%s|%s|%s", r.EventName, r.Day, r.Hour, r.OccurrenceCount,
			ptr(r.ChannelID), ptr(r.GuildID), ptr(r.UserID), ptr(r.ExtraField1), ptr(r.ExtraField2)))
	}
	for _, r := range m.DMChannels {
		add("dm_channels_data", fmt.Sprintf("%s|%s|%s|%s|%s|%d|%d|%v", r.ChannelID, ptr(r.DMUserID), r.UserName,
			ptr(r.DisplayName), ptr(r.UserAvatarURL), r.TotalMessageCount, r.TotalVoiceChannelDuration, r.SentimentScore))
	}
	for _, r := range m.GuildChannels {
		add("guild_channels_data", fmt.Sprintf("%s|%s|%s|%d|%d|%v", r.ChannelID, ptr(r.GuildID), r.ChannelName,
			r.TotalMessageCount, r.TotalVoiceChannelDuration, r.FromActivity))
	}
	for _, r := range m.GroupDMChannels {
		add("group_dm_channels_data", fmt.Sprintf("%s|%s|%d|%d", r.ChannelID, ptr(r.ChannelName), r.MemberCount, r.TotalMessageCount))
	}
	for _, r := range m.GroupDMMembers {
		add("group_dm_members", fmt.Sprintf("%s|%s|%s|%s|%s", r.ChannelID, r.UserID, ptr(r.UserName),
			ptr(r.DisplayName), ptr(r.UserAvatarURL)))
	}
	for _, r := range m.Guilds {
		members := "NULL"
		if r.MemberCount != nil {
			members = strconv.FormatInt(*r.MemberCount, 10)
		}
		add("guilds", fmt.Sprintf("%s|%s|%d|%s|%v", r.GuildID, ptr(r.GuildName), r.TotalMessageCount, members, r.FromActivity))
	}
	for _, r := range m.Payments {
		add("payments", fmt.Sprintf("%s|%s|%s|%s|%s", ptr(r.PaymentID), r.PaymentDate, amount(r.Amount), ptr(r.Currency), ptr(r.Description)))
	}
	for _, r := range m.Sessions {
		add("sessions", fmt.Sprintf("%d|%.1f|%.1f|%s", r.DurationMins, r.StartedDate, r.EndedDate, ptr(r.DeviceOS)))
	}
	for _, r := range m.VoiceSessions {
		add("voice_sessions", fmt.Sprintf("%s|%s|%d|%.1f|%.1f", r.ChannelID, ptr(r.GuildID), r.DurationMins, r.StartedDate, r.EndedDate))
	}
	p := m.Package
	add("package_data", fmt.Sprintf("%s|%s|%s|%s|%s|%s|%v|%s|%v", p.PackageID, p.PackageVersion, p.OwnerID, p.OwnerName,
		ptr(p.OwnerDisplayName), ptr(p.OwnerAvatarURL), p.IsPartial, ptr(p.ActivityStream), p.HasAccount))
	for _, rows := range out {
		slices.Sort(rows)
	}
	return out
}

func sorted(rows ...string) []string {
	slices.Sort(rows)
	return rows
}

var messageSentRows = []string{
	"message_sent|2021-04-06|12|2|" + dmFriend + "|NULL|NULL|NULL|NULL",
	"message_sent|2021-04-06|13|1|" + dmFriend + "|NULL|NULL|NULL|NULL",
	"message_sent|2021-04-07|0|1|" + dmOther + "|NULL|NULL|NULL|NULL",
	"message_sent|2021-04-06|23|2|" + general + "|" + guildOne + "|NULL|NULL|NULL",
	"message_sent|2021-04-06|12|1|" + news + "|" + guildTwo + "|NULL|NULL|NULL",
	"message_sent|2021-04-06|12|1|" + group + "|NULL|NULL|NULL|NULL",
	"message_sent|2021-04-07|10|2|" + pairGroup + "|NULL|NULL|NULL|NULL",
	"message_sent|2021-04-08|9|1|" + bareGroup + "|NULL|NULL|NULL|NULL",
	"message_sent|2021-04-06|15|2|" + deleted + "|" + guildOne + "|NULL|NULL|NULL",
	"message_sent|2021-04-07|2|1|" + elsewhere + "|" + guildGone + "|NULL|NULL|NULL",
	"message_sent|2021-04-06|15|1|" + leftGroup + "|NULL|NULL|NULL|NULL",
}

var eventRows = []string{
	"guild_joined|2021-04-06|8|1|NULL|" + guildTwo + "|NULL|NULL|NULL",
	"application_command_used|2021-04-06|0|1|NULL|" + guildOne + "|" + app + "|NULL|NULL",
	// is_custom is always '0', as in the reference.
	"add_reaction|2021-04-06|0|1|" + general + "|NULL|NULL|custom_emoji|0",
	"add_reaction|2021-04-06|0|1|" + general + "|NULL|NULL|thumbsup|0",
	"app_opened|2021-04-06|0|2|NULL|NULL|NULL|Windows|NULL",
	"app_opened|2021-04-07|0|1|NULL|NULL|NULL|Android|NULL",
	"channel_opened|2021-04-06|0|3|" + general + "|NULL|NULL|NULL|NULL",
	"email_opened|2021-04-06|0|1|NULL|NULL|NULL|NULL|NULL",
	"app_crashed|2021-04-06|0|2|NULL|NULL|NULL|NULL|NULL",
	"oauth2_authorize_accepted|2021-04-06|0|1|NULL|NULL|NULL|NULL|NULL",
	"notification_clicked|2021-04-06|0|1|NULL|NULL|NULL|NULL|NULL",
	"voice_message_recorded|2021-04-06|0|1|NULL|NULL|NULL|NULL|NULL",
}

func fullTables() map[string][]string {
	return map[string][]string{
		"activity": sorted(append(slices.Clone(messageSentRows), eventRows...)...),
		"dm_channels_data": sorted(
			dmFriend+"|"+friend+"|friend_one|Friend One|https://cdn.discordapp.com/avatars/"+friend+"/friendhash.jpg|3|0|0.5",
			dmOther+"|"+stranger+"|stranger|NULL|NULL|1|0|0.5",
		),
		"guild_channels_data": sorted(
			general+"|"+guildOne+"|general|2|0|false",
			// The cut drops the last five characters wherever "#0000" is.
			news+"|"+guildTwo+"|news#000|1|0|false",
			deleted+"|"+guildOne+"|deleted-channel|2|0|true",
			elsewhere+"|"+guildGone+"|deleted-channel|1|0|true",
		),
		// An unnamed group has no name, whatever the index calls it.
		"group_dm_channels_data": sorted(group+"|Group Chat|2|1", pairGroup+"|NULL|1|2", bareGroup+"|NULL|0|1"),
		"group_dm_members": sorted(
			group+"|"+friend+"|friend_one|Friend One|https://cdn.discordapp.com/avatars/"+friend+"/friendhash.jpg",
			// Not a friend: the name of the owner's DM with them.
			pairGroup+"|"+stranger+"|stranger|NULL|NULL",
		),
		// Guild One counts the channel missing from the index and the deleted
		// one, and has the member count of its latest opening, not of its
		// last line.
		"guilds": sorted(
			guildOne+"|Guild One|9|42|false", guildTwo+"|Guild Two|1|NULL|false",
			guildGone+"|Unknown server|1|NULL|true",
		),
		"payments":       sorted("p1|2022-03-04|999|usd|Nitro", "p4|2022-12-31|4.5|eur|Boost"),
		"sessions":       {"90|1617703200.0|1617708600.0|Windows"},
		"voice_sessions": {voiceChan + "|" + guildOne + "|44|1617739260.0|1617741900.0"},
		"package_data": {"pkg-test|" + PackageVersion + "|" + ownerID + "|owner_user|Owner Name|https://cdn.discordapp.com/avatars/" +
			ownerID + "/a_ownerhash.gif|false|analytics|true"},
	}
}

func diffTables(t *testing.T, got, want map[string][]string) {
	t.Helper()
	for table, w := range want {
		if g := got[table]; !reflect.DeepEqual(g, w) {
			t.Errorf("%s:\ngot  %q\nwant %q", table, g, w)
		}
	}
	for table := range got {
		if _, ok := want[table]; !ok {
			t.Errorf("unexpected table %s: %q", table, got[table])
		}
	}
}

func TestFullPackage(t *testing.T) {
	var mu sync.Mutex
	var done, total int64
	progress := func(d, all int64) {
		mu.Lock()
		defer mu.Unlock()
		done, total = max(done, d), all
	}
	res := processWith(t, fullPackage(english), Options{Workers: 3, Progress: progress})
	diffTables(t, tables(res.Model), fullTables())
	// A read that skips the count would leave the app's percentage short.
	if done != total || total == 0 {
		t.Errorf("progress ends at %d of %d bytes", done, total)
	}
	if len(res.Report.Issues) != 0 || len(res.Report.MissingFiles) != 0 {
		t.Errorf("report: issues %+v, missing %+v", res.Report.Issues, res.Report.MissingFiles)
	}
	wantInputs := Inputs{
		User:          "Account/user.json",
		Activity:      "Activity/analytics/events-*-*-of-*.json",
		ServersIndex:  "Servers/index.json",
		MessagesIndex: "Messages/index.json",
		Payments:      "Account/user_data_exports/discord_billing/payments.json",
	}
	if res.Report.Inputs != wantInputs {
		t.Errorf("inputs = %+v", res.Report.Inputs)
	}
}

func without(es []entry, prefixes ...string) []entry {
	return slices.DeleteFunc(slices.Clone(es), func(e entry) bool {
		return slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(e.name, p) })
	})
}
