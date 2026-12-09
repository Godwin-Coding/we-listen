package models

type Topic struct { //capitalised so that it can be exported
	ID    int    `json:"id"`
	Title string `json:"title"`
}
