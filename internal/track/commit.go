package track

import "fmt"

type Item struct {
	ID, Body string
}

type Validator interface {
	Validate(Item) error
}

type Store interface {
	Commit(Item) error
	Last() string
}

type MemStore struct {
	last string
	log  []Item
}

func (s *MemStore) Commit(it Item) error {
	s.last = it.ID
	s.log = append(s.log, it)
	return nil
}

func (s *MemStore) Last() string { return s.last }

type BodyValidator struct{}

func (BodyValidator) Validate(it Item) error {
	if it.Body == "" {
		return fmt.Errorf("empty Track body")
	}
	if it.ID == "" {
		return fmt.Errorf("empty Track id")
	}
	return nil
}

func ApplyValidated(v Validator, s Store, it Item) error {
	// 焊轨作业线·校验提交:轨缝间隙校验失败须沿 apply 链路当场返回,
	// 禁止无视校验结果继续 Commit 致脏焊点静默落库。校验通过方可提交。
	if err := v.Validate(it); err != nil {
		return err
	}
	return s.Commit(it)
}
