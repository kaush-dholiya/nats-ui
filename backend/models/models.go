package models

type Connection struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
	Timeout  int    `json:"timeout"` // API timeout in seconds (0 = default 30s)
}

type ConnectRequest struct {
	ConnectionID string `json:"connectionId"`
}

type PublishRequest struct {
	Subject string            `json:"subject"`
	Payload string            `json:"payload"`
	Format  string            `json:"format,omitempty"` // "text" (default) or "protobuf"
	Headers map[string]string `json:"headers,omitempty"`
}

type RequestReplyRequest struct {
	Subject string            `json:"subject"`
	Payload string            `json:"payload"`
	Format  string            `json:"format,omitempty"` // "text" (default) or "protobuf"
	Headers map[string]string `json:"headers,omitempty"`
	Timeout int               `json:"timeout"` // seconds, 0 = default 5s
}

type RequestReplyResponse struct {
	Subject       string            `json:"subject"`
	Payload       string            `json:"payload"`
	PayloadFormat string            `json:"payloadFormat"` // "text", "protobuf" (decoded to JSON) or "base64"
	Headers       map[string]string `json:"headers,omitempty"`
	Elapsed       int64             `json:"elapsed"` // milliseconds
}

type SubscribeRequest struct {
	Subject       string         `json:"subject"`
	ContentFilter *ContentFilter `json:"contentFilter,omitempty"`
}

// ContentFilter is the killer feature — filter messages by their content
type ContentFilter struct {
	Type          string `json:"type"`          // "contains", "regex", "jsonpath", "exact"
	Field         string `json:"field"`         // For jsonpath: e.g. "$.user.id"
	Value         string `json:"value"`         // The value to match against
	Negate        bool   `json:"negate"`        // If true, exclude matching messages
	CaseSensitive bool   `json:"caseSensitive"` // If false, perform case-insensitive matching
}

type StreamInfo struct {
	Name         string   `json:"name"`
	Subjects     []string `json:"subjects"`
	Messages     uint64   `json:"messages"`
	Bytes        uint64   `json:"bytes"`
	Consumers    int      `json:"consumers"`
	NumSubjects  uint64   `json:"numSubjects"`
	Replicas     int      `json:"replicas"`
	Storage      string   `json:"storage"`      // "file" | "memory"
	Retention    string   `json:"retention"`    // "limits" | "workqueue" | "interest"
	MaxMsgs      int64    `json:"maxMsgs"`      // -1 = unlimited
	MaxBytes     int64    `json:"maxBytes"`     // -1 = unlimited
	MaxAge       int64    `json:"maxAge"`       // seconds, 0 = unlimited
	MaxConsumers int      `json:"maxConsumers"` // -1 = unlimited
}

// StreamConfigRequest is used for both create and update operations.
// Duration fields (MaxAge, DuplicateWindow) are in seconds; 0 means disabled/unlimited.
// Limit fields (MaxBytes, MaxMsgs, MaxMsgSize, MaxConsumers) use -1 for unlimited.
type StreamConfigRequest struct {
	Name                 string            `json:"name"`
	Subjects             []string          `json:"subjects"`
	Description          string            `json:"description"`
	Storage              string            `json:"storage"`   // "file" | "memory"
	Retention            string            `json:"retention"` // "limits" | "workqueue" | "interest"
	Replicas             int               `json:"replicas"`
	MaxAge               int64             `json:"maxAge"`     // seconds, 0 = no limit
	MaxBytes             int64             `json:"maxBytes"`   // -1 = unlimited
	MaxMsgs              int64             `json:"maxMsgs"`    // -1 = unlimited
	MaxMsgSize           int32             `json:"maxMsgSize"` // -1 = unlimited
	MaxMsgsPerSubject    int64             `json:"maxMsgsPerSubject"`
	MaxConsumers         int               `json:"maxConsumers"` // -1 = unlimited
	Discard              string            `json:"discard"`      // "old" | "new"
	DiscardNewPerSubject bool              `json:"discardNewPerSubject"`
	DuplicateWindow      int64             `json:"duplicateWindow"` // seconds, 0 = default
	NoAck                bool              `json:"noAck"`
	AllowRollup          bool              `json:"allowRollup"`
	AllowDirect          bool              `json:"allowDirect"`
	MirrorDirect         bool              `json:"mirrorDirect"`
	DenyDelete           bool              `json:"denyDelete"`
	DenyPurge            bool              `json:"denyPurge"`
	Compression          string            `json:"compression"` // "" | "s2"
	FirstSeq             uint64            `json:"firstSeq"`
	AllowMsgTTL          bool              `json:"allowMsgTTL"`
	AllowAtomicPublish   bool              `json:"allowAtomicPublish"`
	AllowBatchPublish    bool              `json:"allowBatchPublish"`
	Metadata             map[string]string `json:"metadata"`
}

// StreamFullConfig is returned by GET /streams/:stream and used to pre-populate the edit form.
type StreamFullConfig struct {
	Name                 string            `json:"name"`
	Subjects             []string          `json:"subjects"`
	Description          string            `json:"description"`
	Storage              string            `json:"storage"`
	Retention            string            `json:"retention"`
	Replicas             int               `json:"replicas"`
	MaxAge               int64             `json:"maxAge"`
	MaxBytes             int64             `json:"maxBytes"`
	MaxMsgs              int64             `json:"maxMsgs"`
	MaxMsgSize           int32             `json:"maxMsgSize"`
	MaxMsgsPerSubject    int64             `json:"maxMsgsPerSubject"`
	MaxConsumers         int               `json:"maxConsumers"`
	Discard              string            `json:"discard"`
	DiscardNewPerSubject bool              `json:"discardNewPerSubject"`
	DuplicateWindow      int64             `json:"duplicateWindow"`
	NoAck                bool              `json:"noAck"`
	AllowRollup          bool              `json:"allowRollup"`
	AllowDirect          bool              `json:"allowDirect"`
	MirrorDirect         bool              `json:"mirrorDirect"`
	DenyDelete           bool              `json:"denyDelete"`
	DenyPurge            bool              `json:"denyPurge"`
	Compression          string            `json:"compression"`
	FirstSeq             uint64            `json:"firstSeq"`
	AllowMsgTTL          bool              `json:"allowMsgTTL"`
	AllowAtomicPublish   bool              `json:"allowAtomicPublish"`
	AllowBatchPublish    bool              `json:"allowBatchPublish"`
	Metadata             map[string]string `json:"metadata"`
	// State
	Messages  uint64 `json:"messages"`
	Bytes     uint64 `json:"bytes"`
	Consumers int    `json:"consumers"`
}

type PaginatedStreams struct {
	Streams []StreamInfo `json:"streams"`
	Total   int          `json:"total"`
	Offset  int          `json:"offset"`
	Limit   int          `json:"limit"`
}

type ConsumerInfo struct {
	Name            string `json:"name"`
	StreamName      string `json:"streamName,omitempty"` // Added for consumers list view
	DeliverPolicy   string `json:"deliverPolicy"`
	AckPolicy       string `json:"ackPolicy"`
	FilterSubject   string `json:"filterSubject"`
	PendingMessages uint64 `json:"pendingMessages"` // undelivered messages in stream
	AckPending      int    `json:"ackPending"`      // delivered but not yet acked (lag)
	WaitingPulls    int    `json:"waitingPulls"`    // outstanding pull requests (pull consumers)
	TotalDelivered  uint64 `json:"totalDelivered"`  // total messages delivered to this consumer
	IsPull          bool   `json:"isPull"`          // true = pull consumer, false = push consumer
	DeliverSubject  string `json:"deliverSubject"`  // push deliver subject (empty for pull)
	PausedUntil     string `json:"pausedUntil,omitempty"`
}

type PaginatedConsumers struct {
	Consumers []ConsumerInfo `json:"consumers"`
	Total     int            `json:"total"`
	Offset    int            `json:"offset"`
	Limit     int            `json:"limit"`
}

type ReplayRequest struct {
	TargetSubject string `json:"targetSubject"` // empty = use original subject of each message
	StartSeq      uint64 `json:"startSeq"`      // 0 = from beginning
	EndSeq        uint64 `json:"endSeq"`        // 0 = to end
	StartTime     int64  `json:"startTime"`     // ms epoch, 0 = no filter
	EndTime       int64  `json:"endTime"`       // ms epoch, 0 = no filter
	DelayMs       int    `json:"delayMs"`       // ms between messages, 0 = no delay
	Limit         int    `json:"limit"`         // max messages to replay, 0 = use default (500)
}

type ReplayResult struct {
	Replayed int    `json:"replayed"`
	Skipped  int    `json:"skipped"`
	Error    string `json:"error,omitempty"`
}

type MessageEnvelope struct {
	Subject   string            `json:"subject"`
	Payload   string            `json:"payload"`
	Headers   map[string]string `json:"headers"`
	Timestamp int64             `json:"timestamp"`
	Sequence  uint64            `json:"sequence,omitempty"`
	Matched   bool              `json:"matched"`             // did it match content filter?
	MatchPath string            `json:"matchPath,omitempty"` // which path matched
}

type WSMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type ServerInfo struct {
	Name       string `json:"name"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Version    string `json:"version"`
	MaxPayload int64  `json:"maxPayload"`
	JetStream  bool   `json:"jetstream"`
}

type KVBucketInfo struct {
	Name       string `json:"name"`
	Entries    uint64 `json:"entries"`
	Bytes      uint64 `json:"bytes"`
	CreatedAt  int64  `json:"createdAt"`
	LastUpdate int64  `json:"lastUpdate"`
}

type PaginatedKVBuckets struct {
	Buckets []KVBucketInfo `json:"buckets"`
	Total   int            `json:"total"`
	Offset  int            `json:"offset"`
	Limit   int            `json:"limit"`
}

type KVEntry struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	Bytes     int    `json:"bytes"`
	Timestamp int64  `json:"timestamp"`
	Revision  uint64 `json:"revision"`
	Operation string `json:"operation"` // "PUT" or "DEL"
}

type PaginatedKVEntries struct {
	Entries []KVEntry `json:"entries"`
	Total   int       `json:"total"`
	Offset  int       `json:"offset"`
	Limit   int       `json:"limit"`
}

// ConnectionStats mirrors nats.go's Statistics — raw I/O counters for the active connection.
type ConnectionStats struct {
	InMsgs     uint64 `json:"inMsgs"`
	OutMsgs    uint64 `json:"outMsgs"`
	InBytes    uint64 `json:"inBytes"`
	OutBytes   uint64 `json:"outBytes"`
	Reconnects uint64 `json:"reconnects"`
}

// JetStreamHealth summarizes account-level JetStream resource usage vs configured limits.
// Limit fields are -1 when the account has no limit configured.
type JetStreamHealth struct {
	Memory         uint64 `json:"memory"`
	MemoryLimit    int64  `json:"memoryLimit"`
	Store          uint64 `json:"store"`
	StoreLimit     int64  `json:"storeLimit"`
	Streams        int    `json:"streams"`
	StreamsLimit   int    `json:"streamsLimit"`
	Consumers      int    `json:"consumers"`
	ConsumersLimit int    `json:"consumersLimit"`
	APITotal       uint64 `json:"apiTotal"`
	APIErrors      uint64 `json:"apiErrors"`
}

// SlowConsumer flags a consumer that looks stalled or backed up, for the observability view.
type SlowConsumer struct {
	ConsumerInfo
	Reason string `json:"reason"` // why it was flagged, e.g. "high ack-pending"
}

// HealthInfo is the payload for GET /connections/:id/health — powers the Dashboard's
// observability section (connection stats, JetStream account health, slow consumers).
type HealthInfo struct {
	Connection    ConnectionStats  `json:"connection"`
	JetStream     *JetStreamHealth `json:"jetstream,omitempty"`
	SlowConsumers []SlowConsumer   `json:"slowConsumers"`
}

// ConsumerConfigRequest is used for consumer create/update and returned by
// GET /streams/:stream/consumers/:consumer to pre-populate the edit form.
// Duration fields are in seconds; 0 means default/disabled.
type ConsumerConfigRequest struct {
	Name              string            `json:"name"`
	Description       string            `json:"description"`
	FilterSubjects    []string          `json:"filterSubjects"`
	DeliverPolicy     string            `json:"deliverPolicy"` // all | last | new | last_per_subject | by_start_sequence | by_start_time
	StartSeq          uint64            `json:"startSeq"`
	StartTime         string            `json:"startTime"` // RFC3339
	AckPolicy         string            `json:"ackPolicy"` // none | all | explicit
	AckWait           int64             `json:"ackWait"`   // seconds
	MaxDeliver        int               `json:"maxDeliver"`
	MaxAckPending     int               `json:"maxAckPending"`
	ReplayPolicy      string            `json:"replayPolicy"` // instant | original
	MaxWaiting        int               `json:"maxWaiting"`   // pull only
	InactiveThreshold int64             `json:"inactiveThreshold"`
	DeliverSubject    string            `json:"deliverSubject"` // non-empty = push consumer
	DeliverGroup      string            `json:"deliverGroup"`
	HeadersOnly       bool              `json:"headersOnly"`
	Metadata          map[string]string `json:"metadata"`
}

// BulkDeleteStreamsRequest is the body of POST /streams/bulk-delete.
type BulkDeleteStreamsRequest struct {
	Streams []string `json:"streams"`
}

// ConsumerRef identifies a consumer within a connection.
type ConsumerRef struct {
	StreamName string `json:"streamName"`
	Name       string `json:"name"`
}

// BulkDeleteConsumersRequest is the body of POST /consumers/bulk-delete.
type BulkDeleteConsumersRequest struct {
	Consumers []ConsumerRef `json:"consumers"`
}

// BulkDeleteFailure describes one item a bulk delete could not remove.
type BulkDeleteFailure struct {
	Name  string `json:"name"` // consumers are reported as "stream/consumer"
	Error string `json:"error"`
}

// BulkDeleteResult reports a bulk delete, which may succeed only partially.
type BulkDeleteResult struct {
	Deleted int                 `json:"deleted"`
	Failed  []BulkDeleteFailure `json:"failed"`
}
