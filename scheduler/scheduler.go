package scheduler

import (
	"context"
	"fmt"
	"game-app/param"
	"game-app/service/matchingservice"
	"time"

	"github.com/go-co-op/gocron/v2"
)

type Scheduler struct {
	matchSvc matchingservice.Service
	sch      gocron.Scheduler
}

func New(matchSvc matchingservice.Service) (*Scheduler, error) {
	sch, err := gocron.NewScheduler()
	if err != nil {
		return nil, err
	}

	return &Scheduler{
		matchSvc: matchSvc,
		sch:      sch,
	}, nil
}

func (s *Scheduler) Start(done <-chan bool) {

	// add a job to the scheduler
	j, err := s.sch.NewJob(
		gocron.DurationJob(
			5*time.Second,
		),
		gocron.NewTask(
			s.MatchWaitedUser,
		),
	)
	if err != nil {
		panic(err)
	}
	// each job has a unique id
	fmt.Println(j.ID())

	s.sch.Start()
	fmt.Println("Scheduler started")

	<-done
	fmt.Println("Scheduler stopping...")
	sErr := s.sch.Shutdown()
	if sErr != nil {
		panic(sErr)
	}
}

func (s *Scheduler) MatchWaitedUser() {
	const op = "scheduler.MatchWaitedUser"
	var req param.MatchWaitedUsersRequest
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute*2)
	defer cancel()
	_, err := s.matchSvc.MatchUsers(ctx, req)
	if err != nil {
		// TODO : log error
		// TODO : update metrics
		fmt.Println(err.Error(), op)
	}
}
