package handler

import (
	"encoding/json"
	"fmt"

	"github.com/gofiber/contrib/websocket"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/diagnostic/logger"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/models"
	"github.com/krishnaZawar/LevelCraft/builder/backend/internal/queue"
	"github.com/krishnaZawar/LevelCraft/utils/helper"
)

var ls = logger.Get()

func HandleCommandRequests(c *websocket.Conn) {
	ls.Handle(
		diagnostic.NewDiagnostic(
			diagnostic.Level_Info,
			"client connected",
		).ForAudience(diagnostic.Audience_Developer),
	)

	defer func() {
		ls.Handle(
			diagnostic.NewDiagnostic(
				diagnostic.Level_Info,
				"client disconnected",
			).ForAudience(diagnostic.Audience_Developer),
		)
		_ = c.Close()
	}()

	errCh := make(chan error, 2)

	go readLoop(c, errCh)
	go writeLoop(c, errCh)

	err := <-errCh
	if err != nil {
		ls.Handle(
			diagnostic.NewDiagnostic(
				diagnostic.Level_Error,
				"connection closed",
			).ForAudience(diagnostic.Audience_Developer).WithError(err),
		)
	}
}

// reads and ingests commandRequests to the queue for further processing
func readLoop(c *websocket.Conn, errCh chan<- error) {
	cmdQueue := queue.GetCommandQueue()
	for {
		err := readLoopIter(c, cmdQueue)
		if err != nil {
			errCh <- err
			return
		}
	}
}

// handles the read logic that runs every iteration of the read loop
//
// returns error on read failures only.
// Unmarshalling is ignored as a failure because
// this is due to a faulty request, not a connection issue
func readLoopIter(c *websocket.Conn, cmdQueue *queue.CommandQueue) error {
	messageType, msg, err := c.ReadMessage()
	if err != nil {
		return err
	}
	if messageType != websocket.TextMessage {
		ls.Handle(
			diagnostic.NewDiagnostic(
				diagnostic.Level_Warn,
				"messageType received is invalid",
			).ForAudience(diagnostic.Audience_Developer),
		)
		return nil
	}

	var req *models.CommandRequest
	err = json.Unmarshal(msg, &req)
	if err != nil {
		ls.Handle(
			diagnostic.NewDiagnostic(
				diagnostic.Level_Error,
				"JSON unmarshalling failed",
			).ForAudience(diagnostic.Audience_Developer).WithError(err),
		)
		return nil
	}

	if req != nil {
		if err := req.Validate(); err != nil {
			ls.Handle(
				diagnostic.NewDiagnostic(
					diagnostic.Level_Error,
					"CommandRequest validation failed",
				).ForAudience(diagnostic.Audience_Developer).WithError(err),
			)
			return nil
		}
		ls.Handle(
			diagnostic.NewDiagnostic(
				diagnostic.Level_Info,
				fmt.Sprintf("CommandRequest of type %s received", req.RequestType),
			).ForAudience(diagnostic.Audience_Developer),
		)
		cmdQueue.Ingest(*req)
		return nil
	}
	ls.Handle(
		diagnostic.NewDiagnostic(
			diagnostic.Level_Warn,
			"null message received",
		).ForAudience(diagnostic.Audience_Developer),
	)
	return nil
}

// Writes out eventResponses for frontend to act upon
func writeLoop(c *websocket.Conn, errCh chan<- error) {
	respQueue := queue.GetRespQueue()
	for {
		err := writeLoopIter(c, respQueue)
		if err != nil {
			errCh <- err
			return
		}
	}
}

// handles the write logic that runs every iteration of the write loop
//
// returns error on write failures only.
// Marshalling is ignored as a failure because
// this is due to a faulty response, not a connection issue
func writeLoopIter(c *websocket.Conn, respQueue *helper.Queue[models.EventResponse]) error {
	resp, ok := respQueue.Pop()
	if !ok {
		return nil
	}
	data, err := json.Marshal(resp)
	if err != nil {
		ls.Handle(
			diagnostic.NewDiagnostic(
				diagnostic.Level_Error,
				"failed to marshal response",
			).ForAudience(diagnostic.Audience_Developer).WithError(err),
		)
		return nil
	}
	err = c.WriteMessage(websocket.TextMessage, data)
	if err != nil {
		return err
	}
	return nil
}
