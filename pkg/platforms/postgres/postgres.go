package postgres

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

type Postgres struct {
	id       uint
	pool     *pgxpool.Pool
	addr     string
	interval uint
	timerRes uint
	limit    uint
	traceCh  chan platforms.Trace
}

func NewPostgres(
	id uint,
	dburl string,
	addr string,
	interval uint,
	timerRes uint,
	limit uint,
) (platforms.Platform, error) {
	pool, err := pgxpool.New(context.Background(), dburl)
	if err != nil {
		return nil, &platforms.PlatformError{
			Message: "unable to connect to database",
			Err:     err,
		}
	}

	err = runMigrations(dburl)
	if err != nil {
		return nil, &platforms.PlatformError{
			Message: "unable to run migrations",
			Err:     err,
		}
	}

	return &Postgres{
		id:       id,
		pool:     pool,
		addr:     addr,
		interval: interval,
		timerRes: timerRes,
		limit:    limit,
		traceCh:  make(chan platforms.Trace, 1024),
	}, nil
}

func (p Postgres) GetVar(name string, var_ string) (any, error) {
	ctxSer, err := fetchOneByteSlice(p.pool, `
		SELECT context
		FROM isolates
		WHERE name = $1
	`, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &platforms.PlatformIsolateDoesNotExistError{
				Name: name,
				Err:  err,
			}
		}

		return nil, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to read isolate %s", name),
			Err:     err,
		}
	}

	ctx, err := platforms.DeserCtxJSON(ctxSer)
	if err != nil {
		return nil, err
	}

	value, err := platforms.GetVarNoPanic(ctx, var_)
	if err != nil {
		return nil, err
	}

	return value, nil
}

func (p Postgres) GetTrace(name string) ([]platforms.Trace, error) {
	id, err := fetchOneUint(p.pool, `
		SELECT id
		FROM isolates
		WHERE name = $1
	`, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &platforms.PlatformIsolateDoesNotExistError{
				Name: name,
				Err:  err,
			}
		}

		return nil, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to check if isolate %s exists", name),
			Err:     err,
		}
	}

	traces, err := fetchMany(p.pool, `
		SELECT id, isolate, key, before_pc, after_pc, line_before, line_after,
			before_source, after_source, before_ctx, after_ctx, arrival, updated,
			terminated
		FROM traces
		WHERE isolate = $1
		ORDER BY updated
	`, pgx.RowToStructByName[platforms.Trace], id)
	if err != nil {
		return nil, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to fetch trace for isolate %s", name),
			Err:     err,
		}
	}

	return traces, nil
}

func (p Postgres) InspectorVersion() (string, string) {
	return "postgres", "v0.0.1"
}

func (p Postgres) InspectorSummary() (platforms.WorkersSummary, error) {
	row, err := fetchOne(p.pool, `
		SELECT
			COUNT(*)::INT AS total,
			COUNT(*) FILTER (WHERE status = 'awaiting')::INT AS awaiting,
			COUNT(*) FILTER (WHERE status = 'done')::INT AS success,
			COUNT(*) FILTER (WHERE status = 'error')::INT AS error,
			GREATEST(0,
				(SELECT reltuples::INT FROM pg_class WHERE relname = 'traces')
			) AS events
		FROM isolates
	`, pgx.RowToStructByName[platforms.WorkersSummary])
	if err != nil {
		return platforms.WorkersSummary{}, &platforms.PlatformError{
			Message: "unable to get workers summary",
			Err:     err,
		}
	}

	return row, nil
}

func (p Postgres) InspectorGet(id uint) (platforms.IsolateState, error) {
	row, err := fetchOne(p.pool, `
		SELECT id, name, program, source, lang, line, tick, events, status, error,
			context, created_at
		FROM isolates
		WHERE id = $1
	`, pgx.RowToStructByName[platforms.IsolateState], id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return platforms.IsolateState{}, &platforms.PlatformIsolateDoesNotExistError{
				Name: fmt.Sprintf("%d", id),
			}
		}

		return platforms.IsolateState{}, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to get isolate %d", id),
			Err:     err,
		}
	}

	return row, nil
}

func (p Postgres) InspectorGetByName(name string) (platforms.IsolateState, error) {
	row, err := fetchOne(p.pool, `
		SELECT id, name, program, source, lang, line, tick, events, status, error,
			context, created_at
		FROM isolates
		WHERE name = $1
	`, pgx.RowToStructByName[platforms.IsolateState], name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return platforms.IsolateState{}, &platforms.PlatformIsolateDoesNotExistError{
				Name: name,
			}
		}

		return platforms.IsolateState{}, &platforms.PlatformError{
			Message: "unable to get isolate " + name,
			Err:     err,
		}
	}

	return row, nil
}

func (p Postgres) InspectorTraces(id uint) ([]platforms.Trace, error) {
	traces, err := fetchMany(p.pool, `
		SELECT id, isolate, key, before_pc, after_pc, line_before, line_after,
			before_source, after_source, before_ctx, after_ctx, arrival, updated,
			terminated
		FROM traces
		WHERE isolate = $1
		ORDER BY updated DESC
	`, pgx.RowToStructByName[platforms.Trace], id)
	if err != nil {
		return nil, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to fetch traces for isolate %d", id),
			Err:     err,
		}
	}

	return traces, nil
}

func (p Postgres) InspectorList(
	before uint,
	after uint,
	limit uint,
) (platforms.IsolateListResult, error) {
	type isolateListRow struct {
		platforms.IsolateState
		HasPrev    bool `db:"has_prev"`
		HasNext    bool `db:"has_next"`
		PrevBefore uint `db:"prev_before"`
	}

	rows, err := fetchMany(p.pool, `
		WITH page AS (
			SELECT id, name, program, source, lang, line, tick, events, status, error,
				context, created_at
			FROM isolates
			WHERE ($1 = 0 OR id < $1) AND ($2 = 0 OR id > $2)
			ORDER BY id DESC
			LIMIT $3
		),
		prev_page AS (
			SELECT id FROM isolates
			WHERE id > (SELECT MAX(id) FROM page)
			ORDER BY id ASC
			LIMIT $3
		)
		SELECT
			page.*,
			EXISTS(SELECT 1 FROM isolates WHERE id > page.id) AS has_prev,
			EXISTS(SELECT 1 FROM isolates WHERE id < page.id) AS has_next,
			COALESCE((SELECT MAX(id)+1 FROM prev_page), 0) AS prev_before
		FROM page
		ORDER BY page.id DESC
	`, pgx.RowToStructByName[isolateListRow], before, after, limit)

	if err != nil {
		return platforms.IsolateListResult{}, &platforms.PlatformError{
			Message: "unable to list isolates",
			Err:     err,
		}
	}

	if len(rows) == 0 {
		return platforms.IsolateListResult{}, nil
	}

	isolates := make([]platforms.IsolateState, len(rows))
	for i, r := range rows {
		isolates[i] = r.IsolateState
	}

	return platforms.IsolateListResult{
		Isolates:   isolates,
		HasPrev:    rows[0].HasPrev,
		HasNext:    rows[len(rows)-1].HasNext,
		PrevAfter:  rows[0].ID,
		NextBefore: rows[len(rows)-1].ID,
		PrevBefore: rows[0].PrevBefore,
	}, nil
}

func (p Postgres) Allocate() (uint, error) {
	id, err := fetchOneUint(p.pool, `SELECT nextval('isolate_id_seq')`)
	if err != nil {
		return 0, &platforms.PlatformError{
			Message: "unable to allocate isolate ID",
			Err:     err,
		}
	}

	return id, nil
}

func (p Postgres) Spawn(
	pc int,
	line int,
	tick int,
	events []platforms.Event,
	isolateErr error,
	name string,
	program string,
	source string,
	lang string,
	allocid uint,
	ctx platforms.Context,
	txn any,
) (uint, bool, error) {
	if txn != nil {
		pgTxn := txn.(pgx.Tx)

		return spawnTxn(
			pgTxn, pc, line, tick, events,
			isolateErr, name, program,
			source, lang, allocid, ctx,
		)
	}

	type spawnResult struct {
		id     uint
		exists bool
	}

	result, pgTxn, err := withTxn(
		p.pool,
		func(tx pgx.Tx) (spawnResult, error) {
			id, exists, err := spawnTxn(
				tx, pc, line, tick, events,
				isolateErr, name, program,
				source, lang, allocid, ctx,
			)

			return spawnResult{id, exists}, err
		},
	)
	if err != nil {
		return 0, false, err
	}

	if err := pgTxn.Commit(context.Background()); err != nil {
		return 0, false, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to spawn isolate %d", allocid),
			Err:     err,
		}
	}

	return result.id, result.exists, nil
}

func (p Postgres) Update(
	notification platforms.PlatformNotification,
	pc int,
	line int,
	nextTick int,
	events []platforms.Event,
	isolateErr error,
	source string,
	ctx platforms.Context,
) (any, error) {
	type updateResultRow struct {
		platforms.IsolateState
		BeforeSource string `db:"before_source"`
		BeforeCtx    []byte `db:"before_ctx"`
	}

	id := notification.ID
	currTick := notification.Tick

	if nextTick <= currTick {
		return nil, &platforms.PlatformError{
			Message: fmt.Sprintf("tick went backwards for isolate %d", id),
		}
	}

	eventsSer, err := platforms.SerEventsJSON(events)
	if err != nil {
		return nil, err
	}

	ctxSer, err := platforms.SerCtxJSON(ctx)
	if err != nil {
		return nil, err
	}

	errSer := platforms.SerErr(isolateErr)

	status, terminated := platforms.GetStatus(events, isolateErr)

	now := time.Now().UTC().UnixMilli()

	result, pgTxn, err := updateAndFetchOneTxn(p.pool, `
		UPDATE isolates
		SET
			pc = $4,
			line = $5,
			tick = $3,
			events = $6::JSONB,
			status = $7::isolate_status,
			error = $8::TEXT,
			context = $9::JSONB,
			source = $11,
			lock = -1,
			updated_at = $10
		WHERE id = $1
			AND tick = $2
			AND status = 'awaiting'
		RETURNING id, name, program, source, lang, line, tick, events, status,
			error, context, created_at, OLD.source as before_source,
			OLD.context as before_ctx
	`, pgx.RowToStructByName[updateResultRow],
		id, currTick, nextTick, pc, line, eventsSer,
		status, errSer, ctxSer, now, source)
	if err != nil {
		return nil, &platforms.PlatformError{
			Message: fmt.Sprintf("unable to update isolate %d", id),
			Err:     err,
		}
	}

	emitTrace(
		p.traceCh,
		id,
		terminated,
		now,
		pc,
		line,
		notification,
		result.BeforeSource,
		source,
		result.BeforeCtx,
		ctxSer,
	)

	return pgTxn, nil
}

func (p *Postgres) Listen(
	parallelism uint,
	spawnChildFn func(name string, program string, args []byte, txn any) error,
	shutdownCtx context.Context,
) (chan platforms.PlatformNotification, error) {
	clean(p.pool, p.id)

	platformCh := make(chan platforms.PlatformNotification, parallelism)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		serveRequest(p, platformCh, w, r)
	})

	for range parallelism {
		go timers(p, platformCh, shutdownCtx)
		go checkpoints(p, platformCh, shutdownCtx)
		go requests(p, platformCh, shutdownCtx)
		go spawns(p, platformCh, shutdownCtx, spawnChildFn)
		go channelCreates(p, platformCh, shutdownCtx)
		go channelSends(p, platformCh, shutdownCtx)
		go channelRecvs(p, platformCh, shutdownCtx)
		go waitGroupCreates(p, platformCh, shutdownCtx)
		go waitGroupAdds(p, platformCh, shutdownCtx)
		go waitGroupDones(p, platformCh, shutdownCtx)
		go waitGroupWaits(p, platformCh, shutdownCtx)
		go mutexCreates(p, platformCh, shutdownCtx)
		go mutexAcquires(p, platformCh, shutdownCtx)
		go mutexReleases(p, platformCh, shutdownCtx)
		go joins(p, platformCh, shutdownCtx)
		go tracer(p, shutdownCtx)
	}

	httpServer := &http.Server{
		Addr:    p.addr,
		Handler: mux,
	}
	go server(httpServer, shutdownCtx)

	return platformCh, nil
}

func spawnTxn(
	pgTxn pgx.Tx,
	pc int,
	line int,
	tick int,
	events []platforms.Event,
	isolateErr error,
	name string,
	program string,
	source string,
	lang string,
	allocid uint,
	ctx platforms.Context,
) (uint, bool, error) {
	type isolateStateExistsRow struct {
		platforms.IsolateState
		Exists bool `db:"exists"`
	}

	eventsSer, err := platforms.SerEventsJSON(events)
	if err != nil {
		return 0, false, err
	}

	ctxSer, err := platforms.SerCtxJSON(ctx)
	if err != nil {
		return 0, false, err
	}

	errSer := platforms.SerErr(isolateErr)

	status, _ := platforms.GetStatus(events, isolateErr)

	now := time.Now().UTC().UnixMilli()

	row, err := updateAndFetchOneWithTxn(pgTxn, `
		WITH insert_attempt AS (
			INSERT INTO isolates
				(id, name, program, source, lang, pc, line, tick,
				events, status, error, context,
				created_at, updated_at)
			SELECT
				$1, $2, $3, $4, $5, $6, $7, $8, $9::JSONB,
				$10::isolate_status,
				$11::TEXT,
				$12::JSONB, $13, $13
			ON CONFLICT (name) DO NOTHING
			RETURNING id, name, program, source, lang, line,
				tick, events, status, error, context,
				created_at, false AS exists
		)
		SELECT id, name, program, source, lang, line, tick,
			events, status, error, context,
			created_at, exists
		FROM insert_attempt
		UNION ALL
		SELECT id, name, program, source, lang, line, tick,
			events, status, error, context,
			created_at, true AS exists
		FROM isolates
		WHERE name = $2
	`, pgx.RowToStructByName[isolateStateExistsRow],
		allocid, name, program, source, lang, pc, line, tick,
		eventsSer, status, errSer, ctxSer, now)
	if err != nil {
		return 0, false, &platforms.PlatformError{
			Message: fmt.Sprintf(
				"unable to spawn isolate %d", allocid,
			),
			Err: err,
		}
	}

	return row.ID, row.Exists, nil
}

func server(
	httpServer *http.Server,
	shutdownCtx context.Context,
) {
	go func() {
		log.Printf("platform: starting http server on %s", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("platform: http server error: %v", err)
		}
	}()

	<-shutdownCtx.Done()

	log.Println("platform: http server shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("platform: unable to shutdown http server: %v", err)
	}
}

func serveRequest(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	w http.ResponseWriter,
	r *http.Request,
) {
	response, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("platform: unable to read incoming request: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	url := r.URL.Path
	if r.URL.RawQuery != "" {
		url = url + "?" + r.URL.RawQuery
	}

	served, err := serveRequestExcl(p, platformCh, w, url, response)
	if err != nil {
		log.Printf(
			"platform: unable to fetch isolates exclusively awaiting on %s: %v",
			url, err,
		)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if served {
		return
	}

	err = serveRequestShared(p, platformCh, url, response)
	if err != nil {
		log.Printf("platform: unable to fetch isolates awaiting on %s: %v", url, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

type writeResp struct {
	status int
	data   []byte
}

func serveRequestExcl(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	w http.ResponseWriter,
	url string,
	response []byte,
) (bool, error) {
	type listenRow struct {
		isolate
	}

	var resp *writeResp

	write := func(status int, data []byte) {
		resp = &writeResp{status: status, data: data}
	}

	rows, err := pollOnceSync(
		p.pool, platformCh, `
		WITH locked AS (
			UPDATE isolates
			SET lock = $2
			WHERE id IN (
				SELECT id FROM isolates
				WHERE status = 'awaiting'
					AND lock = -1
					AND events @> jsonb_build_array(
						jsonb_build_object(
							'type', 'HttpListenExclEvent',
							'url', $1::TEXT
						)
					)
				LIMIT 1
				FOR UPDATE SKIP LOCKED
			)
			RETURNING id, events, pc, line, tick, program, context
		)
		SELECT locked.id, event_match.idx, locked.pc, locked.line,
			locked.tick, locked.program, locked.context
		FROM locked,
		LATERAL (
			SELECT (e.idx - 1)::INT AS idx
			FROM jsonb_array_elements(locked.events)
				WITH ORDINALITY AS e(elem, idx)
			WHERE e.elem->>'type' = 'HttpListenExclEvent'
				AND e.elem->>'url' = $1
			ORDER BY e.idx
			LIMIT 1
		) event_match
	`,
		[]any{url, p.id},

		func(row listenRow, m notifyMatch) platforms.EventNotify {
			return platforms.HttpListenExclEventNotify{
				Targ:     m.target,
				Idx:      m.index,
				Url:      url,
				Response: response,
				Err:      "",
				Write:    write,
			}
		},

		func(_ listenRow, pgTxn pgx.Tx) error {
			return pgTxn.Commit(context.Background())
		},
	)

	if err != nil {
		return false, err
	}

	if len(rows) == 0 {
		return false, nil
	}

	if resp != nil {
		w.WriteHeader(resp.status)
		w.Write(resp.data)
	}

	return true, nil
}

func serveRequestShared(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	url string,
	response []byte,
) error {
	type listenRow struct {
		isolate
	}

	_, err := pollOnce(
		p.pool, platformCh, `
		WITH locked AS (
			UPDATE isolates
			SET lock = $2
			WHERE id IN (
				SELECT id FROM isolates
				WHERE status = 'awaiting'
					AND lock = -1
					AND events @> jsonb_build_array(
						jsonb_build_object(
							'type', 'HttpListenEvent',
							'url', $1::TEXT
						)
					)
				FOR UPDATE SKIP LOCKED
			)
			RETURNING id, events, pc, line, tick, program, context
		)
		SELECT locked.id, event_match.idx, locked.pc, locked.line,
			locked.tick, locked.program, locked.context
		FROM locked,
		LATERAL (
			SELECT (e.idx - 1)::INT AS idx
			FROM jsonb_array_elements(locked.events)
				WITH ORDINALITY AS e(elem, idx)
			WHERE e.elem->>'type' = 'HttpListenEvent'
				AND e.elem->>'url' = $1
			ORDER BY e.idx
			LIMIT 1
		) event_match
	`,
		[]any{url, p.id},

		func(row listenRow, m notifyMatch) platforms.EventNotify {
			return platforms.HttpListenEventNotify{
				Targ:     m.target,
				Idx:      m.index,
				Url:      url,
				Response: response,
				Err:      "",
			}
		},

		func(_ listenRow, pgTxn pgx.Tx) error {
			return pgTxn.Commit(context.Background())
		},
	)

	return err
}

func timers(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type timerRow struct {
		isolate
		TimerID string `db:"timer_id"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.timerRes,

		"timers", `
		WITH locked AS (
			UPDATE isolates
			SET lock = $2
			WHERE id IN (
				SELECT id FROM isolates
				WHERE status = 'awaiting'
					AND lock = -1
					AND events @> '[{"type":"TimerEvent"}]'
					AND EXISTS (
						SELECT 1
						FROM jsonb_array_elements(events)
							AS e(elem)
						WHERE e.elem->>'type' = 'TimerEvent'
							AND (e.elem->>'expire')::BIGINT <= $1
					)
				FOR UPDATE SKIP LOCKED
				LIMIT $3
			)
			RETURNING id, events, pc, line, tick, program,
				context
		)
		SELECT locked.id, event_match.idx,
			event_match.timer_id, locked.pc, locked.line,
			locked.tick, locked.program, locked.context
		FROM locked,
		LATERAL (
			SELECT (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS timer_id
			FROM jsonb_array_elements(locked.events)
				WITH ORDINALITY AS e(elem, idx)
			WHERE e.elem->>'type' = 'TimerEvent'
				AND (e.elem->>'expire')::BIGINT <= $1
			ORDER BY e.idx
			LIMIT 1
		) event_match
	`, func() []any {
			return []any{time.Now().UTC().UnixMilli(), p.id, p.limit}
		},

		func(row timerRow, m notifyMatch) platforms.EventNotify {
			return platforms.TimerEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.TimerID,
			}
		},

		func(_ timerRow, pgTxn pgx.Tx) error {
			return pgTxn.Commit(context.Background())
		},
	)
}

func checkpoints(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type checkpointRow struct {
		isolate
		CheckpointID string `db:"checkpoint_id"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"checkpoints", `
		WITH locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT id FROM isolates
				WHERE status = 'awaiting'
					AND lock = -1
					AND events @> '[{"type":"CheckpointEvent"}]'
					AND NOT EXISTS (
						SELECT 1
						FROM jsonb_array_elements(events) AS ev(elem)
						JOIN channels c ON c.id = ev.elem->>'id'
						WHERE ev.elem->>'type' = 'ChannelRecvEvent'
							AND COALESCE(array_length(c.buffer, 1), 0) > 0
					)
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program,
				context
		)
		SELECT locked.id, event_match.idx,
			event_match.checkpoint_id, locked.pc,
			locked.line, locked.tick, locked.program,
			locked.context
		FROM locked,
		LATERAL (
			SELECT (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS checkpoint_id
			FROM jsonb_array_elements(locked.events)
				WITH ORDINALITY AS e(elem, idx)
			WHERE e.elem->>'type' = 'CheckpointEvent'
			ORDER BY e.idx
			LIMIT 1
		) event_match
	`, func() []any { return []any{p.id, p.limit} },

		func(row checkpointRow, m notifyMatch) platforms.EventNotify {
			return platforms.CheckpointEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.CheckpointID,
			}
		},

		func(_ checkpointRow, pgTxn pgx.Tx) error {
			return pgTxn.Commit(context.Background())
		},
	)
}

func requests(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type requestRow struct {
		isolate
		Method  string            `db:"method"`
		Url     string            `db:"url"`
		Headers map[string]string `db:"headers"`
		Data    []byte            `db:"data"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"requests", `
		WITH locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT id FROM isolates
				WHERE status = 'awaiting'
					AND lock = -1
					AND events @> '[{"type":"HttpRequestEvent"}]'
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program,
				context
		)
		SELECT locked.id, event_match.idx,
			event_match.method, event_match.url,
			event_match.headers, event_match.data,
			locked.pc, locked.line, locked.tick,
			locked.program, locked.context
		FROM locked,
		LATERAL (
			SELECT (e.idx - 1)::INT AS idx,
				e.elem->>'method' AS method,
				e.elem->>'url' AS url,
				e.elem->'headers' AS headers,
				decode(e.elem->>'data', 'base64') AS data
			FROM jsonb_array_elements(locked.events)
				WITH ORDINALITY AS e(elem, idx)
			WHERE e.elem->>'type' = 'HttpRequestEvent'
			ORDER BY e.idx
			LIMIT 1
		) event_match
	`, func() []any { return []any{p.id, p.limit} },

		func(row requestRow, m notifyMatch) platforms.EventNotify {
			response, errStr := makeRequest(
				row.Url, row.Method, row.Headers, row.Data,
			)

			return platforms.HttpListenEventNotify{
				Targ:     m.target,
				Idx:      m.index,
				Url:      row.Url,
				Response: response,
				Err:      errStr,
			}
		},

		func(_ requestRow, pgTxn pgx.Tx) error {
			return pgTxn.Commit(context.Background())
		},
	)
}

func spawns(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
	spawnChildFn func(name string, program string, args []byte, txn any) error,
) {
	type spawnRow struct {
		isolate
		SpawnID      string `db:"spawn_id"`
		SpawnProgram string `db:"spawn_program"`
		SpawnName    string `db:"spawn_name"`
		SpawnArgs    []byte `db:"spawn_args"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"spawns", `
		WITH locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT id FROM isolates
				WHERE status = 'awaiting'
					AND lock = -1
					AND events @> '[{"type":"SpawnEvent"}]'
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program,
				context
		)
		SELECT locked.id, event_match.idx,
			event_match.spawn_id, event_match.spawn_program,
			event_match.spawn_name, event_match.spawn_args,
			locked.pc, locked.line, locked.tick, locked.program,
			locked.context
		FROM locked,
		LATERAL (
			SELECT (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS spawn_id,
				e.elem->>'program' AS spawn_program,
				e.elem->>'name' AS spawn_name,
				e.elem->'args' AS spawn_args
			FROM jsonb_array_elements(locked.events)
				WITH ORDINALITY AS e(elem, idx)
			WHERE e.elem->>'type' = 'SpawnEvent'
			ORDER BY e.idx
			LIMIT 1
		) event_match
	`, func() []any { return []any{p.id, p.limit} },

		func(row spawnRow, m notifyMatch) platforms.EventNotify {
			return platforms.SpawnEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.SpawnID,
			}
		},

		func(row spawnRow, pgTxn pgx.Tx) error {
			var argsBytes []byte

			if len(row.SpawnArgs) > 0 {
				err := json.Unmarshal(row.SpawnArgs, &argsBytes)
				if err != nil {
					pgTxn.Rollback(context.Background())
					return fmt.Errorf("unable to deserialize spawn args: %w", err)
				}
			}

			err := spawnChildFn(row.SpawnName, row.SpawnProgram, argsBytes, pgTxn)
			if err != nil {
				pgTxn.Rollback(context.Background())
				return fmt.Errorf("unable to spawn child: %w", err)
			}

			return pgTxn.Commit(context.Background())
		},
	)
}

func channelCreates(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type channelCreateRow struct {
		isolate
		ChannelID string `db:"channel_id"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"channelCreates", `
		WITH locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT id FROM isolates
				WHERE status = 'awaiting'
					AND lock = -1
					AND events @> '[{"type":"ChannelCreateEvent"}]'
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program,
				context
		)
		SELECT locked.id, event_match.idx,
			event_match.channel_id, locked.pc,
			locked.line, locked.tick, locked.program,
			locked.context
		FROM locked,
		LATERAL (
			SELECT (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS channel_id
			FROM jsonb_array_elements(locked.events)
				WITH ORDINALITY AS e(elem, idx)
			WHERE e.elem->>'type' = 'ChannelCreateEvent'
			ORDER BY e.idx
			LIMIT 1
		) event_match
	`, func() []any { return []any{p.id, p.limit} },

		func(row channelCreateRow, m notifyMatch) platforms.EventNotify {
			return platforms.ChannelCreateEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.ChannelID,
			}
		},

		func(row channelCreateRow, pgTxn pgx.Tx) error {
			err := updateWithTxn(pgTxn, `
				INSERT INTO channels (id) VALUES ($1)
				ON CONFLICT (id) DO NOTHING
			`, row.ChannelID)
			if err != nil {
				pgTxn.Rollback(context.Background())
				return fmt.Errorf("unable to create channel: %w", err)
			}

			return pgTxn.Commit(context.Background())
		},
	)
}

func waitGroupCreates(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type waitGroupCreateRow struct {
		isolate
		WaitGroupID  string `db:"wg_id"`
		WaitGroupVal int    `db:"wg_value"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"waitGroupCreates", `
		WITH locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT id FROM isolates
				WHERE status = 'awaiting'
					AND lock = -1
					AND events @> '[{"type":"WaitGroupCreateEvent"}]'
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program,
				context
		)
		SELECT locked.id, event_match.idx,
			event_match.wg_id, event_match.wg_value,
			locked.pc, locked.line, locked.tick,
			locked.program, locked.context
		FROM locked,
		LATERAL (
			SELECT (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS wg_id,
				COALESCE((e.elem->>'value')::INT, 0) AS wg_value
			FROM jsonb_array_elements(locked.events)
				WITH ORDINALITY AS e(elem, idx)
			WHERE e.elem->>'type' = 'WaitGroupCreateEvent'
			ORDER BY e.idx
			LIMIT 1
		) event_match
	`, func() []any { return []any{p.id, p.limit} },

		func(row waitGroupCreateRow, m notifyMatch) platforms.EventNotify {
			return platforms.WaitGroupCreateEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.WaitGroupID,
			}
		},

		func(row waitGroupCreateRow, pgTxn pgx.Tx) error {
			err := updateWithTxn(pgTxn, `
				INSERT INTO wait_groups (id, value) VALUES ($1, $2)
				ON CONFLICT (id) DO NOTHING
			`, row.WaitGroupID, row.WaitGroupVal)
			if err != nil {
				pgTxn.Rollback(context.Background())
				return fmt.Errorf("unable to create wait group: %w", err)
			}

			return pgTxn.Commit(context.Background())
		},
	)
}

func mutexCreates(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type mutexCreateRow struct {
		isolate
		MutexID string `db:"mutex_id"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"mutexCreates", `
		WITH locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT id FROM isolates
				WHERE status = 'awaiting'
					AND lock = -1
					AND events @> '[{"type":"MutexCreateEvent"}]'
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program,
				context
		)
		SELECT locked.id, event_match.idx,
			event_match.mutex_id, locked.pc,
			locked.line, locked.tick, locked.program,
			locked.context
		FROM locked,
		LATERAL (
			SELECT (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS mutex_id
			FROM jsonb_array_elements(locked.events)
				WITH ORDINALITY AS e(elem, idx)
			WHERE e.elem->>'type' = 'MutexCreateEvent'
			ORDER BY e.idx
			LIMIT 1
		) event_match
	`, func() []any { return []any{p.id, p.limit} },

		func(row mutexCreateRow, m notifyMatch) platforms.EventNotify {
			return platforms.MutexCreateEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.MutexID,
			}
		},

		func(row mutexCreateRow, pgTxn pgx.Tx) error {
			err := updateWithTxn(pgTxn, `
				INSERT INTO mutexes (id, value) VALUES ($1, false)
				ON CONFLICT (id) DO NOTHING
			`, row.MutexID)
			if err != nil {
				pgTxn.Rollback(context.Background())
				return fmt.Errorf("unable to create mutex: %w", err)
			}

			return pgTxn.Commit(context.Background())
		},
	)
}

func channelSends(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type channelSendRow struct {
		isolate
		ChannelID string `db:"channel_id"`
		SendValue []byte `db:"send_value"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"channelSends", `
		WITH candidates AS (
			SELECT DISTINCT ON (e.elem->>'id')
				i.id, e.elem->>'id' AS sync_key
			FROM isolates i,
			LATERAL (
				SELECT e.elem FROM jsonb_array_elements(i.events)
					AS e(elem)
				WHERE e.elem->>'type' = 'ChannelSendEvent'
				LIMIT 1
			) e
			WHERE i.status = 'awaiting' AND i.lock = -1
			ORDER BY e.elem->>'id', i.id
		),
		locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT i.id FROM isolates i
				JOIN candidates c ON i.id = c.id
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program, context
		),
		event_match AS (
			SELECT locked.id, (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS channel_id,
				decode(e.elem->>'val_bytes', 'base64') AS send_value,
				locked.pc, locked.line, locked.tick,
				locked.program, locked.context
			FROM locked,
			LATERAL (
				SELECT e.idx, e.elem
				FROM jsonb_array_elements(locked.events)
					WITH ORDINALITY AS e(elem, idx)
				WHERE e.elem->>'type' = 'ChannelSendEvent'
				ORDER BY e.idx
				LIMIT 1
			) e
		),
		sync_row AS (
			SELECT s.id FROM channels s
			JOIN event_match em ON s.id = em.channel_id
			FOR UPDATE OF s
		)
		SELECT event_match.*
		FROM event_match
		JOIN sync_row ON sync_row.id = event_match.channel_id
	`, func() []any { return []any{p.id, p.limit} },

		func(row channelSendRow, m notifyMatch) platforms.EventNotify {
			return platforms.ChannelSendEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.ChannelID,
			}
		},

		func(row channelSendRow, pgTxn pgx.Tx) error {
			err := updateWithTxn(pgTxn, `
				UPDATE channels
				SET buffer = array_prepend($2, buffer)
				WHERE id = $1
			`, row.ChannelID, row.SendValue)
			if err != nil {
				pgTxn.Rollback(context.Background())
				return fmt.Errorf("unable to send to channel: %w", err)
			}

			return pgTxn.Commit(context.Background())
		},
	)
}

func channelRecvs(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type channelRecvRow struct {
		isolate
		ChannelID string `db:"channel_id"`
		RecvValue []byte `db:"recv_value"`
		HasData   bool   `db:"has_data"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"channelRecvs", `
		WITH candidates AS (
			SELECT DISTINCT ON (e.channel_id)
				i.id, e.channel_id AS sync_key
			FROM isolates i,
			LATERAL (
				SELECT elem->>'id' AS channel_id
				FROM jsonb_array_elements(i.events)
					WITH ORDINALITY AS ev(elem, idx)
				LEFT JOIN channels c ON c.id = elem->>'id'
				WHERE elem->>'type' = 'ChannelRecvEvent'
				ORDER BY (COALESCE(array_length(c.buffer, 1), 0) > 0) DESC, ev.idx
				LIMIT 1
			) e
			WHERE i.status = 'awaiting' AND i.lock = -1
			ORDER BY e.channel_id, i.id
		),
		locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT i.id FROM isolates i
				JOIN candidates c ON i.id = c.id
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program, context
		),
		event_match AS (
			SELECT locked.id, (e.idx - 1)::INT AS idx,
				e.channel_id,
				locked.pc, locked.line, locked.tick,
				locked.program, locked.context
			FROM locked,
			LATERAL (
				SELECT ev.idx, elem->>'id' AS channel_id
				FROM jsonb_array_elements(locked.events)
					WITH ORDINALITY AS ev(elem, idx)
				LEFT JOIN channels c ON c.id = elem->>'id'
				WHERE elem->>'type' = 'ChannelRecvEvent'
				ORDER BY (COALESCE(array_length(c.buffer, 1), 0) > 0) DESC, ev.idx
				LIMIT 1
			) e
		),
		sync_row AS (
			SELECT s.id,
				s.buffer[array_length(s.buffer, 1)] AS recv_value,
				COALESCE(array_length(s.buffer, 1) > 0, false) AS has_data
			FROM channels s
			JOIN event_match em ON s.id = em.channel_id
			FOR UPDATE OF s
		)
		SELECT event_match.id, event_match.idx,
			event_match.channel_id, sync_row.recv_value,
			sync_row.has_data,
			event_match.pc, event_match.line, event_match.tick,
			event_match.program, event_match.context
		FROM event_match
		JOIN sync_row ON sync_row.id = event_match.channel_id
	`, func() []any { return []any{p.id, p.limit} },

		func(row channelRecvRow, m notifyMatch) platforms.EventNotify {
			if !row.HasData {
				return nil
			}

			return platforms.ChannelRecvEventNotify{
				Targ:  m.target,
				Idx:   m.index,
				Id:    row.ChannelID,
				Value: row.RecvValue,
			}
		},

		func(row channelRecvRow, pgTxn pgx.Tx) error {
			if pgTxn == nil {
				return unlockIsolate(p.pool, row.inner().ID)
			}

			err := updateWithTxn(pgTxn, `
				UPDATE channels
				SET buffer = buffer[1:array_length(buffer, 1)-1]
				WHERE id = $1
			`, row.ChannelID)
			if err != nil {
				pgTxn.Rollback(context.Background())
				return fmt.Errorf("unable to recv from channel: %w", err)
			}

			return pgTxn.Commit(context.Background())
		},
	)
}

func waitGroupAdds(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type waitGroupAddRow struct {
		isolate
		WaitGroupID string `db:"wg_id"`
		AddValue    int    `db:"add_value"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"waitGroupAdds", `
		WITH candidates AS (
			SELECT DISTINCT ON (e.elem->>'id')
				i.id, e.elem->>'id' AS sync_key
			FROM isolates i,
			LATERAL (
				SELECT e.elem FROM jsonb_array_elements(i.events)
					AS e(elem)
				WHERE e.elem->>'type' = 'WaitGroupAddEvent'
				LIMIT 1
			) e
			WHERE i.status = 'awaiting' AND i.lock = -1
			ORDER BY e.elem->>'id', i.id
		),
		locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT i.id FROM isolates i
				JOIN candidates c ON i.id = c.id
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program, context
		),
		event_match AS (
			SELECT locked.id, (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS wg_id,
				COALESCE((e.elem->>'value')::INT, 0) AS add_value,
				locked.pc, locked.line, locked.tick,
				locked.program, locked.context
			FROM locked,
			LATERAL (
				SELECT e.idx, e.elem
				FROM jsonb_array_elements(locked.events)
					WITH ORDINALITY AS e(elem, idx)
				WHERE e.elem->>'type' = 'WaitGroupAddEvent'
				ORDER BY e.idx
				LIMIT 1
			) e
		),
		sync_row AS (
			SELECT s.id FROM wait_groups s
			JOIN event_match em ON s.id = em.wg_id
			FOR UPDATE OF s
		)
		SELECT event_match.*
		FROM event_match
		JOIN sync_row ON sync_row.id = event_match.wg_id
	`, func() []any { return []any{p.id, p.limit} },

		func(row waitGroupAddRow, m notifyMatch) platforms.EventNotify {
			return platforms.WaitGroupAddEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.WaitGroupID,
			}
		},

		func(row waitGroupAddRow, pgTxn pgx.Tx) error {
			err := updateWithTxn(pgTxn, `
				UPDATE wait_groups
				SET value = value + $2
				WHERE id = $1
			`, row.WaitGroupID, row.AddValue)
			if err != nil {
				pgTxn.Rollback(context.Background())
				return fmt.Errorf("unable to add to wait group: %w", err)
			}

			return pgTxn.Commit(context.Background())
		},
	)
}

func waitGroupDones(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type waitGroupDoneRow struct {
		isolate
		WaitGroupID string `db:"wg_id"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"waitGroupDones", `
		WITH candidates AS (
			SELECT DISTINCT ON (e.elem->>'id')
				i.id, e.elem->>'id' AS sync_key
			FROM isolates i,
			LATERAL (
				SELECT e.elem FROM jsonb_array_elements(i.events)
					AS e(elem)
				WHERE e.elem->>'type' = 'WaitGroupDoneEvent'
				LIMIT 1
			) e
			WHERE i.status = 'awaiting' AND i.lock = -1
			ORDER BY e.elem->>'id', i.id
		),
		locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT i.id FROM isolates i
				JOIN candidates c ON i.id = c.id
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program, context
		),
		event_match AS (
			SELECT locked.id, (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS wg_id,
				locked.pc, locked.line, locked.tick,
				locked.program, locked.context
			FROM locked,
			LATERAL (
				SELECT e.idx, e.elem
				FROM jsonb_array_elements(locked.events)
					WITH ORDINALITY AS e(elem, idx)
				WHERE e.elem->>'type' = 'WaitGroupDoneEvent'
				ORDER BY e.idx
				LIMIT 1
			) e
		),
		sync_row AS (
			SELECT s.id FROM wait_groups s
			JOIN event_match em ON s.id = em.wg_id
			FOR UPDATE OF s
		)
		SELECT event_match.*
		FROM event_match
		JOIN sync_row ON sync_row.id = event_match.wg_id
	`, func() []any { return []any{p.id, p.limit} },

		func(row waitGroupDoneRow, m notifyMatch) platforms.EventNotify {
			return platforms.WaitGroupDoneEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.WaitGroupID,
			}
		},

		func(row waitGroupDoneRow, pgTxn pgx.Tx) error {
			err := updateWithTxn(pgTxn, `
				UPDATE wait_groups
				SET value = value - 1
				WHERE id = $1
			`, row.WaitGroupID)
			if err != nil {
				pgTxn.Rollback(context.Background())
				return fmt.Errorf("unable to done wait group: %w", err)
			}

			return pgTxn.Commit(context.Background())
		},
	)
}

func waitGroupWaits(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type waitGroupWaitRow struct {
		isolate
		WaitGroupID string `db:"wg_id"`
		WgValue     int    `db:"wg_value"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"waitGroupWaits", `
		WITH candidates AS (
			SELECT DISTINCT ON (e.elem->>'id')
				i.id, e.elem->>'id' AS sync_key
			FROM isolates i,
			LATERAL (
				SELECT e.elem FROM jsonb_array_elements(i.events)
					AS e(elem)
				WHERE e.elem->>'type' = 'WaitGroupWaitEvent'
				LIMIT 1
			) e
			WHERE i.status = 'awaiting' AND i.lock = -1
			ORDER BY e.elem->>'id', i.id
		),
		locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT i.id FROM isolates i
				JOIN candidates c ON i.id = c.id
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program, context
		),
		event_match AS (
			SELECT locked.id, (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS wg_id,
				locked.pc, locked.line, locked.tick,
				locked.program, locked.context
			FROM locked,
			LATERAL (
				SELECT e.idx, e.elem
				FROM jsonb_array_elements(locked.events)
					WITH ORDINALITY AS e(elem, idx)
				WHERE e.elem->>'type' = 'WaitGroupWaitEvent'
				ORDER BY e.idx
				LIMIT 1
			) e
		),
		sync_row AS (
			SELECT s.id, s.value AS wg_value
			FROM wait_groups s
			JOIN event_match em ON s.id = em.wg_id
			FOR UPDATE OF s
		)
		SELECT event_match.*, sync_row.wg_value
		FROM event_match
		JOIN sync_row ON sync_row.id = event_match.wg_id
	`, func() []any { return []any{p.id, p.limit} },

		func(row waitGroupWaitRow, m notifyMatch) platforms.EventNotify {
			if row.WgValue != 0 {
				return nil
			}

			return platforms.WaitGroupWaitEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.WaitGroupID,
			}
		},

		func(row waitGroupWaitRow, pgTxn pgx.Tx) error {
			if pgTxn == nil {
				return unlockIsolate(p.pool, row.inner().ID)
			}

			return pgTxn.Commit(context.Background())
		},
	)
}

func mutexAcquires(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type mutexAcquireRow struct {
		isolate
		MutexID    string `db:"mutex_id"`
		MutexValue bool   `db:"mutex_value"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"mutexAcquires", `
		WITH candidates AS (
			SELECT DISTINCT ON (e.elem->>'id')
				i.id, e.elem->>'id' AS sync_key
			FROM isolates i,
			LATERAL (
				SELECT e.elem FROM jsonb_array_elements(i.events)
					AS e(elem)
				WHERE e.elem->>'type' = 'MutexAcquireEvent'
				LIMIT 1
			) e
			WHERE i.status = 'awaiting' AND i.lock = -1
			ORDER BY e.elem->>'id', i.id
		),
		locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT i.id FROM isolates i
				JOIN candidates c ON i.id = c.id
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program, context
		),
		event_match AS (
			SELECT locked.id, (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS mutex_id,
				locked.pc, locked.line, locked.tick,
				locked.program, locked.context
			FROM locked,
			LATERAL (
				SELECT e.idx, e.elem
				FROM jsonb_array_elements(locked.events)
					WITH ORDINALITY AS e(elem, idx)
				WHERE e.elem->>'type' = 'MutexAcquireEvent'
				ORDER BY e.idx
				LIMIT 1
			) e
		),
		sync_row AS (
			SELECT s.id, s.value AS mutex_value
			FROM mutexes s
			JOIN event_match em ON s.id = em.mutex_id
			FOR UPDATE OF s
		)
		SELECT event_match.*, sync_row.mutex_value
		FROM event_match
		JOIN sync_row ON sync_row.id = event_match.mutex_id
	`, func() []any { return []any{p.id, p.limit} },

		func(row mutexAcquireRow, m notifyMatch) platforms.EventNotify {
			if row.MutexValue {
				return nil
			}

			return platforms.MutexAcquireEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.MutexID,
			}
		},

		func(row mutexAcquireRow, pgTxn pgx.Tx) error {
			if pgTxn == nil {
				return unlockIsolate(p.pool, row.inner().ID)
			}

			err := updateWithTxn(pgTxn, `
				UPDATE mutexes
				SET value = true
				WHERE id = $1 AND value = false
			`, row.MutexID)
			if err != nil {
				pgTxn.Rollback(context.Background())
				return fmt.Errorf("unable to acquire mutex: %w", err)
			}

			return pgTxn.Commit(context.Background())
		},
	)
}

func mutexReleases(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type mutexReleaseRow struct {
		isolate
		MutexID string `db:"mutex_id"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"mutexReleases", `
		WITH candidates AS (
			SELECT DISTINCT ON (e.elem->>'id')
				i.id, e.elem->>'id' AS sync_key
			FROM isolates i,
			LATERAL (
				SELECT e.elem FROM jsonb_array_elements(i.events)
					AS e(elem)
				WHERE e.elem->>'type' = 'MutexReleaseEvent'
				LIMIT 1
			) e
			WHERE i.status = 'awaiting' AND i.lock = -1
			ORDER BY e.elem->>'id', i.id
		),
		locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT i.id FROM isolates i
				JOIN candidates c ON i.id = c.id
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program, context
		),
		event_match AS (
			SELECT locked.id, (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS mutex_id,
				locked.pc, locked.line, locked.tick,
				locked.program, locked.context
			FROM locked,
			LATERAL (
				SELECT e.idx, e.elem
				FROM jsonb_array_elements(locked.events)
					WITH ORDINALITY AS e(elem, idx)
				WHERE e.elem->>'type' = 'MutexReleaseEvent'
				ORDER BY e.idx
				LIMIT 1
			) e
		),
		sync_row AS (
			SELECT s.id FROM mutexes s
			JOIN event_match em ON s.id = em.mutex_id
			FOR UPDATE OF s
		)
		SELECT event_match.*
		FROM event_match
		JOIN sync_row ON sync_row.id = event_match.mutex_id
	`, func() []any { return []any{p.id, p.limit} },

		func(row mutexReleaseRow, m notifyMatch) platforms.EventNotify {
			return platforms.MutexReleaseEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.MutexID,
			}
		},

		func(row mutexReleaseRow, pgTxn pgx.Tx) error {
			err := updateWithTxn(pgTxn, `
				UPDATE mutexes
				SET value = false
				WHERE id = $1 AND value = true
			`, row.MutexID)
			if err != nil {
				pgTxn.Rollback(context.Background())
				return fmt.Errorf("unable to release mutex: %w", err)
			}

			return pgTxn.Commit(context.Background())
		},
	)
}

func joins(
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
) {
	type joinRow struct {
		isolate
		JoinID   string `db:"join_id"`
		ChildCtx []byte `db:"child_context"`
	}

	pollLoop(
		p, platformCh, shutdownCtx, p.interval,

		"joins", `
		WITH locked AS (
			UPDATE isolates
			SET lock = $1
			WHERE id IN (
				SELECT parent.id FROM isolates parent
				WHERE parent.status = 'awaiting'
					AND parent.lock = -1
					AND parent.events @> '[{"type":"JoinEvent"}]'
					AND EXISTS (
						SELECT 1
						FROM jsonb_array_elements(parent.events)
							WITH ORDINALITY AS e(elem, idx)
						JOIN isolates child
							ON child.name = e.elem->>'id'
							AND child.status = 'done'
						WHERE e.elem->>'type' = 'JoinEvent'
					)
				FOR UPDATE SKIP LOCKED
				LIMIT $2
			)
			RETURNING id, events, pc, line, tick, program,
				context
		)
		SELECT locked.id, event_match.idx,
			event_match.join_id,
			child.context AS child_context,
			locked.pc, locked.line, locked.tick, locked.program,
			locked.context
		FROM locked,
		LATERAL (
			SELECT (e.idx - 1)::INT AS idx,
				e.elem->>'id' AS join_id
			FROM jsonb_array_elements(locked.events)
				WITH ORDINALITY AS e(elem, idx)
			WHERE e.elem->>'type' = 'JoinEvent'
			ORDER BY e.idx
			LIMIT 1
		) event_match
		JOIN isolates child
			ON child.name = event_match.join_id
			AND child.status = 'done'
	`, func() []any { return []any{p.id, p.limit} },

		func(row joinRow, m notifyMatch) platforms.EventNotify {
			ctx, err := platforms.DeserCtxJSON(row.ChildCtx)
			if err != nil {
				log.Printf("platform: joins: unable to convert child context: %v", err)
				return nil
			}

			return platforms.JoinEventNotify{
				Targ: m.target,
				Idx:  m.index,
				Id:   row.JoinID,
				Ctx:  ctx,
			}
		},

		func(_ joinRow, pgTxn pgx.Tx) error {
			return pgTxn.Commit(context.Background())
		},
	)
}

func makeRequest(
	url string,
	method string,
	headers map[string]string,
	data []byte,
) ([]byte, string) {
	req, err := http.NewRequest(method, url, bytes.NewReader(data))
	if err != nil {
		return nil, err.Error()
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		return nil, err.Error()
	}

	defer resp.Body.Close()
	response, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err.Error()
	}

	return response, ""
}

type isolate struct {
	ID      uint   `db:"id"`
	Idx     int    `db:"idx"`
	PC      int    `db:"pc"`
	Line    int    `db:"line"`
	Tick    int    `db:"tick"`
	Program string `db:"program"`
	CtxSer  []byte `db:"context"`
}

func (i isolate) inner() isolate { return i }

type isolateInner interface {
	inner() isolate
}

func pollLoop[T isolateInner](
	p *Postgres,
	platformCh chan platforms.PlatformNotification,
	shutdownCtx context.Context,
	interval uint,
	name string,
	query string,
	args func() []any,
	effect func(T, notifyMatch) platforms.EventNotify,
	finalize func(T, pgx.Tx) error,
) {
	for {
		select {
		case <-shutdownCtx.Done():
			log.Printf("platform: %s shutting down", name)
			return
		default:
		}

		_, err := pollOnce(p.pool, platformCh, query, args(), effect, finalize)
		if err != nil {
			log.Printf("platform: unable to poll %s: %v", name, err)
		}

		time.Sleep(time.Duration(interval) * time.Millisecond)
	}
}

func pollOnce[T isolateInner](
	pool *pgxpool.Pool,
	platformCh chan platforms.PlatformNotification,
	query string,
	args []any,
	effect func(T, notifyMatch) platforms.EventNotify,
	finalize func(T, pgx.Tx) error,
) ([]T, error) {
	rows, err := fetchMany(pool, query, pgx.RowToStructByName[T], args...)
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		go pollHandler(row, platformCh, effect, finalize)
	}

	return rows, nil
}

func pollOnceSync[T isolateInner](
	pool *pgxpool.Pool,
	platformCh chan platforms.PlatformNotification,
	query string,
	args []any,
	effect func(T, notifyMatch) platforms.EventNotify,
	finalize func(T, pgx.Tx) error,
) ([]T, error) {
	rows, err := fetchMany(pool, query, pgx.RowToStructByName[T], args...)
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		pollHandler(row, platformCh, effect, finalize)
	}

	return rows, nil
}

type notifyMatch struct {
	target  uint
	index   uint
	pc      int
	line    int
	tick    int
	program string
	ctx     platforms.Context
}

func pollHandler[T isolateInner](
	row T,
	platformCh chan platforms.PlatformNotification,
	effect func(T, notifyMatch) platforms.EventNotify,
	finalize func(T, pgx.Tx) error,
) {
	isolate := row.inner()
	ctx, err := platforms.DeserCtxJSON(isolate.CtxSer)
	if err != nil {
		log.Printf(
			"platform: unable to deserialize context for isolate %d: %v",
			isolate.ID, err,
		)
		return
	}

	match := notifyMatch{
		target:  isolate.ID,
		index:   uint(isolate.Idx),
		pc:      isolate.PC,
		line:    isolate.Line,
		tick:    isolate.Tick,
		program: isolate.Program,
		ctx:     ctx,
	}

	event := effect(row, match)

	if event == nil {
		err = finalize(row, nil)
		if err != nil {
			log.Printf("worker: finalize (nil notify): %v", err)
		}

		return
	}

	var wg sync.WaitGroup
	wg.Add(1)

	ack := func(txn any, err error) {
		defer wg.Done()

		if txn == nil {
			if err != nil {
				log.Printf("worker: %v", err)
			}

			return
		}

		pgTxn, ok := txn.(pgx.Tx)
		if !ok {
			log.Printf("worker: unexpected transaction object type")
			return
		}

		if err != nil {
			log.Printf("worker: %v", err)
			pgTxn.Rollback(context.Background())
			return
		}

		err = finalize(row, pgTxn)
		if err != nil {
			log.Printf("worker: finalize: %v", err)
			return
		}
	}

	platformCh <- platforms.PlatformNotification{
		Ack:     ack,
		Notify:  event,
		ID:      match.target,
		PC:      match.pc,
		Line:    match.line,
		Tick:    match.tick,
		Program: match.program,
		Ctx:     match.ctx,
		Arrival: time.Now().UTC().UnixMilli(),
	}

	wg.Wait()
}

func unlockIsolate(pool *pgxpool.Pool, id uint) error {
	_, err := update(pool, "UPDATE isolates SET lock = -1 WHERE id = $1", id)
	return err
}

func emitTrace(
	traceCh chan platforms.Trace,
	id uint,
	terminated bool,
	updated int64,
	afterPC int,
	afterLine int,
	notification platforms.PlatformNotification,
	beforeSource string,
	afterSource string,
	beforeCtx []byte,
	afterCtx []byte,
) {
	if traceCh == nil {
		log.Printf(
			"platform: trace channel not initialized so dropping trace for isolate %d",
			id,
		)
		return
	}

	select {
	case traceCh <- platforms.Trace{
		Isolate:      id,
		Key:          notification.Notify.Key(),
		BeforePC:     notification.PC,
		AfterPC:      afterPC,
		LineBefore:   notification.Line,
		LineAfter:    afterLine,
		BeforeSource: beforeSource,
		AfterSource:  afterSource,
		BeforeCtx:    beforeCtx,
		AfterCtx:     afterCtx,
		Arrival:      notification.Arrival,
		Updated:      updated,
		Terminated:   terminated,
	}:
	default:
		log.Printf("platform: trace channel full so dropping trace for isolate %d", id)
	}
}

func tracer(p *Postgres, shutdownCtx context.Context) {
	sendTrace := func(trace platforms.Trace) {
		count, err := update(
			p.pool,
			`
			INSERT INTO traces
			(isolate, key, before_pc, after_pc, line_before, line_after, before_source,
				after_source, before_ctx, after_ctx, arrival, updated, terminated)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		`,
			trace.Isolate,
			trace.Key,
			trace.BeforePC,
			trace.AfterPC,
			trace.LineBefore,
			trace.LineAfter,
			trace.BeforeSource,
			trace.AfterSource,
			trace.BeforeCtx,
			trace.AfterCtx,
			trace.Arrival,
			trace.Updated,
			trace.Terminated,
		)
		if err != nil {
			log.Printf(
				"platform: unable to write trace for isolate %d: %v",
				trace.Isolate,
				err,
			)
			return
		}

		if count == 0 {
			log.Printf(
				"platform: writing trace returned zero rows for isolate %d",
				trace.Isolate,
			)
			return
		}
	}

	for {
		select {
		case <-shutdownCtx.Done():
			log.Println("platform: tracer shutting down")
			return

		case trace := <-p.traceCh:
			sendTrace(trace)
		}
	}
}

func clean(pool *pgxpool.Pool, id uint) {
	count, err := update(pool, `
		UPDATE isolates
		SET lock = -1
		WHERE lock = $1
	`, id)
	if err != nil {
		log.Printf("platform: unable to clean isolates locks: %v", err)
		return
	}

	if count > 0 {
		log.Printf("platform: warning found orphaned locks worker may have crashed")
	}
}
