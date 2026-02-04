package main

import (
	"database/sql"
	"fmt"
	"math/rand"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

var (
	randSource = rand.NewSource(time.Now().UnixNano())
	randRange  = rand.New(randSource)
)

func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func setupTestDB(t *testing.T) (*sql.DB, func()) {
	dbName := fmt.Sprintf("test_tracker_%d.db", randRange.Intn(1000000))
	db, err := sql.Open("sqlite", dbName)
	require.NoError(t, err)

	cleanup := func() {
		db.Close()
		os.Remove(dbName)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS parcel (
			number INTEGER PRIMARY KEY AUTOINCREMENT,
			client INTEGER NOT NULL,
			status TEXT NOT NULL,
			address TEXT NOT NULL,
			created_at TEXT NOT NULL
		)
	`)
	require.NoError(t, err)

	_, err = db.Exec("DELETE FROM parcel")
	require.NoError(t, err)

	return db, cleanup
}

func TestAddGetDelete(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotEmpty(t, id)
	parcel.Number = id

	// get
	newParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel, newParcel)

	// delete
	err = store.Delete(id)
	require.NoError(t, err)

	_, err = store.Get(id)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestSetAddress(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotEmpty(t, id)

	// set address
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	// check
	addedParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, addedParcel.Address)
}

func TestSetStatus(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotEmpty(t, id)

	// set status
	err = store.SetStatus(id, ParcelStatusDelivered)
	require.NoError(t, err)

	// check
	addedParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusDelivered, addedParcel.Status)
}

func TestGetByClient(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// Задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotEmpty(t, id)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Len(t, storedParcels, len(parcels))

	// check
	for _, parcel := range storedParcels {
		savedParcel, exists := parcelMap[parcel.Number]
		require.True(t, exists)
		require.Equal(t, savedParcel, parcel)
	}
}
