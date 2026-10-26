package filter

import (
	"context"
	"device_hub_service/redist"
	"device_hub_service/util/codec"
	"device_hub_service/util/logger"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var logService *slog.Logger = logger.GetLogger("filter timestamp")

var minValidTimestamp = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

const (
	maxFutureTimestamp = 5 * time.Minute
	backfillAge        = 24 * time.Hour

	enforceOrdering = false
)

// model for timestamp outlier detection
type RejectReason string

const (
	ReasonFuture     RejectReason = "future"
	ReasonInvalid    RejectReason = "invalid"
	ReasonOutofOrder RejectReason = "out_of_order"
)

type Rejected struct {
	Payload codec.CodecPayload
	Reason  RejectReason
}

// check window timestamp
func CheckWindow(ts, now time.Time) (RejectReason, bool) {
	switch {
	case ts.After(now.Add(maxFutureTimestamp)):
		return ReasonFuture, true
	case ts.Before(minValidTimestamp):
		return ReasonInvalid, true
	}
	return "", false
}

func lastAcceptedKey(vehicleID uint32) string {
	return fmt.Sprintf("vehicle:last_accepted_timestamp:%d", vehicleID)
}

func getLastAccepted(vehicleID uint32) (time.Time, bool) {
	val, err := redist.GetRedis().Client.Get(context.Background(), lastAcceptedKey(vehicleID)).Result()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			logService.Warn(fmt.Sprintf("vehicle %d get last accepted ts error : %s", vehicleID, err))
		}
		return time.Time{}, false
	}
	ms, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	return time.UnixMilli(ms).UTC(), true
}

func saveLastAccepted(vehicleID uint32, ts time.Time) {
	err := redist.GetRedis().Client.Set(context.Background(), lastAcceptedKey(vehicleID), ts.UnixMilli(), 0).Err()
	if err != nil {
		logService.Warn(fmt.Sprintf("vehicle %d save last accepted ts error : %s", vehicleID, err))
	}
}

func FilterValidTimestamps(vehicleID uint32, payload []codec.CodecPayload, now time.Time) ([]codec.CodecPayload, []Rejected) {
	// stateless, filter out-of-window timestamp
	candidates := make([]codec.CodecPayload, 0, len(payload))
	var rejected []Rejected
	for _, dt := range payload {
		if reason, bad := CheckWindow(dt.Timestamp, now); bad {
			rejected = append(rejected, Rejected{Payload: dt, Reason: reason})
			continue
		}
		candidates = append(candidates, dt)
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].Timestamp.Before(candidates[j].Timestamp)
	})

	// stateful, membandingkan dengan last accepted timestamp
	last, hasLast := getLastAccepted(vehicleID)
	valid := make([]codec.CodecPayload, 0, len(candidates))
	shadowOutOfOrder := 0
	backfill := 0
	for _, dt := range candidates {
		if hasLast && dt.Timestamp.Before(last) {
			if enforceOrdering {
				rejected = append(rejected, Rejected{Payload: dt, Reason: ReasonOutofOrder})
				continue
			}
			shadowOutOfOrder++
		}
		valid = append(valid, dt)
		if now.Sub(dt.Timestamp) > backfillAge {
			backfill++
		}
		if !hasLast || dt.Timestamp.After(last) {
			last, hasLast = dt.Timestamp, true
		}
	}
	if len(valid) > 0 {
		saveLastAccepted(vehicleID, last)
	}

	LogSummary(vehicleID, rejected, shadowOutOfOrder, backfill, now)
	return valid, rejected
}

// log summary
func LogSummary(vehicleID uint32, rejected []Rejected, shadowOutOfOrder, backfill int, now time.Time) {
	if len(rejected) == 0 && shadowOutOfOrder == 0 && backfill == 0 {
		return
	}
	counts := make(map[RejectReason]int)
	for _, r := range rejected {
		counts[r.Reason]++
	}
	sample := ""
	if len(rejected) > 0 {
		s := rejected[0]
		sample = fmt.Sprintf(" sample(ts=%v sat=%d reason=%s)", s.Payload.Timestamp, s.Payload.Satelites, s.Reason)
	}
	msg := fmt.Sprintf("vehicle %d rejected=%v shadow_out_of_order=%d backfill=%d server_now=%v%s", vehicleID, counts, shadowOutOfOrder, backfill, now, sample)
	// info backfill
	if len(rejected) == 0 && shadowOutOfOrder == 0 {
		logService.Info(msg)
		return
	}
	logService.Warn(msg)
}
