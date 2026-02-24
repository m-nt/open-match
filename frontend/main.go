// Copyright 2019 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

// The Frontend in this tutorial continuously creates Tickets in batches in Open Match.

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	alc "agones.dev/agones/pkg/allocation/go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"open-match.dev/open-match/pkg/pb"
)

const (
	// The endpoint for the Open Match Frontend service.
	omFrontendEndpoint = "open-match-frontend.open-match.svc.cluster.local:50504"
	// Number of tickets created per iteration
	ticketsPerIter = 20
)

const (
	// The endpoint for the Open Match Backend service.
	omBackendEndpoint = "open-match-backend.open-match.svc.cluster.local:50505"
	// The Host and Port for the Match Function service endpoint.
	functionHostName       = "mm101-tutorial-matchfunction.mm101-tutorial.svc.cluster.local"
	functionPort     int32 = 50502
)

const agonesAllocationEndpoint = "https://agones-allocator.agones-system.svc.cluster.local"

// Define structs to match the JSON
type Port struct {
	Name string `json:"name"`
	Port int    `json:"port"`
}

type GameServer struct {
	GameServerName string `json:"gameServerName"`
	Ports          []Port `json:"ports"`
	Address        string `json:"address"`
	NodeName       string `json:"nodeName"`
}

var (
	omFE_Conn *grpc.ClientConn
	omFE      pb.FrontendServiceClient
)
var (
	omBE_Conn *grpc.ClientConn
	omBE      pb.BackendServiceClient
)

func initOpenMatchFE() error {
	var err error
	omFE_Conn, err = grpc.NewClient(
		omFrontendEndpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return err
	}
	omFE = pb.NewFrontendServiceClient(omFE_Conn)
	return nil
}
func initOpenMatchBE() error {
	var err error
	omBE_Conn, err = grpc.NewClient(
		omBackendEndpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return err
	}
	omBE = pb.NewBackendServiceClient(omBE_Conn)
	return nil
}
func DirectorInit() {

	// Generate the profiles to fetch matches for.
	profiles := generateProfiles()
	log.Printf("Fetching matches for %v profiles", len(profiles))

	for range time.Tick(time.Second * 5) {
		// Fetch matches for each profile and make random assignments for Tickets in
		// the matches returned.
		var wg sync.WaitGroup
		for _, p := range profiles {
			wg.Add(1)
			go func(wg *sync.WaitGroup, p *pb.MatchProfile) {
				defer wg.Done()
				matches, err := fetch(omBE, p)
				if err != nil {
					log.Printf("Failed to fetch matches for profile %v, got %s", p.GetName(), err.Error())
					return
				}

				log.Printf("Generated %v matches for profile %v", len(matches), p.GetName())
				if err := assign(omBE, matches); err != nil {
					log.Printf("Failed to assign servers to matches, got %s", err.Error())
					return
				}
			}(&wg, p)
		}

		wg.Wait()
	}
}

func RequestTicket(w http.ResponseWriter, r *http.Request) {
	// Get query parameter ?level=...
	level := r.URL.Query().Get("level")
	id := r.URL.Query().Get("id")

	if level == "" || id == "" {
		http.Error(w, "missing 'level' query parameter", http.StatusBadRequest)
		return
	}
	idInt, id_err := strconv.Atoi(id)
	if id_err != nil {
		http.Error(w, "invalid 'id' query parameter", http.StatusBadRequest)
		return
	}
	levelInt, level_err := strconv.ParseInt(level, 10, 64)
	if level_err != nil {
		http.Error(w, "invalid 'level' query parameter", http.StatusBadRequest)
		return
	}
	req := &pb.CreateTicketRequest{
		Ticket: &pb.Ticket{
			SearchFields: &pb.SearchFields{
				Tags: []string{
					fmt.Sprintf("user-%d-level-%d", idInt, levelInt),
					"mode.pvp",
				},
				DoubleArgs: map[string]float64{
					"player.level": float64(levelInt),
					"user.id":      float64(idInt),
				},
			},
		},
	}

	resp, err := omFE.CreateTicket(context.Background(), req)
	if err != nil {
		http.Error(w, "Failed to create ticket", http.StatusInternalServerError)
		return
	}

	log.Println("Ticket created successfully, id:", resp.Id)
	go deleteOnAssign(omFE, resp)
}

func main() {
	// Websocket manager to keep track of user connections
	http.HandleFunc("/ws", wsHandler(wsManager))

	// HTTP handler to create tickets
	http.HandleFunc("/create/ticket", RequestTicket)

	// Start the Director in a separate goroutine
	go DirectorInit()

	// start Open Match grpc connection
	initOpenMatchFE()
	initOpenMatchBE()

	// Start the HTTP server
	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
func generateProfiles() []*pb.MatchProfile {
	var profiles []*pb.MatchProfile
	modes := []string{"mode.pvp"}
	for _, mode := range modes {
		profiles = append(profiles, &pb.MatchProfile{
			Name: "mode_based_profile_" + mode,
			Pools: []*pb.Pool{
				{
					Name: "pool_mode_" + mode,
					TagPresentFilters: []*pb.TagPresentFilter{
						{
							Tag: mode,
						},
					},
				},
			},
		})
	}

	return profiles
}

// deleteOnAssign fetches the Ticket state periodically and deletes the Ticket
// once it has an assignment.
func deleteOnAssign(fe pb.FrontendServiceClient, t *pb.Ticket) {
	for {
		got, err := fe.GetTicket(context.Background(), &pb.GetTicketRequest{TicketId: t.GetId()})
		if err != nil {
			log.Fatalf("Failed to Get Ticket %v, got %s", t.GetId(), err.Error())
		}

		if got.GetAssignment() != nil {
			log.Printf("Ticket %v got assignment %v", got.GetId(), got.GetAssignment())
			break
		}

		time.Sleep(time.Second * 1)
	}

	_, err := fe.DeleteTicket(context.Background(), &pb.DeleteTicketRequest{TicketId: t.GetId()})
	if err != nil {
		log.Fatalf("Failed to Delete Ticket %v, got %s", t.GetId(), err.Error())
	}
}
func fetch(be pb.BackendServiceClient, p *pb.MatchProfile) ([]*pb.Match, error) {
	req := &pb.FetchMatchesRequest{
		Config: &pb.FunctionConfig{
			Host: functionHostName,
			Port: functionPort,
			Type: pb.FunctionConfig_GRPC,
		},
		Profile: p,
	}

	stream, err := be.FetchMatches(context.Background(), req)
	if err != nil {
		log.Println()
		return nil, err
	}

	var result []*pb.Match
	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, err
		}

		result = append(result, resp.GetMatch())
	}

	return result, nil
}

func assign(be pb.BackendServiceClient, matches []*pb.Match) error {
	for _, match := range matches {
		ticketIDs := []string{}
		for _, t := range match.GetTickets() {
			ticketIDs = append(ticketIDs, t.Id)
		}
		userIDs := []float64{}
		for _, t := range match.GetTickets() {
			userIDs = append(userIDs, t.GetSearchFields().GetDoubleArgs()["user.id"])
		}

		// TODO: instead of random ip request agones to get real game server connection info
		gs, err := RequestGameServerAllocationV2()
		if err != nil {
			return fmt.Errorf("failed to allocate game server: %w", err)
		}

		// TODO: here we should inform user clients about the allocated game server info
		for _, id := range userIDs {
			_id := int(id)
			log.Printf("Informing user %d about allocated game server %s:%d", _id, gs.Address, gs.Ports[0].Port)
			err := wsManager.SendToUser(fmt.Sprintf("%d", _id), []byte(fmt.Sprintf("%s:%d", gs.Address, gs.Ports[0].Port)))
			if err != nil {
				log.Printf("Failed to send message to user %d: %v", _id, err)
			}
		}
		conn := fmt.Sprintf("%s:%d", gs.Address, gs.Ports[0].Port)
		req := &pb.AssignTicketsRequest{
			Assignments: []*pb.AssignmentGroup{
				{
					TicketIds: ticketIDs,
					Assignment: &pb.Assignment{
						Connection: conn,
					},
				},
			},
		}

		if _, err := be.AssignTickets(context.Background(), req); err != nil {
			return fmt.Errorf("AssignTickets failed for match %v, got %w", match.GetMatchId(), err)
		}

		log.Printf("Assigned server %v to match %v", conn, match.GetMatchId())
	}

	return nil
}

type NameSpace struct {
	Name string `json:"namespace"`
}

func RequestGameServerAllocationV2() (GameServer, error) {
	STG := Get_Settings()
	request := alc.AllocationRequest{
		Namespace: STG.NAMESPACE,
		MultiClusterSetting: &alc.MultiClusterSetting{
			Enabled: STG.MULTICLUSTER,
		},
	}
	cert, err := os.ReadFile(STG.CLIENT_CRT)
	if err != nil {
		return GameServer{}, err
	}
	key, err := os.ReadFile(STG.CLIENT_KEY)
	if err != nil {
		return GameServer{}, err
	}
	cacert, err := os.ReadFile(STG.CA_CRT)
	if err != nil {
		return GameServer{}, err
	}
	dialOpts, err := createRemoteClusterDialOption(cert, key, cacert)
	if err != nil {
		return GameServer{}, err
	}
	conn, err := grpc.NewClient(STG.AGONES_ALLOCATOR_URL, dialOpts)
	if err != nil {
		return GameServer{}, err
	}
	defer conn.Close()
	grpcClient := alc.NewAllocationServiceClient(conn)
	response, err := grpcClient.Allocate(context.Background(), &request)
	if err != nil {
		return GameServer{}, err
	}
	fmt.Printf("response: %s\n", response.String())
	ports := []Port{}
	for _, p := range response.Ports {
		ports = append(ports, Port{
			Name: p.Name,
			Port: int(p.Port),
		})
	}
	return GameServer{
		GameServerName: response.GetGameServerName(),
		Ports:          ports,
		Address:        response.GetAddress(),
		NodeName:       response.GetNodeName(),
	}, nil
}

// createRemoteClusterDialOption creates a grpc client dial option with TLS configuration.
func createRemoteClusterDialOption(clientCert, clientKey, caCert []byte) (grpc.DialOption, error) {
	// Load client cert
	cert, err := tls.X509KeyPair(clientCert, clientKey)
	if err != nil {
		return nil, err
	}

	tlsConfig := &tls.Config{Certificates: []tls.Certificate{cert}}
	if len(caCert) != 0 {
		// Load CA cert, if provided and trust the server certificate.
		// This is required for self-signed certs.
		tlsConfig.RootCAs = x509.NewCertPool()
		if !tlsConfig.RootCAs.AppendCertsFromPEM(caCert) {
			return nil, errors.New("only PEM format is accepted for server CA")
		}
	}

	return grpc.WithTransportCredentials(credentials.NewTLS(tlsConfig)), nil
}
func RequestGameServerAllocation() (GameServer, error) {
	// Make HTTP POST request
	payload := map[string]interface{}{
		"apiVersion": "allocation.agones.dev/v1",
		"kind":       "GameServerAllocation",
		"spec": map[string]interface{}{
			"required": map[string]interface{}{
				"matchLabels": map[string]string{
					"agones.dev/fleet": "mirror-server",
				},
			},
		},
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return GameServer{}, err
	}
	req, err := http.NewRequest(
		http.MethodPost,
		agonesAllocationEndpoint,
		bytes.NewBuffer(bodyBytes),
	)
	if err != nil {
		return GameServer{}, err
	}

	req.Header.Set("Content-Type", "application/json")

	// ⚠️ allocator uses TLS with cluster certs
	// if you're outside cluster, you MUST provide certs
	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return GameServer{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return GameServer{}, err
	}

	// Unmarshal JSON into struct
	var gs GameServer
	err = json.Unmarshal(body, &gs)
	if err != nil {
		return GameServer{}, err
	}
	return gs, nil
}
