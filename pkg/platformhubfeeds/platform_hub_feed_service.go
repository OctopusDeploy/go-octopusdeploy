package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/resources"
)

// The server expects repeated query parameters for ids and feedType (for example
// ids=Feeds-1&ids=Feeds-2), so these terms use the explode modifier.
const template = "/api/platformhub/feeds{/id}{?skip,take,partialName,name,ids*,feedType*}"

// PlatformHubFeedsQuery represents the query parameters for listing Platform Hub feeds.
type PlatformHubFeedsQuery struct {
	FeedTypes   []feeds.FeedType
	IDs         []string
	Name        string
	PartialName string
	Skip        int
	Take        int
}

// PlatformHubFeeds represents a page of Platform Hub feeds.
type PlatformHubFeeds struct {
	Items []IPlatformHubFeed `json:"Items"`
	resources.PagedResults
}

// Add creates a new Platform Hub feed.
func Add(client newclient.Client, platformHubFeed IPlatformHubFeed) (IPlatformHubFeed, error) {
	if platformHubFeed == nil {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("platformHubFeed")
	}

	if platformHubFeed.GetName() == "" {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("platformHubFeed.Name")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{})
	if err != nil {
		return nil, err
	}

	res, err := newclient.Post[PlatformHubFeedResource](client.HttpSession(), path, platformHubFeed)
	if err != nil {
		return nil, err
	}

	return res.ToPlatformHubFeed()
}

// GetByID returns the Platform Hub feed that matches the input ID.
func GetByID(client newclient.Client, id string) (IPlatformHubFeed, error) {
	if id == "" {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{"id": id})
	if err != nil {
		return nil, err
	}

	res, err := newclient.Get[PlatformHubFeedResource](client.HttpSession(), path)
	if err != nil {
		return nil, err
	}

	return res.ToPlatformHubFeed()
}

// List returns a page of Platform Hub feeds that match the query.
func List(client newclient.Client, query PlatformHubFeedsQuery) (*PlatformHubFeeds, error) {
	path, err := client.URITemplateCache().Expand(template, query.templateParameters())
	if err != nil {
		return nil, err
	}

	res, err := newclient.Get[resources.Resources[*PlatformHubFeedResource]](client.HttpSession(), path)
	if err != nil {
		return nil, err
	}

	items := make([]IPlatformHubFeed, 0, len(res.Items))
	for _, item := range res.Items {
		feed, err := item.ToPlatformHubFeed()
		if err != nil {
			return nil, err
		}
		items = append(items, feed)
	}

	return &PlatformHubFeeds{
		Items:        items,
		PagedResults: res.PagedResults,
	}, nil
}

// Update modifies a Platform Hub feed. The feed type of an existing feed
// cannot be changed.
//
// Sensitive values that are nil are cleared by the server. To keep an
// existing value, send a sensitive value with HasValue set to true and no
// NewValue, as returned by GetByID.
func Update(client newclient.Client, platformHubFeed IPlatformHubFeed) (IPlatformHubFeed, error) {
	if platformHubFeed == nil {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("platformHubFeed")
	}

	if platformHubFeed.GetID() == "" {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("platformHubFeed.ID")
	}

	if platformHubFeed.GetName() == "" {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("platformHubFeed.Name")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{"id": platformHubFeed.GetID()})
	if err != nil {
		return nil, err
	}

	res, err := newclient.Put[PlatformHubFeedResource](client.HttpSession(), path, platformHubFeed)
	if err != nil {
		return nil, err
	}

	return res.ToPlatformHubFeed()
}

// Delete removes a Platform Hub feed with the specified ID.
func Delete(client newclient.Client, id string) error {
	if id == "" {
		return internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{"id": id})
	if err != nil {
		return err
	}

	return newclient.Delete(client.HttpSession(), path)
}

func (q PlatformHubFeedsQuery) templateParameters() map[string]any {
	parameters := map[string]any{}

	if q.Skip > 0 {
		parameters["skip"] = q.Skip
	}
	if q.Take > 0 {
		parameters["take"] = q.Take
	}
	if q.PartialName != "" {
		parameters["partialName"] = q.PartialName
	}
	if q.Name != "" {
		parameters["name"] = q.Name
	}
	if len(q.IDs) > 0 {
		ids := make([]any, 0, len(q.IDs))
		for _, id := range q.IDs {
			ids = append(ids, id)
		}
		parameters["ids"] = ids
	}
	if len(q.FeedTypes) > 0 {
		feedTypes := make([]any, 0, len(q.FeedTypes))
		for _, feedType := range q.FeedTypes {
			feedTypes = append(feedTypes, string(feedType))
		}
		parameters["feedType"] = feedTypes
	}

	return parameters
}
