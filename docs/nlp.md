<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# nlp

[API 索引](README.md) · [Go 源码](../nlp) · [维护说明](maintenance.md)

## 目录

- [`NlpAnswer`](#nlpanswer)
- [`NlpOwnthink`](#nlpownthink)
- [`NlpOwnthinkAvp`](#nlpownthinkavp)
- [`NlpOwnthinkDesc`](#nlpownthinkdesc)
- [`NlpOwnthinkEntity`](#nlpownthinkentity)
- [`NlpOwnthinkTag`](#nlpownthinktag)

<a id="nlpanswer"></a>

## NlpAnswer

```go
func NlpAnswer(question string) (string, error)
```

NlpAnswer 智能问答 [https://ownthink.com/robot.html](https://ownthink.com/robot.html) question: 问题（中文）

[源码](../nlp/nlp_interface.go)

<a id="nlpownthink"></a>

## NlpOwnthink

```go
func NlpOwnthink(word string, indicator string) (interface{}, error)
```

NlpOwnthink 知识图谱接口 [https://ownthink.com/](https://ownthink.com/) word: 中文词语 indicator: 查询类型 (entity/desc/avp/tag)

[源码](../nlp/nlp_interface.go)

<a id="nlpownthinkavp"></a>

## NlpOwnthinkAvp

```go
func NlpOwnthinkAvp(word string) ([]AvpItem, error)
```

NlpOwnthinkAvp 知识图谱-获取属性值对

[源码](../nlp/nlp_interface.go)

<a id="nlpownthinkdesc"></a>

## NlpOwnthinkDesc

```go
func NlpOwnthinkDesc(word string) (string, error)
```

NlpOwnthinkDesc 知识图谱-获取描述

[源码](../nlp/nlp_interface.go)

<a id="nlpownthinkentity"></a>

## NlpOwnthinkEntity

```go
func NlpOwnthinkEntity(word string) (string, error)
```

NlpOwnthinkEntity 知识图谱-获取实体名称

[源码](../nlp/nlp_interface.go)

<a id="nlpownthinktag"></a>

## NlpOwnthinkTag

```go
func NlpOwnthinkTag(word string) ([]string, error)
```

NlpOwnthinkTag 知识图谱-获取标签

[源码](../nlp/nlp_interface.go)
