package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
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
 
// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
    // prepare
    db, err := sql.Open("sqlite", "tracker.db")
    require.NoError(t, err)
    defer db.Close()
 
    store := NewParcelStore(db)
    parcel := getTestParcel()
 
    // add
    id, err := store.Add(parcel)
    require.NoError(t, err)
    require.NotEmpty(t, id)
    parcel.Number = id // Разбираемся с полем Number, чтобы структуры совпали
 
    // get
    storedParcel, err := store.Get(id)
    require.NoError(t, err)
    
    // РЕВЬЮ: Сравниваем структуру сразу целиком, а не по отдельным полям
    require.Equal(t, parcel, storedParcel)
 
    // delete
    err = store.Delete(id)
    require.NoError(t, err)
 
    _, err = store.Get(id)
    require.Error(t, err)
}
 
// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
    // prepare
    db, err := sql.Open("sqlite", "tracker.db")
    require.NoError(t, err)
    defer db.Close()
 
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
    storedParcel, err := store.Get(id)
    require.NoError(t, err)
    require.Equal(t, newAddress, storedParcel.Address)
}
 
// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
    // prepare
    db, err := sql.Open("sqlite", "tracker.db")
    require.NoError(t, err)
    defer db.Close()
 
    store := NewParcelStore(db)
    parcel := getTestParcel()
 
    // add
    id, err := store.Add(parcel)
    require.NoError(t, err)
    require.NotEmpty(t, id)
 
    // set status
    err = store.SetStatus(id, ParcelStatusSent)
    require.NoError(t, err)
 
    // check
    storedParcel, err := store.Get(id)
    require.NoError(t, err)
    require.Equal(t, ParcelStatusSent, storedParcel.Status)
}
 
// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
    // prepare
    db, err := sql.Open("sqlite", "tracker.db")
    require.NoError(t, err)
    defer db.Close()
 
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
        expectedParcel, ok := parcelMap[parcel.Number]
        require.True(t, ok)
        
        // Аналогично сравниваем всю структуру целиком вместо поочередных полей
        require.Equal(t, expectedParcel, parcel)
    }
}