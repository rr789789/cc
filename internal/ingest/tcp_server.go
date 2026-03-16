package ingest

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"expvar"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/example/mpv-platform/internal/device"
	"github.com/example/mpv-platform/internal/pipeline"
)

type TCPServer struct {
	addr         string
	maxLineBytes int
	readTimeout  time.Duration
	pipeline     *pipeline.Pipeline
	hub          *device.Hub

	listener net.Listener
	wg       sync.WaitGroup

	parseErrors *expvar.Int
}

func NewTCPServer(addr string, maxLineBytes int, readTimeout time.Duration, p *pipeline.Pipeline, hub *device.Hub) *TCPServer {
	return &TCPServer{
		addr:         addr,
		maxLineBytes: maxLineBytes,
		readTimeout:  readTimeout,
		pipeline:     p,
		hub:          hub,
		parseErrors:  expvar.NewInt("ingest_parse_errors_total"),
	}
}

func (s *TCPServer) Start(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	s.listener = ln
	log.Printf("tcp ingest listening on %s", s.addr)

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			conn, err := ln.Accept()
			if err != nil {
				if errors.Is(err, net.ErrClosed) || ctx.Err() != nil {
					return
				}
				log.Printf("accept error: %v", err)
				continue
			}
			s.wg.Add(1)
			go s.handleConn(ctx, conn)
		}
	}()
	return nil
}

func (s *TCPServer) Stop() {
	if s.listener != nil {
		_ = s.listener.Close()
	}
	s.wg.Wait()
}

func (s *TCPServer) handleConn(ctx context.Context, conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()

	remote := conn.RemoteAddr().String()
	log.Printf("tcp connected: %s", remote)

	scanner := bufio.NewScanner(conn)
	buf := make([]byte, 0, 4096)
	scanner.Buffer(buf, s.maxLineBytes)

	currentDevice := ""
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		_ = conn.SetReadDeadline(time.Now().Add(s.readTimeout))
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil && !errors.Is(err, io.EOF) {
				log.Printf("scan error %s: %v", remote, err)
			}
			if currentDevice != "" {
				s.hub.MarkOffline(currentDevice)
			}
			log.Printf("tcp disconnected: %s", remote)
			return
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var msg device.Message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			s.parseErrors.Add(1)
			continue
		}
		if msg.DeviceID == "" {
			s.parseErrors.Add(1)
			continue
		}

		if currentDevice == "" {
			currentDevice = msg.DeviceID
			s.hub.MarkOnline(currentDevice)
		}

		if ok := s.pipeline.Enqueue(msg); !ok {
			log.Printf("queue full drop device=%s", msg.DeviceID)
		}
	}
}
