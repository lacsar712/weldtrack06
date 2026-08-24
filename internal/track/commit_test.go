package track

import (
	"errors"
	"strings"
	"testing"
)

// failValidator 固定返回越界错误,模拟焊轨轨缝间隙校验报越界的场景。
type failValidator struct{}

func (failValidator) Validate(it Item) error {
	return errors.New("rail gap out of bounds")
}

// passValidator 校验通过。
type passValidator struct{}

func (passValidator) Validate(it Item) error { return nil }

// recorderStore 记录是否被 Commit,用于断言脏焊点是否落库。
type recorderStore struct {
	committed []Item
}

func (s *recorderStore) Commit(it Item) error {
	s.committed = append(s.committed, it)
	return nil
}

func (s *recorderStore) Last() string {
	if len(s.committed) == 0 {
		return ""
	}
	return s.committed[len(s.committed)-1].ID
}

// 焊轨作业线·校验提交回归:轨缝间隙校验失败须沿 apply 链路当场返回,
// 禁止无视校验结果继续 Commit 致脏焊点静默落库。
func TestApplyValidated_RejectsWhenValidationFails(t *testing.T) {
	v := failValidator{}
	s := &recorderStore{}
	it := Item{ID: "WLD-701", Body: "gap=12.4"}

	err := ApplyValidated(v, s, it)

	if err == nil {
		t.Fatalf("ApplyValidated: 校验失败应返回错误,得到 nil(脏焊点将静默落库)")
	}
	if !strings.Contains(err.Error(), "out of bounds") {
		t.Fatalf("ApplyValidated: 应上浮校验原始错误,得到 %q", err)
	}
	if len(s.committed) != 0 {
		t.Fatalf("ApplyValidated: 校验失败不应 Commit,但脏焊点已落库 %d 条", len(s.committed))
	}
	if s.Last() != "" {
		t.Fatalf("ApplyValidated: 校验失败不应更新 Last,得到 %q", s.Last())
	}
}

func TestApplyValidated_CommitsWhenValidationPasses(t *testing.T) {
	v := passValidator{}
	s := &recorderStore{}
	it := Item{ID: "WLD-702", Body: "gap=7.0"}

	if err := ApplyValidated(v, s, it); err != nil {
		t.Fatalf("ApplyValidated: 校验通过应成功提交,得到 %v", err)
	}
	if len(s.committed) != 1 || s.committed[0].ID != "WLD-702" {
		t.Fatalf("ApplyValidated: 校验通过应落库该焊点,得到 %+v", s.committed)
	}
	if s.Last() != "WLD-702" {
		t.Fatalf("ApplyValidated: 校验通过应更新 Last,得到 %q", s.Last())
	}
}
