package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", "tracker.db")
	require.NoError(t, err)
	// проверка соединения
	err = db.Ping()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	db := openDB(t)
	store := NewParcelStore(db)
	p := getTestParcel()

	id, err := store.Add(p)
	require.NoError(t, err)
	require.Greater(t, id, 0)

	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, p.Client, got.Client)
	require.Equal(t, p.Status, got.Status)
	require.Equal(t, p.Address, got.Address)

	err = store.Delete(id)
	require.NoError(t, err)

	_, err = store.Get(id)
	require.Error(t, err)
}
func TestSetAddress(t *testing.T) {
	db := openDB(t)
	store := NewParcelStore(db)
	p := getTestParcel()

	id, err := store.Add(p)
	require.NoError(t, err)

	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, got.Address)

	err = store.Delete(id)
	require.NoError(t, err)
}

func TestSetStatus(t *testing.T) {
	db := openDB(t)
	store := NewParcelStore(db)
	p := getTestParcel()

	id, err := store.Add(p)
	require.NoError(t, err)

	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, got.Status)

	err = store.Delete(id)
	require.Error(t, err)

	err = store.SetStatus(id, ParcelStatusRegistered)
	require.NoError(t, err)
	err = store.Delete(id)
	require.NoError(t, err)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	db := openDB(t)
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.Greater(t, id, 0)

		parcels[i].Number = id

		parcelMap[id] = parcels[i]

		defer func(id int) {
			_ = store.Delete(id)
		}(id)
	}

	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Equal(t, len(parcels), len(storedParcels))

	for _, sp := range storedParcels {
		exp, ok := parcelMap[sp.Number]
		require.True(t, ok, "unexpected parcel number: %d", sp.Number)
		require.Equal(t, exp.Client, sp.Client)
		require.Equal(t, exp.Address, sp.Address)
		require.Equal(t, exp.Status, sp.Status)

		require.NotZero(t, sp.Number)
		require.NotZero(t, sp.CreatedAt)
	}
}
