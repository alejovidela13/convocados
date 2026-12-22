package repositories

import (
	"context"
	"testing"
)

func TestTransactionManagerOperacionNil(t *testing.T) {
	manager := NewTransactionManager(nil)

	err := manager.WithinTransaction(
		context.Background(),
		nil,
		nil,
	)

	if err == nil {
		t.Fatal("se esperaba un error para una operacion nil")
	}
}

func TestStoreOperacionNil(t *testing.T) {
	store := NewStore(nil)

	err := store.WithinTransaction(
		context.Background(),
		nil,
		nil,
	)

	if err == nil {
		t.Fatal("se esperaba un error para una operacion nil")
	}
}
