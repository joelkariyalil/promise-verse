package model

import "time"

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Verse struct {
	Book      string `json:"book"       yaml:"book"`
	BookShort string `json:"book_short" yaml:"book_short"`
	Chapter   int    `json:"chapter"    yaml:"chapter"`
	Verse     int    `json:"verse"      yaml:"verse"`
	Text      string `json:"text"       yaml:"text"`
	Version   string `json:"version"    yaml:"version"`
}

type Verses struct {
	Promise Verse `json:"promise"`
	Command Verse `json:"command"`
}

type ResponseRequest struct {
	TimeStamp time.Time `json:"timestamp"`
	User      User      `json:"user"`
	Verses    Verses    `json:"verses"`
}

func NewVerse(book, bookShort, text, version string, chapter, verse int) *Verse {
	return &Verse{
		Book:      book,
		BookShort: bookShort,
		Chapter:   chapter,
		Verse:     verse,
		Text:      text,
		Version:   version,
	}
}

func NewVerses(promise Verse, command Verse) *Verses {
	return &Verses{
		Promise: promise,
		Command: command,
	}
}

func NewUser(name, email string) *User {
	return &User{
		Name:  name,
		Email: email,
	}
}

func NewResponseRequest(timestamp time.Time, user User, verses Verses) *ResponseRequest {
	return &ResponseRequest{
		TimeStamp: timestamp,
		User:      user,
		Verses:    verses,
	}
}
