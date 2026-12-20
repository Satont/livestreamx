package ome_api

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/imroc/req/v3"
	"github.com/satont/stream/apps/api/internal/config"
	"golang.org/x/sync/errgroup"
)

var (
	ErrNotFound     = errors.New("stream not found")
	variantLabelRe  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]{0,15}$`)
)

// ParseVariant checks whether streamName belongs to channelName — either as the
// primary stream ("Source") or as a quality sub-stream (`<channel>_<label>`).
func ParseVariant(streamName, channelName string) (label string, isPrimary bool, ok bool) {
	if streamName == channelName {
		return "Source", true, true
	}

	prefix := channelName + "_"
	if !strings.HasPrefix(streamName, prefix) {
		return "", false, false
	}

	label = strings.TrimPrefix(streamName, prefix)
	if !variantLabelRe.MatchString(label) {
		return "", false, false
	}

	return label, false, true
}

func New(cfg config.Config) *OmeApi {
	client := req.C()
	if cfg.OmeApiAccessToken != "" {
		client.SetCommonHeader(
			"Authorization",
			"Basic "+base64.StdEncoding.EncodeToString([]byte(cfg.OmeApiAccessToken)),
		)
	}

	return &OmeApi{
		config: cfg,
		client: client,
	}
}

type OmeApi struct {
	config config.Config
	client *req.Client
}

type StreamInfo struct {
	Name        string
	Label       string
	IsPrimary   bool
	CreatedTime *time.Time
	Width       int
	Height      int
	Framerate   float64
	Bitrate     int
	Codec       string
}

type apiResponse[T any] struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Response   T      `json:"response"`
}

type streamTrack struct {
	Type  string `json:"type"`
	Video *struct {
		Codec     string  `json:"codec"`
		Width     int     `json:"width"`
		Height    int     `json:"height"`
		Bitrate   int     `json:"bitrate"`
		Framerate float64 `json:"framerate"`
	} `json:"video"`
}

type streamDetail struct {
	Name  string `json:"name"`
	Input struct {
		CreatedTime *time.Time    `json:"createdTime"`
		Tracks      []streamTrack `json:"tracks"`
	} `json:"input"`
}

// ListStreams returns names of all active (input) streams.
func (c *OmeApi) ListStreams(ctx context.Context) ([]string, error) {
	data := &apiResponse[[]string]{}

	if err := c.get(
		ctx,
		fmt.Sprintf("/v1/vhosts/%s/apps/%s/streams", c.config.OmeVHost, c.config.OmeApp),
		data,
	); err != nil {
		return nil, err
	}

	return data.Response, nil
}

// GetStream returns info about a single stream. ErrNotFound is returned
// when the stream is offline.
func (c *OmeApi) GetStream(ctx context.Context, name string) (*StreamInfo, error) {
	data := &apiResponse[streamDetail]{}

	err := c.get(
		ctx,
		fmt.Sprintf(
			"/v1/vhosts/%s/apps/%s/streams/%s",
			c.config.OmeVHost,
			c.config.OmeApp,
			name,
		),
		data,
	)
	if err != nil {
		return nil, err
	}

	info := &StreamInfo{
		Name:        data.Response.Name,
		CreatedTime: data.Response.Input.CreatedTime,
	}

	for _, track := range data.Response.Input.Tracks {
		if strings.EqualFold(track.Type, "video") && track.Video != nil {
			info.Width = track.Video.Width
			info.Height = track.Video.Height
			info.Framerate = track.Video.Framerate
			info.Bitrate = track.Video.Bitrate
			info.Codec = track.Video.Codec
			break
		}
	}

	return info, nil
}

// ListChannelStreams returns all active OME streams belonging to channelName
// (the primary stream and any `<channelName>_<label>` quality sub-streams),
// ordered with the primary stream first, then by video height/bitrate descending.
func (c *OmeApi) ListChannelStreams(ctx context.Context, channelName string) ([]StreamInfo, error) {
	allNames, err := c.ListStreams(ctx)
	if err != nil {
		return nil, err
	}

	type candidate struct {
		streamName string
		label      string
		isPrimary  bool
	}

	var matched []candidate
	for _, streamName := range allNames {
		if label, isPrimary, ok := ParseVariant(streamName, channelName); ok {
			matched = append(matched, candidate{
				streamName: streamName,
				label:      label,
				isPrimary:  isPrimary,
			})
		}
	}

	if len(matched) == 0 {
		return nil, nil
	}

	var mu sync.Mutex
	var results []StreamInfo
	var wg errgroup.Group

	for _, item := range matched {
		item := item
		wg.Go(func() error {
			info, err := c.GetStream(ctx, item.streamName)
			if err != nil {
				if errors.Is(err, ErrNotFound) {
					return nil
				}
				return err
			}
			info.Label = item.label
			info.IsPrimary = item.isPrimary

			mu.Lock()
			results = append(results, *info)
			mu.Unlock()
			return nil
		})
	}

	if err := wg.Wait(); err != nil {
		return nil, err
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].IsPrimary != results[j].IsPrimary {
			return results[i].IsPrimary
		}
		if results[i].Height != results[j].Height {
			return results[i].Height > results[j].Height
		}
		if results[i].Bitrate != results[j].Bitrate {
			return results[i].Bitrate > results[j].Bitrate
		}
		return results[i].Name < results[j].Name
	})

	return results, nil
}

func (c *OmeApi) get(ctx context.Context, path string, result any) error {
	resp, err := c.client.R().SetContext(ctx).SetSuccessResult(result).Get(c.config.OmeApiAddr + path)
	if err != nil {
		return err
	}

	if resp.StatusCode == 404 {
		return ErrNotFound
	}

	if !resp.IsSuccessState() {
		return fmt.Errorf("unexpected response from ome api: %s %s", resp.Status, resp.String())
	}

	return nil
}
