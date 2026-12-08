package athenahealth

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHTTPClient_ListChangedImagingResults(t *testing.T) {
	assert := assert.New(t)

	ctx := context.Background()

	showPortalOnly := true

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal("/imagingresults/changed", r.URL.Path)
		assert.Equal(strconv.FormatBool(showPortalOnly), r.URL.Query().Get("showportalonly"))

		b, _ := os.ReadFile("./resources/ListChangedImagingResults.json")
		w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	res, err := athenaClient.ListChangedImagingResults(ctx, &ListChangedImagingResultsOptions{
		ShowPortalOnly: &showPortalOnly,
	})
	imagingResults := res.ChangedImagingResults

	assert.NoError(err)
	assert.Len(imagingResults, 3)
	assert.Equal(res.Pagination.TotalCount, 3)
	assert.Equal(2083590, imagingResults[0].ImagingResultID)
	assert.Equal(71111, imagingResults[0].PatientID)
	assert.Equal("2023-08-10T15:00:00-04:00", imagingResults[0].PortalPublishedDateTime)
}
