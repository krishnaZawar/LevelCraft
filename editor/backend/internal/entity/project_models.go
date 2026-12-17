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

type PrepareProjectRunRequest struct {
	Path string `json:"path"`
	Name string `json:"name"`
}
type PrepareProjectRunResp struct {
	Msg string `json:"message"`
}

type DeleteProjectRequest struct {
	Path string `json:"path"`
}
type DeleteProjectResp struct {
	Msg string `json:"message"`
}
