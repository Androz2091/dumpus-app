package processor

import (
	"cmp"
	"maps"
	"slices"
)

// buildModel fills the tables in the reference's order; rows within a table
// can come in another order, which only changes their rowids.
func buildModel(packageID string, own owner, rels []relationship, pf *packageFiles, act *activityAgg, stream *ActivityStream, skipped, hasAccount bool) *Model {
	m := &Model{}

	friends := make(map[string]relationship, len(rels))
	for _, r := range rels {
		if _, seen := friends[r.id]; !seen {
			friends[r.id] = r
		}
	}

	// DMs come before guild channels, then group DMs. A channel missing from
	// the messages index is dropped from its table, with its messages. The
	// other channels, those of servers the owner left, which exports write
	// without their server, have no page, but their messages were sent all the
	// same.
	ordered := make([]*channelResult, 0, len(pf.channels))
	for _, kind := range []channelKind{channelDM, channelGuild, channelGroupDM, channelOther} {
		for i := range pf.channels {
			if pf.channels[i].kind == kind {
				ordered = append(ordered, &pf.channels[i])
			}
		}
	}
	var groups []*channelResult
	for _, c := range ordered {
		name, ok := pf.labels[c.channelID]
		if !ok {
			continue
		}
		var guildID *string
		switch c.kind {
		case channelDM:
			row := DMChannel{
				ChannelID:         c.channelID,
				DMUserID:          c.dmUserID,
				UserName:          name,
				TotalMessageCount: c.total,
				SentimentScore:    0.5,
			}
			if c.dmUserID != nil {
				if f, ok := friends[*c.dmUserID]; ok {
					row.DisplayName, row.UserAvatarURL = f.displayName, f.avatarURL
				}
			}
			m.DMChannels = append(m.DMChannels, row)
		case channelGuild:
			guildID = c.guildID
			m.GuildChannels = append(m.GuildChannels, GuildChannel{
				ChannelID:         c.channelID,
				GuildID:           c.guildID,
				ChannelName:       name,
				TotalMessageCount: c.total,
			})
		case channelGroupDM:
			m.GroupDMChannels = append(m.GroupDMChannels, GroupDMChannel{
				ChannelID:         c.channelID,
				ChannelName:       c.group.name,
				MemberCount:       c.group.memberCount,
				TotalMessageCount: c.total,
			})
			groups = append(groups, c)
		case channelOther:
			// No row of its own, only its messages.
		}
		for _, hour := range slices.Sorted(maps.Keys(c.hours)) {
			day, h := hourParts(hour)
			m.Activity = append(m.Activity, Activity{
				EventName: "message_sent", Day: day, Hour: h, OccurrenceCount: c.hours[hour],
				ChannelID: new(c.channelID), GuildID: guildID,
			})
		}
	}
	m.GroupDMMembers = groupMembers(groups, friends, m.DMChannels)

	// A guild's total counts every channel of it that had messages, those
	// dropped above included.
	totals := map[string]int64{}
	for _, c := range pf.channels {
		if c.kind == channelGuild && c.guildID != nil {
			totals[*c.guildID] += c.total
		}
	}

	// A channel the export lacks, most likely deleted, has its messages
	// counted from its `send_message` events, and a page when it was in a
	// guild. Those of a DM or a group only count in the totals.
	sentGuilds := map[string]bool{}
	for _, c := range sentChannels(act) {
		var guildID *string
		if c.server != "" {
			sentGuilds[c.server] = true
			guildID = new(c.server)
			m.GuildChannels = append(m.GuildChannels, GuildChannel{
				ChannelID:         c.id,
				GuildID:           guildID,
				ChannelName:       deletedChannelName,
				TotalMessageCount: c.total,
				FromActivity:      true,
			})
			totals[c.server] += c.total
		}
		for _, hour := range slices.Sorted(maps.Keys(c.hours)) {
			day, h := hourParts(hour)
			m.Activity = append(m.Activity, Activity{
				EventName: "message_sent", Day: day, Hour: h, OccurrenceCount: c.hours[hour],
				ChannelID: new(c.id), GuildID: guildID,
			})
		}
	}

	members := make(map[string]*int64, len(act.guildSizes))
	for id, s := range act.guildSizes {
		members[act.names.str(id)] = &s.members
	}
	indexed := make(map[string]bool, len(pf.guilds))
	for _, g := range pf.guilds {
		indexed[g.id] = true
		m.Guilds = append(m.Guilds, Guild{GuildID: g.id, GuildName: g.name, TotalMessageCount: totals[g.id], MemberCount: members[g.id]})
	}
	// A guild known only from those events, which the owner left or which
	// was deleted, gets a row of its own.
	for _, id := range slices.Sorted(maps.Keys(sentGuilds)) {
		if !indexed[id] {
			m.Guilds = append(m.Guilds, Guild{GuildID: id, GuildName: new(unknownServerName), TotalMessageCount: totals[id], MemberCount: members[id], FromActivity: true})
		}
	}

	m.Payments = pf.payments
	m.VoiceSessions = buildVoiceSessions(act.voice, act.names)
	m.Sessions = buildSessions(act.sessions, act.names)
	pages := make(map[string]bool, len(m.GuildChannels))
	for _, c := range m.GuildChannels {
		pages[c.ChannelID] = true
	}
	m.Activity = append(m.Activity, activityRows(act, pages)...)

	isPartial := stream == nil || !act.usable || !pf.serversIndexRead || !pf.messagesIndexRead || skipped
	m.Package = PackageData{
		PackageID:        packageID,
		PackageVersion:   PackageVersion,
		OwnerID:          own.id,
		OwnerName:        own.username,
		OwnerDisplayName: own.displayName,
		OwnerAvatarURL:   own.avatarURL,
		IsPartial:        isPartial,
		ActivityStream:   stream,
		HasAccount:       hasAccount,
	}
	return m
}

// The names of the rows counted from activity, which the app shows as they are
// in versions before 0.5.0; later versions show their own.
const (
	deletedChannelName = "deleted-channel"
	unknownServerName  = "Unknown server"
)

// sentChannel is a channel the export lacks, with the messages counted from
// its `send_message` events.
type sentChannel struct {
	id, server string // server is "" for a DM or a group
	hours      map[int64]int64
	total      int64
}

// sentChannels gathers the messages of act.sent by channel, ordered by id. A
// message is counted in the hour its id was made.
func sentChannels(act *activityAgg) []*sentChannel {
	byID := map[string]*sentChannel{}
	for _, msg := range act.sent {
		id := act.names.str(msg.channel)
		c := byID[id]
		if c == nil {
			c = &sentChannel{id: id, hours: map[int64]int64{}}
			byID[id] = c
		}
		if c.server == "" && msg.server != 0 {
			c.server = act.names.str(msg.server)
		}
		c.hours[snowflakeHour(msg.id)]++
		c.total++
	}
	return slices.SortedFunc(maps.Values(byID), func(a, b *sentChannel) int { return cmp.Compare(a.id, b.id) })
}

// discordEpochMS is the Unix time, in milliseconds, of a snowflake's 0.
const discordEpochMS = 1420070400000

// snowflakeHour is the hour since the epoch, in UTC, in which Discord made id.
func snowflakeHour(id uint64) int64 {
	ms := int64(id>>22) + discordEpochMS
	return floorDiv(ms, secondsPerHour*1000)
}

// groupMembers gives a friend their username, display name and avatar, the
// last two as a DM gets them, and anyone else the name of the owner's DM with
// them, when there is one: the export names nobody else.
func groupMembers(groups []*channelResult, friends map[string]relationship, dms []DMChannel) []GroupDMMember {
	dmNames := make(map[string]string, len(dms))
	for _, d := range dms {
		if d.DMUserID == nil {
			continue
		}
		if _, seen := dmNames[*d.DMUserID]; !seen {
			dmNames[*d.DMUserID] = d.UserName
		}
	}
	var rows []GroupDMMember
	for _, c := range groups {
		for _, id := range c.group.memberIDs {
			row := GroupDMMember{ChannelID: c.channelID, UserID: id}
			if f, ok := friends[id]; ok {
				row.UserName, row.DisplayName, row.UserAvatarURL = f.username, f.displayName, f.avatarURL
			}
			if name, ok := dmNames[id]; ok && row.UserName == nil {
				row.UserName = &name
			}
			rows = append(rows, row)
		}
	}
	return rows
}

// The app shows `channel_opened` counts only on a guild channel's page, and
// keeping every channel opened would more than double a package's `activity`
// rows.
func activityRows(a *activityAgg, channelPages map[string]bool) []Activity {
	var rows []Activity

	n := a.names
	// Rows are sorted by their strings, not their ids, which depend on which
	// worker met a string first.
	name := func(id uint32) string {
		if id == 0 {
			return ""
		}
		return n.str(id)
	}
	for _, k := range slices.SortedFunc(maps.Keys(a.guildJoined), func(x, y guildHourKey) int {
		return cmp.Or(compareBool(x.guild == 0, y.guild == 0), cmp.Compare(name(x.guild), name(y.guild)), cmp.Compare(x.hour, y.hour))
	}) {
		day, h := hourParts(k.hour)
		rows = append(rows, Activity{EventName: "guild_joined", Day: day, Hour: h, OccurrenceCount: a.guildJoined[k], GuildID: n.ptr(k.guild)})
	}

	for _, k := range slices.SortedFunc(maps.Keys(a.appCommands), func(x, y appCommandKey) int {
		return cmp.Or(cmp.Compare(name(x.guild), name(y.guild)), cmp.Compare(name(x.app), name(y.app)), cmp.Compare(x.day, y.day))
	}) {
		rows = append(rows, Activity{
			EventName: "application_command_used", Day: dayString(k.day), OccurrenceCount: a.appCommands[k],
			GuildID: n.ptr(k.guild), UserID: n.ptr(k.app),
		})
	}

	for _, k := range slices.SortedFunc(maps.Keys(a.reactions), func(x, y reactionKey) int {
		return cmp.Or(cmp.Compare(name(x.channel), name(y.channel)), cmp.Compare(name(x.emoji), name(y.emoji)), cmp.Compare(x.day, y.day))
	}) {
		// The reference tests the first reaction's numpy bool with `is True`,
		// which never holds, so every reaction is stored as not custom.
		rows = append(rows, Activity{
			EventName: "add_reaction", Day: dayString(k.day), OccurrenceCount: a.reactions[k],
			ChannelID: n.ptr(k.channel), ExtraField1: n.ptr(k.emoji), ExtraField2: new("0"),
		})
	}

	for _, k := range slices.SortedFunc(maps.Keys(a.appOpened), func(x, y osDayKey) int {
		return cmp.Or(cmp.Compare(name(x.os), name(y.os)), cmp.Compare(x.day, y.day))
	}) {
		rows = append(rows, Activity{
			EventName: "app_opened", Day: dayString(k.day), OccurrenceCount: a.appOpened[k],
			ExtraField1: n.ptr(k.os),
		})
	}

	for _, k := range slices.SortedFunc(maps.Keys(a.channelOpened), func(x, y channelDayKey) int {
		return cmp.Or(cmp.Compare(name(x.channel), name(y.channel)), cmp.Compare(x.day, y.day))
	}) {
		if !channelPages[name(k.channel)] {
			continue
		}
		rows = append(rows, Activity{
			EventName: "channel_opened", Day: dayString(k.day), OccurrenceCount: a.channelOpened[k],
			ChannelID: n.ptr(k.channel),
		})
	}

	days := slices.SortedFunc(maps.Keys(a.daily), func(x, y dayKey) int {
		return cmp.Or(cmp.Compare(x.daily, y.daily), cmp.Compare(x.day, y.day))
	})
	for _, k := range days {
		rows = append(rows, Activity{EventName: dailyEvents[k.daily].name, Day: dayString(k.day), OccurrenceCount: a.daily[k]})
	}
	return rows
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}
