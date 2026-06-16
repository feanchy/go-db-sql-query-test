package main

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	_ "modernc.org/sqlite"
)

func TestSelectClientWhenOk(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	assert.NoError(t, err)
	defer db.Close()

	clientID := 1

	cl, err := selectClient(db, clientID)
	assert.NoError(t, err)

	assert.Equal(t, clientID, cl.ID)

	assert.NotEmpty(t, cl.FIO)
	assert.NotEmpty(t, cl.Login)
	assert.NotEmpty(t, cl.Birthday)
	assert.NotEmpty(t, cl.Email)
}

func Test_SelectClientWhenNoClient(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")
	assert.NoError(t, err)
	defer db.Close()

	clientID := -1

	// напиши тест здесь

	cl, err := selectClient(db, clientID)

	assert.True(t, errors.Is(err, sql.ErrNoRows))

	assert.Equal(t, 0, cl.ID)
	assert.Empty(t, cl.FIO)
	assert.Empty(t, cl.Login)
	assert.Empty(t, cl.Birthday)
	assert.Empty(t, cl.Email)
}

func Test_InsertClientThenSelectAndCheck(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")
	assert.NoError(t, err)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	// напиши тест здесь
	id, err := insertClient(db, cl)
	assert.NoError(t, err)
	assert.NotZero(t, id)

	cl.ID = id

	got, err := selectClient(db, id)
	assert.NoError(t, err)

	assert.Equal(t, cl, got)
}

func Test_InsertClientDeleteClientThenCheck(t *testing.T) {
	// настройте подключение к БД

	db, err := sql.Open("sqlite", "demo.db")
	assert.NoError(t, err)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	// напиши тест здесь
	id, err := insertClient(db, cl)
	assert.NoError(t, err)

	err = deleteClient(db, id)
	assert.NoError(t, err)

	_, err = selectClient(db, id)
	assert.True(t, errors.Is(err, sql.ErrNoRows))
}
