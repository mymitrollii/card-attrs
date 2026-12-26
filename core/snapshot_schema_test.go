package main

import (
	"context"
	"testing"

	corev1 "example.com/card-attrs/proto/core/v1"
)

func TestSnapshotRollbackAcrossSchemas(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	makeCore := func(key string) *server {
		s := newServer(dir, 8, 2)
		_, err := s.Init(ctx, &corev1.InitRequest{Keys: []*corev1.Key{{Name: key, Type: corev1.KeyType_KEY_TYPE_INT, Encoding: corev1.Encoding_ENCODING_NUM}}})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	write := func(s *server, offset int64) {
		t.Helper()
		s.loaded = true
		s.offsets[0] = offset
		if _, err := s.WriteSnapshot(ctx, &corev1.WriteSnapshotRequest{}); err != nil {
			t.Fatal(err)
		}
	}
	old := makeCore("old")
	write(old, 7)
	next := makeCore("new")
	for _, offset := range []int64{8, 9, 10} {
		write(next, offset)
	}
	result, err := old.LoadSnapshot(ctx, &corev1.LoadSnapshotRequest{})
	if err != nil || result.GetResult() != corev1.LoadResult_LOAD_RESULT_OK || result.GetOffsets()[0] != 7 || len(result.GetAttempts()) != 3 || result.GetAttempts()[0].GetResult() != corev1.AttemptResult_ATTEMPT_RESULT_SCHEMA_MISMATCH {
		t.Fatalf("rollback: %v, %v", result, err)
	}
	result, err = makeCore("foreign").LoadSnapshot(ctx, &corev1.LoadSnapshotRequest{})
	if err != nil || result.GetResult() != corev1.LoadResult_LOAD_RESULT_NONE || len(result.GetAttempts()) != 4 || result.GetAttempts()[3].GetResult() != corev1.AttemptResult_ATTEMPT_RESULT_MISSING {
		t.Fatalf("foreign schema: %v, %v", result, err)
	}
}
