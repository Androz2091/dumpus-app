package processor

import (
	"bytes"
	"errors"
	"io"
	"strings"
)

type guildEntry struct {
	id   string
	name *string
}

func readServersIndex(data []byte, path string, iss *issues) ([]guildEntry, bool) {
	m, err := parseObject(data)
	if err != nil {
		iss.add(path, "", problemOf(err), 1)
		return nil, false
	}
	out := make([]guildEntry, 0, len(m.keys))
	for _, id := range m.keys {
		v := m.values[id]
		g := guildEntry{id: id}
		switch kindOf(v) {
		case kindString:
			s, _ := decodeString(v)
			g.name = &s
		case kindNull:
		case kindNumber:
			if n, _ := decodeNumber(v); n.isInt {
				g.name = new(itoa(n.i))
				break
			}
			fallthrough
		default:
			iss.add(path, "{guild_id}", ProblemWrongType, 1)
			continue
		}
		out = append(out, g)
	}
	return out, true
}

func readMessagesIndex(data []byte, path string, iss *issues) (map[string]string, bool) {
	m, err := parseObject(data)
	if err != nil {
		iss.add(path, "", problemOf(err), 1)
		return nil, false
	}
	out := make(map[string]string, len(m.keys))
	for _, id := range m.keys {
		v := m.values[id]
		switch kindOf(v) {
		case kindNull:
			continue
		case kindString:
		default:
			iss.add(path, "{channel_id}", ProblemWrongType, 1)
			continue
		}
		full, _ := decodeString(v)
		out[id] = channelName(full)
	}
	return out, true
}

// channelName renames an index label as the reference does, for guild channels
// too: 20 characters go with a "Direct Message with" prefix, and the last five
// whenever "#0000" appears anywhere in the name.
func channelName(full string) string {
	name := full
	if strings.HasPrefix(full, "Direct Message with") {
		name = pySlice(full, 20, len(full))
	}
	if strings.Contains(name, "#0000") {
		r := []rune(name)
		name = string(r[:max(len(r)-5, 0)])
	}
	return name
}

type channelKind uint8

const (
	channelDM channelKind = iota + 1
	channelGuild
	channelOther
	channelGroupDM
)

type channelResult struct {
	kind      channelKind
	channelID string
	// recipients are a DM's or a group's, nil for a DM's null one. Which is the
	// owner is known once every channel is read, see settle.
	recipients []*string
	dmUserID   *string
	guildID    *string
	group      groupDM
	total      int64
	hours      map[int64]int64 // message count per wall-clock hour
}

// groupDM is what a group DM's `channel.json` gives its rows.
type groupDM struct {
	name        *string  // nil when nobody named the group
	memberIDs   []string // the members with a user id, the owner left out
	memberCount int64    // the recipients but the owner, deleted accounts included
}

type channelInput struct {
	channelPath  string
	channel      members
	channelID    string
	messagesPath string
	messages     io.Reader
}

// A channel typed as a group DM is one, see groupType, and so is one with no
// type, no guild and a list of other than two recipients. Otherwise a channel
// with exactly two recipients is a DM, else one with a guild is a guild
// channel, else another, for eg. a channel of a server the owner left, and one
// whose recipients or guild can't be read is ignored. Its issues are only
// reported once `messages.json` is known to be well formed, which the
// reference reads first. err is a read error.
func readChannel(in *channelInput, iss *issues) (channelResult, error) {
	var found issues
	res := classifyChannel(in, &found)
	mc, problem, err := readMessages(in.messages, res.kind == channelDM)
	if err != nil || problem != "" {
		if problem != "" {
			iss.add(in.messagesPath, "", problem, 1)
		}
		return channelResult{}, err
	}
	iss.merge(found.m)
	if res.kind == 0 {
		return res, nil
	}
	iss.add(in.messagesPath, "[]", ProblemWrongType, mc.notObjects)
	iss.add(in.messagesPath, "Timestamp", ProblemMissing, mc.missingTS)
	iss.add(in.messagesPath, "Timestamp", ProblemWrongType, mc.wrongTS)
	iss.add(in.messagesPath, "Timestamp", ProblemUnparseable, mc.unparseable)
	iss.add(in.messagesPath, "Contents", ProblemMissing, mc.missingContents)
	if mc.mixed {
		iss.add(in.messagesPath, "Timestamp", ProblemMixedFormats, 1)
	}
	res.total, res.hours = mc.total, mc.hours
	return res, nil
}

func classifyChannel(in *channelInput, iss *issues) channelResult {
	res := channelResult{channelID: in.channelID}
	var recipients [][]byte
	listed := false
	if rv, has := in.channel.get("recipients"); has {
		switch kindOf(rv) {
		case kindArray:
			listed = true
			_ = eachElement(rv, func(v []byte) bool {
				recipients = append(recipients, v)
				return true
			})
		case kindNull:
			iss.add(in.channelPath, "recipients", ProblemNull, 1)
		default:
			iss.add(in.channelPath, "recipients", ProblemWrongType, 1)
		}
	}
	gv, hasGuild := in.channel.get("guild")
	group, typed := groupType(in.channel, in.channelPath, iss)
	if !typed {
		// This stands in for an export with no type, which hasn't been seen.
		// A channel of a server the owner left has no recipients, so it stays
		// another.
		group = listed && len(recipients) != 2 && !hasGuild
	}
	switch {
	case group:
		res.kind = channelGroupDM
		res.group.name, res.recipients = readGroupDM(in.channel, recipients, in.channelPath, iss)
	case len(recipients) == 2:
		values, ok := dmRecipients(recipients, in.channelPath, iss)
		if !ok {
			return res
		}
		res.kind, res.recipients = channelDM, values
	case hasGuild:
		gm, ok := guildOf(gv, in.channelPath, iss)
		if !ok {
			return res
		}
		res.kind, res.guildID = channelGuild, gm
	default:
		res.kind = channelOther
	}
	return res
}

// groupType reads a channel's `type`; typed is false when it is absent or null.
// A group DM is typed `GROUP_DM` in real exports, and 3 in synthetic ones,
// maybe older ones too, whatever its recipients: a group can list two, one or
// none.
func groupType(channel members, path string, iss *issues) (group, typed bool) {
	v, _ := channel.get("type")
	switch kindOf(v) {
	case kindInvalid, kindNull:
		return false, false
	case kindString:
		s, _ := decodeString(v)
		return s == "GROUP_DM", true
	case kindNumber:
		n, _ := decodeNumber(v)
		return n.isInt && n.i == 3, true
	default:
		iss.add(path, "type", ProblemWrongType, 1)
		return false, true
	}
}

// readGroupDM reads a group's name from `channel.json`, since the messages index
// gives every unnamed group the same placeholder, and an empty name is none.
// ids are the recipients that are strings, the owner and deleted accounts
// included.
func readGroupDM(channel members, recipients [][]byte, path string, iss *issues) (name *string, ids []*string) {
	switch s, present, ok := optionalString(channel, "name"); {
	case !ok:
		iss.add(path, "name", ProblemWrongType, 1)
	case present && s != "":
		name = &s
	}
	for _, v := range recipients {
		switch kindOf(v) {
		case kindString:
			id, _ := decodeString(v)
			ids = append(ids, &id)
		case kindNull:
			iss.add(path, "recipients[]", ProblemNull, 1)
		default:
			iss.add(path, "recipients[]", ProblemWrongType, 1)
		}
	}
	return name, ids
}

// settle fills what depends on the owner's id: a DM's other member, and a
// group's members. Exports write every deleted account's id as the same
// localized "Deleted User", so such a member counts but gets no row, and a
// member listed twice counts once. path is the `channel.json` entry.
func (c *channelResult) settle(ownerID, path string, iss *issues) {
	switch c.kind {
	case channelDM:
		c.dmUserID = dmUserID(c.recipients, ownerID, path, iss)
	case channelGroupDM:
		seen := make(map[string]bool, len(c.recipients))
		for _, r := range c.recipients {
			id := *r
			switch {
			case id == ownerID, seen[id]:
				continue
			case isUserID(id):
				seen[id] = true
				c.group.memberIDs = append(c.group.memberIDs, id)
			}
			c.group.memberCount++
		}
	case channelGuild, channelOther:
	}
}

// ownerOfDMs is the one user id every DM lists, the owner's, since a DM lists
// its two members. It is empty without a DM, and when the DMs share two ids,
// for eg. a single DM.
func ownerOfDMs(channels []channelResult) string {
	var common map[string]bool
	for _, c := range channels {
		if c.kind != channelDM {
			continue
		}
		ids := make(map[string]bool, len(c.recipients))
		for _, r := range c.recipients {
			if r != nil && isUserID(*r) && (common == nil || common[*r]) {
				ids[*r] = true
			}
		}
		if common = ids; len(common) == 0 {
			return ""
		}
	}
	if len(common) != 1 {
		return ""
	}
	for id := range common {
		return id
	}
	return ""
}

// isUserID tells a user id, all digits, from what exports write in place of a
// deleted account's id.
func isUserID(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// dmRecipients reads a DM's recipients, nil for a null one: ok is false when
// one is neither, and the DM is ignored.
func dmRecipients(recipients [][]byte, path string, iss *issues) (values []*string, ok bool) {
	values = make([]*string, len(recipients))
	for i, v := range recipients {
		switch kindOf(v) {
		case kindString:
			s, _ := decodeString(v)
			values[i] = &s
		case kindNull:
		default:
			iss.add(path, "recipients[]", ProblemWrongType, 1)
			return nil, false
		}
	}
	return values, true
}

// dmUserID picks the first recipient that isn't the owner. A DM with yourself
// has none, where the reference fails; the owner is used instead.
func dmUserID(recipients []*string, ownerID, path string, iss *issues) *string {
	for _, v := range recipients {
		if v == nil || *v != ownerID {
			return v
		}
	}
	iss.add(path, "recipients", ProblemSelfDM, 1)
	return new(ownerID)
}

func guildOf(gv []byte, path string, iss *issues) (*string, bool) {
	switch kindOf(gv) {
	case kindObject:
	case kindNull:
		iss.add(path, "guild", ProblemNull, 1)
		return nil, false
	default:
		iss.add(path, "guild", ProblemWrongType, 1)
		return nil, false
	}
	gm, err := objectMembers(gv)
	if err != nil {
		iss.add(path, "guild", ProblemMalformed, 1)
		return nil, false
	}
	idv, has := gm.get("id")
	if !has {
		iss.add(path, "guild.id", ProblemMissing, 1)
		return nil, false
	}
	// The reference reads the name without using it, so only its absence is
	// reported.
	if _, has := gm.get("name"); !has {
		iss.add(path, "guild.name", ProblemMissing, 1)
	}
	switch kindOf(idv) {
	case kindString:
		s, _ := decodeString(idv)
		return &s, true
	case kindNull:
		return nil, true
	default:
		iss.add(path, "guild.id", ProblemWrongType, 1)
		return nil, false
	}
}

// messageCounts is what a `messages.json` gives the tables.
type messageCounts struct {
	total int64
	hours map[int64]int64 // message count per wall-clock hour
	// A channel mixing timestamp formats or offsets, on which pandas fails, is
	// reported and counted per message.
	mixed                                                        bool
	notObjects, missingTS, wrongTS, unparseable, missingContents int
}

// readMessages walks a `messages.json` as it is read, so that its size doesn't
// matter. problem is set when the whole file is unusable, err on a read error.
func readMessages(r io.Reader, dm bool) (mc messageCounts, problem Problem, err error) {
	s := newJSONStream(r)
	mc.hours = map[int64]int64{}
	c := s.nonSpace()
	if c != '[' {
		s.value(c, 1)
		s.end()
		if s.err == nil {
			return mc, ProblemWrongType, nil
		}
	} else {
		var first *messageStamp
		c = s.nonSpace()
		for done := c == ']'; !done && s.err == nil; {
			mc.total++
			if c == '{' {
				s.message(&mc, &first, dm)
			} else {
				mc.notObjects++
				s.value(c, 2)
			}
			c, done = s.close(']')
		}
		s.end()
	}
	switch {
	case s.err == nil:
		return mc, "", nil
	case errors.Is(s.err, errSyntax):
		return messageCounts{}, ProblemMalformed, nil
	}
	return messageCounts{}, "", s.err
}

// message reads one message object, its opening brace already read, and counts
// it per wall-clock hour of its Timestamp, as pandas does after flooring. Null
// and empty timestamps are skipped like pandas' NaT.
func (s *jsonStream) message(mc *messageCounts, first **messageStamp, dm bool) {
	var ts []byte
	tsKind, tsWhole, hasContents := kindInvalid, true, false
	c := s.nonSpace()
	for done := c == '}'; !done && s.err == nil; {
		if c != '"' {
			s.fail()
			return
		}
		// 64 bytes hold `Timestamp` with every letter escaped.
		key, whole := s.str(64)
		if whole && bytes.IndexByte(key, '\\') >= 0 {
			key = []byte(keyString(key))
		}
		if s.nonSpace() != ':' {
			s.fail()
			return
		}
		v := s.nonSpace()
		switch {
		case whole && string(key) == "Timestamp":
			tsKind, tsWhole = kindOfByte(v), true
			if v == '"' {
				// Exports write 19 bytes, for eg. `2021-04-06 12:34:56`, and
				// a string over 64 counts as unparseable.
				var raw []byte
				raw, tsWhole = s.str(64)
				ts = append(ts[:0], raw...)
			} else {
				s.value(v, 3)
			}
		case whole && string(key) == "Contents":
			hasContents = true
			s.value(v, 3)
		default:
			s.value(v, 3)
		}
		c, done = s.close('}')
	}
	if s.err != nil {
		return
	}
	if dm && !hasContents {
		mc.missingContents++
	}
	switch tsKind {
	case kindInvalid:
		mc.missingTS++
		return
	case kindNull:
		return
	case kindString:
	default:
		mc.wrongTS++
		return
	}
	str, ok := decodeString(append(append([]byte{'"'}, ts...), '"'))
	if !ok || !tsWhole {
		mc.unparseable++
		return
	}
	if natString(str) {
		return
	}
	st, ok := parseMessageTimestamp(str)
	if !ok {
		mc.unparseable++
		return
	}
	if *first == nil {
		*first = &st
	} else if st.format != (*first).format || st.offset != (*first).offset {
		mc.mixed = true
	}
	mc.hours[st.hour]++
}
