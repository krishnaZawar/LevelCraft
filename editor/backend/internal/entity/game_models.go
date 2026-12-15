package entity

import "github.com/krishnaZawar/LevelCraft/utils/gameobject"

type SaveGameResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type GetGameStateResponse struct {
	Success   bool                           `json:"success"`
	GameState []gameobject.GameobjectDetails `json:"gameState"`
}

type LoadGameResponse struct {
	Success   bool                           `json:"success"`
	GameState []gameobject.GameobjectDetails `json:"gameState"`
}
