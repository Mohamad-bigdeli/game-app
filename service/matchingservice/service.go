package matchingservice

import (
	"context"
	"fmt"
	"game-app/contract/broker"
	"game-app/data/repository"
	"game-app/entity"
	"game-app/param"
	"game-app/pkg/protobufencoder"
	"game-app/pkg/richerror"
	"log"
	"sync"
	"time"
)

type Service struct {
	repo           Repo
	config         Config
	presenceClient PresenceClient
	pub            broker.Publisher
}

type Config struct {
	WaitingTimeOut time.Duration `koanf:"waiting_timeout"`
}

type Repo interface {
	AddToWaitingList(userID uint, category entity.Category) error
	GetWaitingListByCategory(ctx context.Context, category entity.Category) ([]entity.WaitingMember, error)
	RemoveUsersFromWaitingList(userIDs []uint, category entity.Category)
}

type PresenceClient interface {
	GetPresence(ctx context.Context, request param.GetPresenceRequest) (param.GetPresenceResponse, error)
}

func New(repo repository.MatchingRepository, presenceClient PresenceClient, pub broker.Publisher, config Config) Service {
	return Service{
		repo:           repo,
		config:         config,
		presenceClient: presenceClient,
		pub:            pub,
	}
}

func (s Service) AddToWaitingList(req param.AddToWaitingListRequest) (param.AddToWaitingListResponse, error) {
	const op = "matchingservice.AddToWaitingList"

	// add user to the waiting list for the given category if not exist

	err := s.repo.AddToWaitingList(req.UserID, req.Category)
	if err != nil {
		return param.AddToWaitingListResponse{}, richerror.New(op).WithKind(richerror.KindUnexpected).WithErr(err)
	}

	return param.AddToWaitingListResponse{TimeOut: s.config.WaitingTimeOut}, nil
}

func (s Service) MatchUsers(ctx context.Context, _ param.MatchWaitedUsersRequest) (param.MatchWaitedUsersResponse, error) {

	const op = "matchingservice.MatchUsers"

	categoryList := entity.CategoryList()

	var wg sync.WaitGroup
	for _, category := range categoryList {
		wg.Add(1)
		go s.match(ctx, category, &wg)
	}
	wg.Wait()

	return param.MatchWaitedUsersResponse{}, nil
}

func (s Service) match(ctx context.Context, category entity.Category, wg *sync.WaitGroup) {
	const op = "matchingservice.match"
	defer wg.Done()

	wMList, err := s.repo.GetWaitingListByCategory(ctx, category)
	if err != nil {
		// TODO : log error
		// TODO : update metrics
		return
	}

	userIDs := make([]uint, 0, len(wMList))
	for _, wm := range wMList {
		userIDs = append(userIDs, wm.UserID)
	}
	if len(userIDs) < 2 {
		return
	}

	presenceList, pErr := s.presenceClient.GetPresence(ctx, param.GetPresenceRequest{
		UserIDs: userIDs})

	if pErr != nil {
		// TODO : log error
		// TODO : update metrics
		log.Println(pErr)
		return
	}
	fmt.Println("get presence with grpc")
	fmt.Println(presenceList)

	presenceUserIDs := make([]uint, 0)
	for _, l := range presenceList.Items {
		presenceUserIDs = append(presenceUserIDs, l.UserID)
	}

	var toBeRemovedUsers = make([]uint, 0)

	var finalList []entity.WaitingMember
	for _, l := range wMList {
		lastOnlineTimestamp, ok := getPresenceItem(presenceList, l.UserID)
		if ok && lastOnlineTimestamp > time.Now().Add(-60*time.Second).UnixMicro() &&
			l.Timestamp > time.Now().Add(-300*time.Second).UnixMicro() {
			finalList = append(finalList, l)
		} else {
			toBeRemovedUsers = append(toBeRemovedUsers, l.UserID)
		}
	}

	go s.repo.RemoveUsersFromWaitingList(toBeRemovedUsers, category)

	var matchedUsersToBeRemoved = make([]uint, 0)

	for i := 0; i < len(finalList)-1; i = i + 2 {

		mu := entity.MatchedUsers{
			Category: category,
			UserIDs:  []uint{finalList[i].UserID, finalList[i+1].UserID},
		}

		payload := protobufencoder.EncodeMatchingUsersMatchedEvent(mu)

		go s.pub.Publish(entity.MatchingUsersMatchedEvent, payload)

		matchedUsersToBeRemoved = append(matchedUsersToBeRemoved, mu.UserIDs...)
	}

	go s.repo.RemoveUsersFromWaitingList(matchedUsersToBeRemoved, category)
}

func getPresenceItem(presenceList param.GetPresenceResponse, userID uint) (int64, bool) {
	for _, item := range presenceList.Items {
		if item.UserID == userID {
			return item.TimeStamp, true
		}
	}
	return 0, false
}
