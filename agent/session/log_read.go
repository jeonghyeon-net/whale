package session

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"sync"
)

const (
	scanBlockBytes  = 1 << 20
	lineBufferBytes = 32 << 10
	summaryPrefix   = "\n{\"summary\":"
)

var (
	summaryPrefixBytes = []byte(summaryPrefix)
	newlineBytes       = []byte("\n")
	scanBufferPool     = sync.Pool{New: func() any { return new([]byte) }}
	lineBufferPool     = sync.Pool{New: func() any {
		buffer := make([]byte, lineBufferBytes)
		return &buffer
	}}
)

type placedRecord struct {
	record
	start int64
	end   int64
}

func readRecords(file io.ReaderAt, from, to int64) ([]placedRecord, error) {
	var records []placedRecord
	err := scanLines(file, from, to, func(line []byte, start, end int64) {
		records = appendReadable(records, line, start, end)
	})
	if err != nil {
		return nil, err
	}
	return records, nil
}

func scanLines(file io.ReaderAt, from, to int64, visit func(line []byte, start, end int64)) error {
	return scanLinesWhile(file, from, to, func(line []byte, start, end int64) bool {
		visit(line, start, end)
		return true
	})
}

func scanLinesWhile(file io.ReaderAt, from, to int64, visit func(line []byte, start, end int64) bool) error {
	if from >= to {
		return nil
	}
	section := io.NewSectionReader(file, from, to-from)
	lines := bufio.NewReaderSize(section, int(min(section.Size(), scanBlockBytes)))
	offset := from
	var long []byte
	for {
		chunk, err := lines.ReadSlice('\n')
		if err == bufio.ErrBufferFull {
			long = append(long, chunk...)
			continue
		}
		if err == nil {
			line := chunk
			if len(long) > 0 {
				long = append(long, chunk...)
				line = long
			}
			end := offset + int64(len(line))
			if !visit(line, offset, end) {
				return nil
			}
			offset = end
			long = long[:0]
			continue
		}
		if err == io.EOF {
			return nil
		}
		return err
	}
}

func appendReadable(records []placedRecord, line []byte, start, end int64) []placedRecord {
	decoded, err := decodeRecord(line)
	if err != nil {
		return records
	}
	return append(records, placedRecord{record: decoded, start: start, end: end})
}

func readRecordAt(file io.ReaderAt, offset int64) (record, error) {
	if offset < 0 {
		return record{}, errors.New("negative record offset")
	}
	bufferPointer := lineBufferPool.Get().(*[]byte)
	defer lineBufferPool.Put(bufferPointer)
	buffer := *bufferPointer
	position := offset
	var long []byte
	for {
		n, err := file.ReadAt(buffer, position)
		if n > 0 {
			data := buffer[:n]
			if newline := bytes.IndexByte(data, '\n'); newline >= 0 {
				line := data[:newline+1]
				if len(long) > 0 {
					long = append(long, line...)
					line = long
				}
				return decodeRecord(line)
			}
			long = append(long, data...)
			position += int64(n)
		}
		if err != nil {
			if err == io.EOF {
				return record{}, io.EOF
			}
			return record{}, err
		}
		if n == 0 {
			return record{}, io.EOF
		}
	}
}

func lastSummaryBefore(file io.ReaderAt, end int64) (offset int64, found bool, err error) {
	return lastIndexBefore(file, end, summaryPrefixBytes)
}

func endOfLastLine(file *os.File) (int64, error) {
	info, err := file.Stat()
	if err != nil {
		return 0, err
	}
	end, _, err := lastIndexBefore(file, info.Size(), newlineBytes)
	return end, err
}

func lastIndexBefore(file io.ReaderAt, end int64, pattern []byte) (afterNewline int64, found bool, err error) {
	overlap := int64(len(pattern) - 1)
	if end <= overlap {
		return 0, false, nil
	}
	size := min(end, int64(scanBlockBytes))
	blockPointer := scanBufferPool.Get().(*[]byte)
	defer func() {
		if cap(*blockPointer) <= scanBlockBytes {
			scanBufferPool.Put(blockPointer)
		}
	}()
	if int64(cap(*blockPointer)) < size {
		*blockPointer = make([]byte, size)
	}
	block := (*blockPointer)[:size]
	index := -1
	for index < 0 && err == nil && end > overlap {
		start := max(0, end-int64(len(block)))
		index, err = lastIndexIn(file, block[:end-start], start, pattern)
		afterNewline = start + int64(index) + 1
		end = start + min(overlap, start)
	}
	if index < 0 || err != nil {
		return 0, false, err
	}
	return afterNewline, true, nil
}

func lastIndexIn(file io.ReaderAt, block []byte, start int64, pattern []byte) (int, error) {
	n, err := file.ReadAt(block, start)
	if err != nil && err != io.EOF {
		return -1, err
	}
	return bytes.LastIndex(block[:n], pattern), nil
}
