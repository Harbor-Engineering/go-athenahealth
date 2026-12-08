package athenahealth

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

type ListChangedImagingResultsOptions struct {
	ShowPortalOnly             *bool
	LeaveUnprocessed           *bool
	ShowProcessedEndDateTime   time.Time
	ShowProcessedStartDateTime time.Time

	Pagination *PaginationOptions
}

type ChangedImagingResult struct {
	AppointmentID           int    `json:"appointmentid"`
	AssignedTo              string `json:"assignedto"`
	CreatedDate             string `json:"createddate"`
	CreatedDateTime         string `json:"createddatetime"`
	CreatedUser             string `json:"createduser"`
	DeletedDateTime         string `json:"deleteddatetime"`
	DepartmentID            string `json:"departmentid"`
	Description             string `json:"description"`
	DocumentClass           string `json:"documentclass"`
	DocumentRoute           string `json:"documentroute"`
	DocumentSource          string `json:"documentsource"`
	DocumentSubclass        string `json:"documentsubclass"`
	EncounterDate           string `json:"encounterdate"`
	EncounterID             string `json:"encounterid"`
	ExternalNoteOnly        string `json:"externalnoteonly"`
	FacilityID              int    `json:"facilityid"`
	FileExtension           string `json:"fileextension"`
	ImagingResultID         int    `json:"imagingresultid"`
	InternalNote            string `json:"internalnote"`
	Interpretation          string `json:"interpretation"`
	IsConfidential          string `json:"isconfidential"`
	IsReviewedByProvider    string `json:"isreviewedbyprovider"`
	LastModifiedDate        string `json:"lastmodifieddate"`
	LastModifiedDateTime    string `json:"lastmodifieddatetime"`
	ObservationDate         string `json:"observationdate"`
	ObservationDateTime     string `json:"observationdatetime"`
	OrderType               string `json:"ordertype"`
	OriginalFilename        string `json:"originalfilename"`
	PatientID               int    `json:"patientid"`
	PatientNote             string `json:"patientnote"`
	PortalPublishedDateTime string `json:"portalpublisheddatetime"`
	Priority                string `json:"priority"`
	ProviderID              int    `json:"providerid"`
	ReportStatus            string `json:"reportstatus"`
	ResultStatus            string `json:"resultstatus"`
	Status                  string `json:"status"`
	Subject                 string `json:"subject"`
	TieToOrderID            int    `json:"tietoorderid"`
}

type listChangedImagingResultsResponse struct {
	ImagingResults []*ChangedImagingResult `json:"imagingresults"`

	*PaginationResponse
}

type ListChangedImagingResultsResult struct {
	ChangedImagingResults []*ChangedImagingResult `json:"changedimagingresults"`

	Pagination *PaginationResult
}

// ListChangedImagingResults retrieves list of records of modified imaging results
//
// GET /v1/{practiceid}/imagingresults/changed
//
// https://docs.athenahealth.com/api/api-ref/document-type-imaging-result#Get-list-of-changes-in-imaging-results-based-on-subscription
func (h *HTTPClient) ListChangedImagingResults(ctx context.Context, opts *ListChangedImagingResultsOptions) (*ListChangedImagingResultsResult, error) {
	q := url.Values{}

	if opts != nil {
		if opts.ShowPortalOnly != nil {
			q.Add("showportalonly", strconv.FormatBool(*opts.ShowPortalOnly))
		}
		if opts.LeaveUnprocessed != nil {
			q.Add("leaveunprocessed", strconv.FormatBool(*opts.LeaveUnprocessed))
		}
		if !opts.ShowProcessedEndDateTime.IsZero() {
			q.Add("showprocessedenddatetime", opts.ShowProcessedEndDateTime.Format("01/02/2006 15:04:05"))
		}
		if !opts.ShowProcessedStartDateTime.IsZero() {
			q.Add("showprocessedstartdatetime", opts.ShowProcessedStartDateTime.Format("01/02/2006 15:04:05"))
		}

		if opts.Pagination != nil {
			if opts.Pagination.Limit > 0 {
				q.Add("limit", strconv.Itoa(opts.Pagination.Limit))
			}

			if opts.Pagination.Offset > 0 {
				q.Add("offset", strconv.Itoa(opts.Pagination.Offset))
			}
		}
	}

	out := &listChangedImagingResultsResponse{}

	_, err := h.Get(ctx, "imagingresults/changed", q, out)
	if err != nil {
		return nil, err
	}

	return &ListChangedImagingResultsResult{
		ChangedImagingResults: out.ImagingResults,
		Pagination:            makePaginationResult(out.Next, out.Previous, out.TotalCount),
	}, nil
}
