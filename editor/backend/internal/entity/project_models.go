package entity

type CreateProjectRequest struct {
	Path string `json:"path"`
	Name string `json:"name"`
}
type CreateProjectResp struct {
	Msg string `json:"message"`
}

type OpenProjectRequest struct {
	Path string `json:"path"`
}
type OpenProjectResp struct {
	Msg string `json:"message"`
}
