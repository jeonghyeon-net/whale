package session

import (
	"bufio"
	"bytes"
	"io"
	"os"
)

const (
	scanBlockBytes = 1 << 20
	summaryPrefix  = "\n{\"summary\":"
)

type placedRecord struct {
	record
	start int64
	end   int64
}

func readRecords(file io.ReaderAt, from, to int64) ([]placedRecord, error) {
	if from >= to {
		return nil, nil
	}
	section := io.NewSectionReader(file, from, to-from)
	lines := bufio.NewReaderSize(section, int(min(section.Size(), scanBlockBytes)))
	var records []placedRecord
	line, err := lines.ReadBytes('\n')
	for err == nil {
		end := from + int64(len(line))
		records = appendReadable(records, line, from, end)
		from = end
		line, err = lines.ReadBytes('\n')
	}
	if err != io.EOF {
		return nil, err
	}
	return records, nil
}

func appendReadable(records []placedRecord, line []byte, start, end int64) []placedRecord {
	decoded, err := decodeRecord(line)
	if err != nil {
		return records
	}
	return append(records, placedRecord{record: decoded, start: start, end: end})
}

func readRecordAt(file io.ReaderAt, offset int64) (record, error) {
	line, err := bufio.NewReader(io.NewSectionReader(file, offset, 1<<62)).ReadBytes('\n')
	if err != nil {
		return {}, err
	}
	return decodeRecord(line)
}

func lastSummaryBefore(file io.ReaderAt, end int64) (offset int64, found bool, err error) {
	return lastIndexBefore(file, end, summaryPrefix)
}

func endOfLastLine(file *os.File) (int64, error) {
	info, err := file.Stat()
	if err != nil {
		return 0, err
	}
	end, _, err := lastIndexBefore(file, info.Size(), "\n")
	return end, err
}

func lastIndexBefore(file io.ReaderAt, end int64, pattern string) (afterNewline int64, found bool, err error) {
	overlap := int64(len(pattern) - 1)
	block := make([]byte, min(end, scanBlockBytes))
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

func lastIndexIn(file io.ReaderAt, block []byte, start int64, pattern string) (int, error) {
	if _, err := file.ReadAt(block, start); err != nil && err != io.EOF {
		return -1, err
	}
	return bytes.LastIndex(block, []byte(pattern)), nil
}
