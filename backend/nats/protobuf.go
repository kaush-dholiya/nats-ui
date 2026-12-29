package nats

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Payload formats accepted by publish and request/reply.
const (
	PayloadFormatText     = "text"
	PayloadFormatProtobuf = "protobuf"
	PayloadFormatBase64   = "base64"
)

// Protobuf wire types.
const (
	wireVarint  = 0
	wireFixed64 = 1
	wireBytes   = 2
	wireFixed32 = 5
)

// encodePayload converts the user-entered payload into wire bytes for the
// requested format.
func encodePayload(payload, format string) ([]byte, error) {
	if format != PayloadFormatProtobuf {
		return []byte(payload), nil
	}
	data, err := jsonToProtobuf(payload)
	if err != nil {
		return nil, fmt.Errorf("protobuf encode: %w", err)
	}
	return data, nil
}

// jsonToProtobuf encodes a JSON object as a protobuf message without a schema.
// Field numbers are assigned by key order: the first key is field 1, the second
// field 2, and so on (a null value skips its number). Integers are varints,
// other numbers doubles, strings length-delimited, nested objects embedded
// messages and arrays repeated fields.
func jsonToProtobuf(payload string) ([]byte, error) {
	if strings.TrimSpace(payload) == "" {
		return []byte{}, nil
	}
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, fmt.Errorf("payload must be a JSON object")
	}
	var buf bytes.Buffer
	if err := encodeObject(dec, &buf); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected data after JSON object")
	}
	return buf.Bytes(), nil
}

// encodeObject encodes the members of an object whose opening '{' has already
// been consumed, through its closing '}'.
func encodeObject(dec *json.Decoder, buf *bytes.Buffer) error {
	field := 0
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return err
		}
		key := keyTok.(string)
		field++
		if err := encodeValue(dec, buf, field, key); err != nil {
			return err
		}
	}
	_, err := dec.Token() // '}'
	return err
}

func encodeValue(dec *json.Decoder, buf *bytes.Buffer, field int, key string) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	switch v := tok.(type) {
	case nil:
		return nil
	case bool:
		appendTag(buf, field, wireVarint)
		if v {
			appendVarint(buf, 1)
		} else {
			appendVarint(buf, 0)
		}
	case string:
		appendTag(buf, field, wireBytes)
		appendVarint(buf, uint64(len(v)))
		buf.WriteString(v)
	case json.Number:
		return encodeNumber(buf, field, key, v)
	case json.Delim:
		switch v {
		case '{':
			var nested bytes.Buffer
			if err := encodeObject(dec, &nested); err != nil {
				return err
			}
			appendTag(buf, field, wireBytes)
			appendVarint(buf, uint64(nested.Len()))
			buf.Write(nested.Bytes())
		case '[':
			for dec.More() {
				if err := encodeValue(dec, buf, field, key); err != nil {
					return err
				}
			}
			_, err := dec.Token() // ']'
			return err
		}
	}
	return nil
}

func encodeNumber(buf *bytes.Buffer, field int, key string, n json.Number) error {
	s := n.String()
	if !strings.ContainsAny(s, ".eE") {
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			appendTag(buf, field, wireVarint)
			appendVarint(buf, uint64(i))
			return nil
		}
		if u, err := strconv.ParseUint(s, 10, 64); err == nil {
			appendTag(buf, field, wireVarint)
			appendVarint(buf, u)
			return nil
		}
		return fmt.Errorf("field %q: integer %s out of range", key, s)
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("field %q: %w", key, err)
	}
	appendTag(buf, field, wireFixed64)
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], math.Float64bits(f))
	buf.Write(b[:])
	return nil
}

func appendTag(buf *bytes.Buffer, field, wireType int) {
	appendVarint(buf, uint64(field)<<3|uint64(wireType))
}

func appendVarint(buf *bytes.Buffer, v uint64) {
	var b [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(b[:], v)
	buf.Write(b[:n])
}

// decodeReplyPayload renders a reply for display. In protobuf mode it decodes
// the wire format into JSON keyed by field number; anything that is not valid
// protobuf falls back to text, or base64 when the bytes are not UTF-8.
func decodeReplyPayload(data []byte, format string) (string, string) {
	if format == PayloadFormatProtobuf && len(data) > 0 {
		if out, ok := protobufToJSON(data); ok {
			return out, PayloadFormatProtobuf
		}
	}
	if utf8.Valid(data) {
		return string(data), PayloadFormatText
	}
	return base64.StdEncoding.EncodeToString(data), PayloadFormatBase64
}

// protoField is one decoded field; repeated occurrences are merged into values.
type protoField struct {
	number int
	values []json.RawMessage
}

// protobufToJSON decodes a protobuf message without a schema, emitting an
// object whose keys are field numbers in the order they first appear.
func protobufToJSON(data []byte) (string, bool) {
	raw, ok := decodeMessage(data, 0)
	if !ok {
		return "", false
	}
	var out bytes.Buffer
	if err := json.Indent(&out, raw, "", "  "); err != nil {
		return "", false
	}
	return out.String(), true
}

const maxProtoDepth = 32

func decodeMessage(data []byte, depth int) (json.RawMessage, bool) {
	if depth > maxProtoDepth {
		return nil, false
	}
	var fields []*protoField
	index := map[int]*protoField{}
	for len(data) > 0 {
		tag, n := binary.Uvarint(data)
		if n <= 0 {
			return nil, false
		}
		data = data[n:]
		number, wireType := int(tag>>3), int(tag&7)
		if number <= 0 || number > 1<<29-1 {
			return nil, false
		}

		var value json.RawMessage
		switch wireType {
		case wireVarint:
			v, n := binary.Uvarint(data)
			if n <= 0 {
				return nil, false
			}
			data = data[n:]
			value = varintJSON(v)
		case wireFixed64:
			if len(data) < 8 {
				return nil, false
			}
			value = fixed64JSON(binary.LittleEndian.Uint64(data[:8]))
			data = data[8:]
		case wireFixed32:
			if len(data) < 4 {
				return nil, false
			}
			value = fixed32JSON(binary.LittleEndian.Uint32(data[:4]))
			data = data[4:]
		case wireBytes:
			l, n := binary.Uvarint(data)
			if n <= 0 || l > uint64(len(data)-n) {
				return nil, false
			}
			chunk := data[n : n+int(l)]
			data = data[n+int(l):]
			value = bytesJSON(chunk, depth)
		default:
			return nil, false
		}

		f, seen := index[number]
		if !seen {
			f = &protoField{number: number}
			index[number] = f
			fields = append(fields, f)
		}
		f.values = append(f.values, value)
	}

	var out bytes.Buffer
	out.WriteByte('{')
	for i, f := range fields {
		if i > 0 {
			out.WriteByte(',')
		}
		fmt.Fprintf(&out, `"%d":`, f.number)
		if len(f.values) == 1 {
			out.Write(f.values[0])
			continue
		}
		out.WriteByte('[')
		for j, v := range f.values {
			if j > 0 {
				out.WriteByte(',')
			}
			out.Write(v)
		}
		out.WriteByte(']')
	}
	out.WriteByte('}')
	return out.Bytes(), true
}

// bytesJSON picks the most likely meaning of a length-delimited field:
// printable text, then an embedded message, then raw bytes as base64.
func bytesJSON(chunk []byte, depth int) json.RawMessage {
	if isPrintableText(chunk) {
		s, _ := json.Marshal(string(chunk))
		return s
	}
	if len(chunk) > 0 {
		if msg, ok := decodeMessage(chunk, depth+1); ok {
			return msg
		}
	}
	s, _ := json.Marshal(base64.StdEncoding.EncodeToString(chunk))
	return s
}

func isPrintableText(b []byte) bool {
	if !utf8.Valid(b) {
		return false
	}
	for _, r := range string(b) {
		if r < 0x20 && r != '\n' && r != '\r' && r != '\t' {
			return false
		}
	}
	return true
}

// varintJSON shows a varint as a signed integer when its high bit is set
// (negative int32/int64), otherwise as an unsigned integer.
func varintJSON(v uint64) json.RawMessage {
	if int64(v) < 0 {
		return json.RawMessage(strconv.FormatInt(int64(v), 10))
	}
	return json.RawMessage(strconv.FormatUint(v, 10))
}

func fixed64JSON(v uint64) json.RawMessage {
	f := math.Float64frombits(v)
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return json.RawMessage(strconv.FormatUint(v, 10))
	}
	return json.RawMessage(strconv.FormatFloat(f, 'g', -1, 64))
}

func fixed32JSON(v uint32) json.RawMessage {
	f := math.Float32frombits(v)
	if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
		return json.RawMessage(strconv.FormatUint(uint64(v), 10))
	}
	return json.RawMessage(strconv.FormatFloat(float64(f), 'g', -1, 32))
}
