# Codec Serialization Service

纯 Go 标准库实现的编解码与序列化服务，支持 JSON/XML 真实编解码、类型注册、编解码记录、版本管理与转换日志。

## 运行

```bash
cd origin
go run ./cmd/server
```

默认监听 `:8080`，可通过环境变量 `PORT` 或 `ADDR` 修改。

## API 列表

### Codec
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/codecs | 创建编码器 |
| GET | /api/codecs | 列表（支持 format、status、keyword 筛选） |
| GET | /api/codecs/{id} | 详情 |
| PUT | /api/codecs/{id} | 更新（含状态机校验） |
| DELETE | /api/codecs/{id} | 删除 |

### TypeRegistry
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/type-registries | 注册类型 |
| GET | /api/type-registries | 列表（支持 codec_id、keyword 筛选） |
| GET | /api/type-registries/{id} | 详情 |
| PUT | /api/type-registries/{id} | 更新 |
| DELETE | /api/type-registries/{id} | 删除 |
| POST | /api/type-registries/batch | 批量注册 |

### EncodeRecord
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/encode-records | 创建记录 |
| GET | /api/encode-records | 列表（支持 codec_id、status 筛选） |
| GET | /api/encode-records/{id} | 详情 |
| PUT | /api/encode-records/{id} | 更新 |
| DELETE | /api/encode-records/{id} | 删除 |
| POST | /api/encode-records/batch-delete | 批量删除 |

### DecodeRecord
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/decode-records | 创建记录 |
| GET | /api/decode-records | 列表（支持 codec_id、status 筛选） |
| GET | /api/decode-records/{id} | 详情 |
| PUT | /api/decode-records/{id} | 更新 |
| DELETE | /api/decode-records/{id} | 删除 |
| POST | /api/decode-records/batch-delete | 批量删除 |

### SchemaVersion
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/schema-versions | 创建版本 |
| GET | /api/schema-versions | 列表（支持 type_id 筛选） |
| GET | /api/schema-versions/{id} | 详情 |
| PUT | /api/schema-versions/{id} | 更新 |
| DELETE | /api/schema-versions/{id} | 删除 |

### ConversionLog
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/conversion-logs | 创建转换记录 |
| GET | /api/conversion-logs | 列表（支持 from_codec_id、to_codec_id、status 筛选） |
| GET | /api/conversion-logs/{id} | 详情 |
| PUT | /api/conversion-logs/{id} | 更新 |
| DELETE | /api/conversion-logs/{id} | 删除 |

### 业务接口
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/records/encode | 真实编码（json/xml），落 EncodeRecord |
| POST | /api/records/decode | 真实解码（json/xml），落 DecodeRecord |
| GET | /api/stats/overview | 聚合统计：分组、吞吐、Top 类型 |

## 实体清单

1. Codec — 编码器（含状态机 active/deprecated）
2. TypeRegistry — 类型注册（GoType 唯一）
3. EncodeRecord — 编码记录（真实编解码后落库）
4. DecodeRecord — 解码记录（真实编解码后落库）
5. SchemaVersion — Schema 版本（TypeID+Version 唯一）
6. ConversionLog — 格式转换日志
