package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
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
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройка подключение к БД
	require.NoError(t, err, "could not open .db file")
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	newNumber, err := store.Add(parcel)
	require.NoError(t, err, "ошибка получения parcel.Number")
	parcel.Number = newNumber
	require.NotZero(t, parcel.Number, "parcel.Number не должен быть пустым")

	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	addedParcel, err := store.Get(parcel.Number)
	require.NoError(t, err)
	assert.Equal(t, parcel.Number, addedParcel.Number)
	assert.Equal(t, addedParcel.Client, parcel.Client, "поле Client в полученном объекте не совпадает со значением в переменной parse")
	assert.Equal(t, addedParcel.Status, parcel.Status, "поле Status в полученном объекте не совпадает со значением в переменной parse")
	assert.Equal(t, addedParcel.Address, parcel.Address, "поле Address в полученном объекте не совпадает со значением в переменной parse")
	assert.Equal(t, addedParcel.CreatedAt, parcel.CreatedAt, "поле CreatedAt в полученном объекте не совпадает со значением в переменной parse")
	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что посылку больше нельзя получить из БД
	err = store.Delete(parcel.Number)
	require.NoError(t, err, "ошибка удаления записи функцией Delete")

	_, err = store.Get(parcel.Number)
	require.ErrorIs(t, err, sql.ErrNoRows, "ошибка удаления, ожидали ошибку sql.ErrNoRows")
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройка подключение к БД
	require.NoError(t, err, "could not open .db file")
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора

	newNumber, err := store.Add(parcel)
	require.NoError(t, err, "ошибка получения parcel.Number")
	parcel.Number = newNumber
	require.NotZero(t, parcel.Number, "parcel.Number не должен быть пустым")

	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	err = store.SetAddress(parcel.Number, newAddress)
	require.NoError(t, err, "ошибка обновления адреса")

	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	addedParcel, err := store.Get(parcel.Number)
	require.NoError(t, err, "ошибка получения добавленной посылки в TestSetAddress")
	assert.Equal(t, newAddress, addedParcel.Address)

}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройка подключение к БД
	require.NoError(t, err, "could not open .db file")
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	newNumber, err := store.Add(parcel)
	require.NoError(t, err, "ошибка получения parcel.Number")
	parcel.Number = newNumber
	require.NotZero(t, parcel.Number, "parcel.Number не должен быть пустым")

	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	err = store.SetStatus(parcel.Number, ParcelStatusRegistered)
	require.NoError(t, err, "ошибка SetStatus обновления parcel.Number")
	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	addedParcel, err := store.Get(parcel.Number)
	require.NoError(t, err, "ошибка получения добавленной посылки в TestSetStatus")
	assert.Equal(t, ParcelStatusRegistered, addedParcel.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройка подключение к БД
	require.NoError(t, err, "could not open .db file")
	defer db.Close()

	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {

		// добавляем новую посылку в БД, убеждаемся в отсутствии ошибки и наличии идентификатора
		id, err := store.Add(parcels[i])
		require.NoError(t, err, "ошибка получения parcels[i].Number")
		// обновляем идентификатор добавленной посылки
		parcels[i].Number = id
		require.NotZero(t, parcels[i].Number, "parcels[i].Number не должен быть пустым")

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	// получите список посылок по идентификатору клиента, сохранённого в переменной client
	storedParcels, err := store.GetByClient(client)

	// убедитесь в отсутствии ошибки
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	require.NoError(t, err, "ошибка получения спискак посылок по идентификатору client")
	assert.Equal(t, len(storedParcels), len(parcelMap), "количесто добавленных и полученных посылок не совпадает")

	// check
	for _, parcel := range storedParcels {
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		// убедитесь, что значения полей полученных посылок заполнены верно
		source := parcelMap[parcel.Number]
		assert.Equal(t, source.Client, parcel.Client)
		assert.Equal(t, source.Status, parcel.Status)
		assert.Equal(t, source.Address, parcel.Address)
		assert.Equal(t, source.CreatedAt, parcel.CreatedAt)
	}
}
