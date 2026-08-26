package service

import (
	"sort"
)

type CodecGroupStat struct {
	Format string `json:"format"`
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type RecordStatusStat struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type TypeTopStat struct {
	TypeID string `json:"type_id"`
	Name   string `json:"name"`
	Count  int    `json:"count"`
}

type OverviewStats struct {
	CodecGroups     []CodecGroupStat `json:"codec_groups"`
	EncodeStatus    []RecordStatusStat `json:"encode_status"`
	DecodeStatus    []RecordStatusStat `json:"decode_status"`
	TotalInputBytes int64 `json:"total_input_bytes"`
	TotalOutputBytes int64 `json:"total_output_bytes"`
	TopTypes        []TypeTopStat `json:"top_types"`
}

func (s *Service) OverviewStats() (*OverviewStats, error) {
	stats := &OverviewStats{
		CodecGroups:      make([]CodecGroupStat, 0),
		EncodeStatus:     make([]RecordStatusStat, 0),
		DecodeStatus:     make([]RecordStatusStat, 0),
		TopTypes:         make([]TypeTopStat, 0),
	}
	codecGroupMap := make(map[string]int)
	codecs := s.store.ListCodecs()
	for _, c := range codecs {
		key := c.Format + "|" + c.Status
		codecGroupMap[key]++
	}
	for k, v := range codecGroupMap {
		parts := split2(k, "|")
		stats.CodecGroups = append(stats.CodecGroups, CodecGroupStat{Format: parts[0], Status: parts[1], Count: v})
	}

	encStatusMap := make(map[string]int)
	var totalIn, totalOut int64
	typeCountMap := make(map[string]int)
	encRecords := s.store.ListEncodeRecords()
	for _, e := range encRecords {
		encStatusMap[e.Status]++
		totalIn += int64(e.InputSize)
		totalOut += int64(e.OutputSize)
		typeCountMap[e.TypeID]++
	}
	for k, v := range encStatusMap {
		stats.EncodeStatus = append(stats.EncodeStatus, RecordStatusStat{Status: k, Count: v})
	}

	decStatusMap := make(map[string]int)
	decRecords := s.store.ListDecodeRecords()
	for _, d := range decRecords {
		decStatusMap[d.Status]++
		totalIn += int64(d.InputSize)
		totalOut += int64(d.OutputSize)
		typeCountMap[d.TypeID]++
	}
	for k, v := range decStatusMap {
		stats.DecodeStatus = append(stats.DecodeStatus, RecordStatusStat{Status: k, Count: v})
	}

	stats.TotalInputBytes = totalIn
	stats.TotalOutputBytes = totalOut

	typeMap := make(map[string]string)
	types := s.store.ListTypeRegistries()
	for _, t := range types {
		typeMap[t.ID] = t.Name
	}
	var topList []TypeTopStat
	for tid, cnt := range typeCountMap {
		topList = append(topList, TypeTopStat{TypeID: tid, Name: typeMap[tid], Count: cnt})
	}
	sort.Slice(topList, func(i, j int) bool {
		if topList[i].Count == topList[j].Count {
			return topList[i].TypeID < topList[j].TypeID
		}
		return topList[i].Count > topList[j].Count
	})
	if len(topList) > 5 {
		topList = topList[:5]
	}
	stats.TopTypes = topList

	return stats, nil
}

func split2(s, sep string) [2]string {
	var res [2]string
	for i := 0; i < len(s); i++ {
		if s[i:i+len(sep)] == sep {
			res[0] = s[:i]
			res[1] = s[i+len(sep):]
			return res
		}
	}
	res[0] = s
	return res
}
