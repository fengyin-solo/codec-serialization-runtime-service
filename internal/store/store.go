// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"codecs/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

type Store interface {
	CreateCodec(c *model.Codec) error
	GetCodec(id string) (*model.Codec, error)
	ListCodecs() []*model.Codec
	UpdateCodec(c *model.Codec) error
	DeleteCodec(id string) error

	CreateTypeRegistry(t *model.TypeRegistry) error
	GetTypeRegistry(id string) (*model.TypeRegistry, error)
	ListTypeRegistries() []*model.TypeRegistry
	UpdateTypeRegistry(t *model.TypeRegistry) error
	DeleteTypeRegistry(id string) error
	GetTypeRegistryByGoType(goType string) (*model.TypeRegistry, error)
	BatchCreateTypeRegistry(items []*model.TypeRegistry) error

	CreateEncodeRecord(e *model.EncodeRecord) error
	GetEncodeRecord(id string) (*model.EncodeRecord, error)
	ListEncodeRecords() []*model.EncodeRecord
	UpdateEncodeRecord(e *model.EncodeRecord) error
	DeleteEncodeRecord(id string) error
	BatchDeleteEncodeRecords(ids []string) (int, error)

	CreateDecodeRecord(d *model.DecodeRecord) error
	GetDecodeRecord(id string) (*model.DecodeRecord, error)
	ListDecodeRecords() []*model.DecodeRecord
	UpdateDecodeRecord(d *model.DecodeRecord) error
	DeleteDecodeRecord(id string) error
	BatchDeleteDecodeRecords(ids []string) (int, error)

	CreateSchemaVersion(s *model.SchemaVersion) error
	GetSchemaVersion(id string) (*model.SchemaVersion, error)
	ListSchemaVersions() []*model.SchemaVersion
	UpdateSchemaVersion(s *model.SchemaVersion) error
	DeleteSchemaVersion(id string) error
	GetSchemaVersionByTypeAndVersion(typeID, version string) (*model.SchemaVersion, error)

	CreateConversionLog(c *model.ConversionLog) error
	GetConversionLog(id string) (*model.ConversionLog, error)
	ListConversionLogs() []*model.ConversionLog
	UpdateConversionLog(c *model.ConversionLog) error
	DeleteConversionLog(id string) error
}
