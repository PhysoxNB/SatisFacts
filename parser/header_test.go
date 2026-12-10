package parser

import (
	"encoding/binary"
	"fmt"
	"testing"
)

// headerBuilder writes a synthetic save header byte-for-byte the way the real
// game does, so ParseHeader's version-branching can be regression-tested
// without needing an actual save file for every header version.
type headerBuilder struct {
	buf []byte
}

func (b *headerBuilder) i32(v int32) *headerBuilder {
	var tmp [4]byte
	binary.LittleEndian.PutUint32(tmp[:], uint32(v))
	b.buf = append(b.buf, tmp[:]...)
	return b
}

func (b *headerBuilder) i64(v int64) *headerBuilder {
	var tmp [8]byte
	binary.LittleEndian.PutUint64(tmp[:], uint64(v))
	b.buf = append(b.buf, tmp[:]...)
	return b
}

func (b *headerBuilder) u8(v uint8) *headerBuilder {
	b.buf = append(b.buf, v)
	return b
}

func (b *headerBuilder) bytes(n int) *headerBuilder {
	b.buf = append(b.buf, make([]byte, n)...)
	return b
}

// asciiString writes an FString: positive length prefix (including the null
// terminator) followed by the ASCII bytes and a trailing 0x00.
func (b *headerBuilder) asciiString(s string) *headerBuilder {
	if s == "" {
		return b.i32(0)
	}
	b.i32(int32(len(s) + 1))
	b.buf = append(b.buf, s...)
	b.buf = append(b.buf, 0)
	return b
}

// buildHeader constructs a byte stream matching ParseHeader's field order for
// a given SaveHeaderType (13 and up).
func buildHeader(headerType int32) []byte {
	b := &headerBuilder{}
	b.i32(headerType) // SaveHeaderType
	b.i32(42)         // SaveVersion
	b.i32(12345)      // BuildVersion

	if headerType >= HeaderAddedSaveName {
		b.asciiString("MySave")
	}
	b.asciiString("Persistent_Level")
	b.asciiString("")
	b.asciiString("TestSession")
	b.i32(100) // PlayDurationSeconds
	b.i64(0)   // SaveDateTime ticks
	b.u8(1)    // SessionVisibility

	if headerType >= HeaderUE425EngineUpdate {
		b.i32(7) // FEditorObjectVersion
	}
	if headerType >= HeaderAddedModdingParams {
		b.asciiString("")
		b.i32(0) // IsModdedSave
	}
	if headerType >= HeaderAddedSaveIdentifier {
		b.asciiString("save-id-123")
	}
	if headerType >= HeaderAddedWorldPartition {
		b.i32(1) // PartitionEnabledFlag
	}

	// FMD5Hash: "is valid" flag + 16 hash bytes, then the creative flag.
	// Same layout as the real v13/v14 saves.
	b.i32(1)
	b.bytes(16)
	b.i32(1) // CreativeModeEnabled

	return b.buf
}

func TestParseHeaderConsumesExactBytes(t *testing.T) {
	for _, headerType := range []int32{13, 14, 15} {
		t.Run(fmt.Sprintf("v%d", headerType), func(t *testing.T) {
			buf := buildHeader(headerType)
			r := NewBinaryReader(buf)

			header, _, err := ParseHeader(r)
			if err != nil {
				t.Fatalf("ParseHeader(v%d) returned error: %v", headerType, err)
			}
			if header.SaveHeaderType != headerType {
				t.Errorf("SaveHeaderType = %d, want %d", header.SaveHeaderType, headerType)
			}
			if r.Position() != len(buf) {
				t.Errorf("ParseHeader(v%d) consumed %d bytes, want exactly %d (all of the header) - "+
					"a mismatch here desyncs everything parsed after the header",
					headerType, r.Position(), len(buf))
			}
			if header.CreativeModeEnabled != 1 {
				t.Errorf("CreativeModeEnabled = %d, want 1 (field got mapped to the wrong offset)", header.CreativeModeEnabled)
			}
		})
	}
}

// Copied from the end of a real v14 header (Zentrallager(6).sav): valid flag,
// hash, creative flag 0. The hash ends in non-zero bytes, which is exactly
// what we used to report as "creative mode on".
func TestParseHeaderCreativeFlagRealBytes(t *testing.T) {
	buf := buildHeader(14)
	tail := []byte{
		0x01, 0x00, 0x00, 0x00,
		0x5c, 0xc7, 0x6e, 0xcf, 0x34, 0x1d, 0xc0, 0x1b, 0x66, 0xf2, 0x76, 0x23, 0x6c, 0x37, 0x54, 0xff,
		0x00, 0x00, 0x00, 0x00,
	}
	copy(buf[len(buf)-len(tail):], tail)

	header, _, err := ParseHeader(NewBinaryReader(buf))
	if err != nil {
		t.Fatal(err)
	}
	if header.CreativeModeEnabled != 0 {
		t.Errorf("CreativeModeEnabled = %d, want 0", header.CreativeModeEnabled)
	}
}
