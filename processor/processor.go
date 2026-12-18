// Package processor turns a Discord data package into the model of the
// database the Dumpus app reads. It reproduces the Python worker's parser,
// quirks included, except that a missing or unreadable field never fails a
// package: it is skipped and counted in the Report. A package fails when
// nothing in it gives the owner's id, with ErrMissingUserData, and when its zip
// can't be read, for eg. a corrupt entry, with the read error.
package processor

import (
	"archive/zip"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"
)

// ErrorCode is why a package could not be processed.
type ErrorCode string

// The codes Report.Error carries, the Python worker's.
const (
	CodeMissingUserData ErrorCode = "MISSING_USER_DATA"
	CodeUnknownError    ErrorCode = "UNKNOWN_ERROR"
)

// ErrMissingUserData is returned for a package without the account's
// `user.json`, which happens when "Account" is left out of the export request,
// when neither the Activities profile nor the DMs give the owner's id.
var ErrMissingUserData = errors.New(string(CodeMissingUserData))

// PackageVersion is written to `package_data`. The app reads `channel_opened`
// counts only from 0.2.0, member counts only from 0.3.0, group DMs only from
// 0.4.0, and the channels and servers counted from activity only from 0.5.0,
// the first versions to write them. The API reads this line too,
// with `current_processor_version` in `api/src/util.py`: a major or minor bump
// makes the app offer a reprocess to everyone whose package is under 30 days
// old.
const PackageVersion = "0.5.1"

// Options configure Process.
type Options struct {
	// PackageID is written to `package_data`.
	PackageID string
	// Workers is the number of goroutines decoding the activity stream and
	// reading the other files. Zero means `GOMAXPROCS`.
	Workers int
	// Progress, when set, hears of the compressed bytes read of the entries
	// the package needs, out of all of theirs: how far the reading is. It can
	// be called from several goroutines at once.
	Progress func(done, total int64)

	// limits replaces the default limits, field by field; set by tests.
	limits limits
}

// Result is the processed package.
type Result struct {
	Model  *Model // nil when Process fails
	Report *Report
}

// Process reads the package zip from r, of the given size. The zip entries are
// read concurrently through ReadAt, so r can be a local file or a remote one
// read with range requests. The Result always carries a Report, on failure
// too.
func Process(ctx context.Context, r io.ReaderAt, size int64, opts Options) (*Result, error) {
	start := time.Now()
	rep := newReport()
	m, err := processPackage(ctx, r, size, opts, rep)
	rep.TimingsMS.Total = time.Since(start).Milliseconds()
	if err != nil {
		// Which issues were found before the failure depends on how far the
		// concurrent reads got, so a failed report has none.
		rep.Issues = []Issue{}
		rep.Error = CodeUnknownError
		if errors.Is(err, ErrMissingUserData) {
			rep.Error = CodeMissingUserData
		}
		return &Result{Report: rep}, err
	}
	return &Result{Model: m, Report: rep}, nil
}

func processPackage(ctx context.Context, r io.ReaderAt, size int64, opts Options, rep *Report) (*Model, error) {
	workers := opts.Workers
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	zr, err := zip.NewReader(r, size)
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, err
	}
	var iss issues
	defer func() { rep.Issues = iss.list() }()
	lim := opts.limits.orDefaults()
	p := newPkg(zr, r, lim, &iss)
	rep.Counts.InsecurePaths = insecurePaths(zr)

	l := p.layout()
	for _, name := range l.duplicates {
		p.skip(p.get(name), ProblemDuplicate)
	}
	p.share(l.user, l.activitiesUser, l.activity, l.serversIndex, l.messagesIndex, l.payments)
	if l.user == "" {
		rep.MissingFiles = append(rep.MissingFiles, MissingFile{Role: RoleUser, Path: "Account/user.json"})
		// Without the Activities profile, the owner's id takes two DMs, see
		// ownerOfDMs.
		if l.activitiesUser == "" && len(l.channels) < 2 {
			rep.Shape = p.shape()
			return nil, ErrMissingUserData
		}
	}
	p.budget(p.readOrder(&l), lim.inflateBudget(size))
	if err := p.locate(ctx, workers); err != nil {
		return nil, err
	}
	p.watch(opts.Progress)
	var own owner
	var rels []relationship
	if path := cmp.Or(l.user, l.activitiesUser); path != "" {
		rep.Inputs.User = maskPath(path)
		data, ok, err := p.readWhole(p.get(path))
		if err != nil {
			return nil, err
		}
		switch {
		case !ok:
		case path == l.user:
			own, rels = readOwner(data, path, &iss)
		default:
			own.id = readActivitiesOwner(data, path, &iss)
		}
	}
	rep.Counts.Relationships = len(rels)

	var activity *zip.File
	var stream *ActivityStream
	if l.activity == "" {
		rep.MissingFiles = append(rep.MissingFiles, MissingFile{Role: RoleActivity, Path: "Activity/analytics/events-*.json"})
	} else {
		rep.Inputs.Activity = maskPath(l.activity)
		if f := p.get(l.activity); p.allowed[f] {
			activity, stream = f, new(l.stream)
		}
	}

	// The activity stream, the long pole, is read beside everything else. The
	// group returns the first error, the cause, not the cancellation it led to.
	g, gctx := errgroup.WithContext(ctx)
	act := newActivityAgg()
	var files *packageFiles
	var actTime, filesTime time.Duration
	if activity != nil {
		g.Go(func() error {
			t := time.Now()
			a, err := readActivity(gctx, p, activity, activityConfig{
				workers:   max(workers-1, 1),
				lineBytes: lim.lineBytes,
				events:    lim.eventLimit(size),
				exported:  exportedChannels(&l),
			})
			if err != nil {
				return err
			}
			act, actTime = a, time.Since(t)
			return nil
		})
	}
	g.Go(func() error {
		t := time.Now()
		pf, err := readFiles(gctx, p, &l, workers)
		files, filesTime = pf, time.Since(t)
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}
	if l.user == "" && own.id == "" {
		if own.id = ownerOfDMs(files.channels); own.id == "" {
			rep.Shape = p.shape()
			return nil, ErrMissingUserData
		}
	}
	for i := range files.channels {
		files.channels[i].settle(own.id, l.channels[i], &iss)
	}
	if activity != nil {
		rep.TimingsMS.Activity = new(actTime.Milliseconds())
	}
	rep.TimingsMS.Files = new(filesTime.Milliseconds())
	iss.merge(act.issues)

	found := func(path string) string {
		if path == "" || p.get(path) == nil {
			return ""
		}
		return maskPath(path)
	}
	rep.Inputs.ServersIndex = found(l.serversIndex)
	rep.Inputs.MessagesIndex = found(l.messagesIndex)
	rep.Inputs.Payments = found(l.payments)
	rep.MissingFiles = append(rep.MissingFiles, files.missing...)

	t := time.Now()
	m := buildModel(opts.PackageID, own, rels, files, act, stream, p.skipped.Load(), l.user != "")
	rep.TimingsMS.Build = new(time.Since(t).Milliseconds())
	rep.Counts.ActivityLines = act.lines
	rep.Counts.ActivityEvents = act.events
	rep.Counts.ChannelFiles = len(files.channels)
	rep.Counts.Messages = files.messages
	rep.Counts.DMChannels = len(m.DMChannels)
	rep.Counts.GuildChannels = len(m.GuildChannels)
	rep.Counts.Guilds = len(m.Guilds)
	rep.Counts.Payments = len(m.Payments)
	rep.Counts.Sessions = len(m.Sessions)
	rep.Counts.VoiceSessions = len(m.VoiceSessions)
	rep.Counts.ActivityRows = len(m.Activity)
	return m, nil
}

// exportedChannels are the ids of the export's channel folders, those left
// out as duplicates included.
func exportedChannels(l *layout) map[string]struct{} {
	ids := make(map[string]struct{}, len(l.channels)+len(l.duplicates))
	for _, path := range slices.Concat(l.channels, l.duplicates) {
		if id, _, ok := messagesEntryFor(path); ok {
			ids[id] = struct{}{}
		}
	}
	return ids
}

// insecurePaths counts the names `archive/zip` rejects when
// `GODEBUG=zipinsecurepath=0`: nothing is written to disk by name, so they
// are only reported.
func insecurePaths(zr *zip.Reader) int {
	n := 0
	for _, f := range zr.File {
		if f.Name != "" && (!filepath.IsLocal(f.Name) || strings.Contains(f.Name, `\`)) {
			n++
		}
	}
	return n
}

// packageFiles is everything read besides `user.json` and the activity stream.
// Each task of the pool sets its own fields.
type packageFiles struct {
	missing           []MissingFile
	guilds            []guildEntry
	serversIndexRead  bool
	labels            map[string]string
	messagesIndexRead bool
	payments          []Payment
	channels          []channelResult
	messages          int64
}

func readFiles(ctx context.Context, p *pkg, l *layout, workers int) (*packageFiles, error) {
	pf := &packageFiles{channels: make([]channelResult, len(l.channels))}
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(workers)
	optional := func(path string, use func(data []byte)) {
		if path == "" || p.get(path) == nil {
			return
		}
		g.Go(func() error {
			data, ok, err := p.readWhole(p.get(path))
			if ok {
				use(data)
			}
			return err
		})
	}
	optional(l.serversIndex, func(data []byte) {
		pf.guilds, pf.serversIndexRead = readServersIndex(data, l.serversIndex, p.iss)
	})
	optional(l.messagesIndex, func(data []byte) {
		pf.labels, pf.messagesIndexRead = readMessagesIndex(data, l.messagesIndex, p.iss)
	})
	optional(l.payments, func(data []byte) {
		pf.payments = readPayments(data, l.payments, p.iss)
	})
	for i, path := range l.channels {
		g.Go(func() error {
			if err := ctx.Err(); err != nil {
				return err
			}
			res, err := readChannelFolder(p, path)
			pf.channels[i] = res
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	if !pf.serversIndexRead {
		pf.missing = append(pf.missing, MissingFile{Role: RoleServersIndex, Path: maskPath(cmp.Or(l.serversIndex, "Servers/index.json"))})
	}
	if !pf.messagesIndexRead {
		pf.missing = append(pf.missing, MissingFile{Role: RoleMessagesIndex, Path: maskPath(cmp.Or(l.messagesIndex, "Messages/index.json"))})
	}
	for _, c := range pf.channels {
		pf.messages += c.total
	}
	return pf, nil
}

// `channel.json` is parsed before looking for `messages.json`, so a malformed
// one is reported even in a folder without messages.
func readChannelFolder(p *pkg, channelPath string) (channelResult, error) {
	data, ok, err := p.readWhole(p.get(channelPath))
	if err != nil || !ok {
		return channelResult{}, err
	}
	channel, err := parseObject(data)
	if err != nil {
		p.iss.add(channelPath, "", problemOf(err), 1)
		return channelResult{}, nil
	}
	id, messagesPath, found := messagesEntryFor(channelPath)
	if !found {
		return channelResult{}, nil
	}
	// `messages.json` is streamed, so only the inflate budget bounds it: a heavy
	// account's channel can be far larger than an entry read whole.
	f := p.get(messagesPath)
	if f == nil || !p.allowed[f] {
		return channelResult{}, nil
	}
	e, err := p.open(f, true)
	if err != nil {
		return channelResult{}, fmt.Errorf("%s: %w", maskPath(messagesPath), err)
	}
	defer e.Close()
	res, err := readChannel(&channelInput{
		channelPath: channelPath, channel: channel, channelID: id, messagesPath: messagesPath, messages: e,
	}, p.iss)
	if err == nil {
		// A file left as malformed is read to its end, where its size and
		// CRC-32 are checked: a corrupt entry fails the package.
		_, err = io.Copy(io.Discard, e)
	}
	if err != nil {
		return channelResult{}, fmt.Errorf("%s: %w", maskPath(messagesPath), err)
	}
	return res, nil
}
