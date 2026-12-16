package athenahealth

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHTTPClient_ListAdminDocuments(t *testing.T) {
	assert := assert.New(t)

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.Contains(r.URL.Path, "/patients/123/")
		assert.Equal("3", r.URL.Query().Get("departmentid"))

		b, _ := os.ReadFile("./resources/ListAdminDocuments.json")
		w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &ListAdminDocumentsOptions{
		DepartmentID: "3",
	}

	res, err := athenaClient.ListAdminDocuments(context.Background(), "123", opts)

	assert.Len(res.AdminDocuments, 1)
	assert.Equal(res.Pagination.NextOffset, 30)
	assert.Equal(res.Pagination.PreviousOffset, 10)
	assert.Equal(res.Pagination.TotalCount, 1)
	assert.NoError(err)
}

func TestDocument_UnmarshalJSON_IDs(t *testing.T) {
	tests := []struct {
		name     string
		response string
		want     Document
		wantErr  bool
	}{
		{
			name:     "clinicaldocument shape",
			response: `{"departmentid":"21","providerid":123,"clinicalproviderid":456,"clinicaldocumentid":789,"documenttypeid":186001}`,
			want:     Document{DepartmentID: "21", ProviderID: 123, ClinicalProviderID: 456, ClinicalDocumentID: 789, DocumentTypeID: 186001},
		},
		{
			name:     "imagingresult shape",
			response: `{"departmentid":21,"providerid":"123","documenttypeid":"186001"}`,
			want:     Document{DepartmentID: "21", ProviderID: 123, DocumentTypeID: 186001},
		},
		{name: "large departmentid number", response: `{"departmentid":12345678901234567890}`, want: Document{DepartmentID: "12345678901234567890"}},
		{name: "null and empty", response: `{"departmentid":null,"providerid":""}`, want: Document{}},
		{name: "boolean departmentid is invalid", response: `{"departmentid":true}`, wantErr: true},
		{name: "non-numeric providerid is invalid", response: `{"providerid":"abc"}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var document Document
			err := json.Unmarshal([]byte(tt.response), &document)
			if (err != nil) != tt.wantErr {
				t.Fatalf("json.Unmarshal() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				assert.Equal(t, tt.want, document)
			}
		})
	}
}

func TestDocument_UnmarshalJSON_PreservesIDsWhenAbsentOrNull(t *testing.T) {
	existing := Document{DepartmentID: "21", ProviderID: 1, ClinicalProviderID: 2, ClinicalDocumentID: 3, DocumentTypeID: 4}

	tests := []struct {
		name     string
		response string
		want     Document
	}{
		{name: "absent", response: `{"status":"CLOSED"}`, want: Document{Status: "CLOSED", DepartmentID: "21", ProviderID: 1, ClinicalProviderID: 2, ClinicalDocumentID: 3, DocumentTypeID: 4}},
		{name: "null", response: `{"departmentid":null,"providerid":null,"clinicalproviderid":null,"clinicaldocumentid":null,"documenttypeid":null}`, want: existing},
		{name: "empty string clears", response: `{"departmentid":"","providerid":""}`, want: Document{ClinicalProviderID: 2, ClinicalDocumentID: 3, DocumentTypeID: 4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			document := existing
			assert.NoError(t, json.Unmarshal([]byte(tt.response), &document))
			assert.Equal(t, tt.want, document)
		})
	}
}

func TestDocument_UnmarshalJSON_KeepsOtherFields(t *testing.T) {
	var document Document
	err := json.Unmarshal([]byte(`{"status":"CLOSED","providerid":"7","pages":[{"pageid":"1","pageordering":1}]}`), &document)
	assert.NoError(t, err)
	assert.Equal(t, "CLOSED", document.Status)
	assert.Equal(t, 7, document.ProviderID)
	assert.Len(t, document.Pages, 1)
}

func TestHTTPClient_AddDocument(t *testing.T) {
	assert := assert.New(t)

	actionNote := "test action note"
	apptID := 1
	attachmentContents := []byte("test attachment contents")
	autoclose := "true"
	deptID := 2
	documentSubclass := "ADMIN_CONSENT"
	internalNote := "test internal note"
	providerID := 3

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(r.ParseForm())

		assert.Contains(r.URL.Path, "/patients/123/")

		assert.Equal(actionNote, r.FormValue("actionnote"))
		assert.Equal(strconv.Itoa(apptID), r.FormValue("appointmentid"))
		assert.Equal(base64.StdEncoding.EncodeToString([]byte(attachmentContents)), r.FormValue("attachmentcontents"))
		assert.Equal(autoclose, r.FormValue("autoclose"))
		assert.Equal(strconv.Itoa(deptID), r.FormValue("departmentid"))
		assert.Equal(documentSubclass, r.FormValue("documentsubclass"))
		assert.Equal(internalNote, r.FormValue("internalnote"))
		assert.Equal(strconv.Itoa(providerID), r.FormValue("providerid"))

		b, _ := os.ReadFile("./resources/AddDocument.json")
		w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &AddDocumentOptions{
		ActionNote:         &actionNote,
		AppointmentID:      &apptID,
		AttachmentContents: attachmentContents,
		AutoClose:          &autoclose,
		DepartmentID:       &deptID,
		DocumentSubclass:   documentSubclass,
		InternalNote:       &internalNote,
		ProviderID:         &providerID,
	}

	documentID, err := athenaClient.AddDocument(context.Background(), "123", opts)

	assert.Equal("100", documentID)
	assert.NoError(err)
}

func TestHTTPClient_AddDocumentReader(t *testing.T) {
	assert := assert.New(t)

	actionNote := "test action note"
	apptID := 1
	attachmentContents := []byte("test attachment contents")
	autoclose := "true"
	deptID := 2
	documentSubclass := "ADMIN_CONSENT"
	internalNote := "test internal note"
	providerID := 3

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(r.ParseForm())

		assert.Contains(r.URL.Path, "/patients/123/")

		assert.Equal(actionNote, r.FormValue("actionnote"))
		assert.Equal(strconv.Itoa(apptID), r.FormValue("appointmentid"))

		b, _ := os.ReadFile("./resources/AddDocument.json")
		w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &AddDocumentReaderOptions{
		ActionNote:         &actionNote,
		AppointmentID:      &apptID,
		AttachmentContents: bytes.NewReader(attachmentContents),
		AutoClose:          &autoclose,
		DepartmentID:       &deptID,
		DocumentSubclass:   documentSubclass,
		InternalNote:       &internalNote,
		ProviderID:         &providerID,
	}

	documentID, err := athenaClient.AddDocumentReader(context.Background(), "123", opts)
	assert.NoError(err)

	assert.Equal("100", documentID)
}

func TestHTTPClient_AddClinicalDocument(t *testing.T) {
	assert := assert.New(t)

	attachmentContents := []byte("test attachment contents")
	autoclose := "true"
	deptID := 2
	documentSubclass := "CLINICALDOCUMENT"
	internalNote := "test internal note"
	providerID := 3
	documentTypeId := 4

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(r.ParseForm())

		assert.Equal(r.URL.Path, "/patients/123/documents/clinicaldocument")

		assert.Equal(base64.StdEncoding.EncodeToString([]byte(attachmentContents)), r.FormValue("attachmentcontents"))
		assert.Equal(autoclose, r.FormValue("autoclose"))
		assert.Equal(strconv.Itoa(deptID), r.FormValue("departmentid"))
		assert.Equal(documentSubclass, r.FormValue("documentsubclass"))
		assert.Equal(internalNote, r.FormValue("internalnote"))
		assert.Equal(strconv.Itoa(providerID), r.FormValue("providerid"))

		assert.Equal(strconv.Itoa(documentTypeId), r.FormValue("documenttypeid"))

		b, _ := os.ReadFile("./resources/AddClinicalDocument.json")
		w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &AddClinicalDocumentOptions{
		AttachmentContents: attachmentContents,
		AutoClose:          &autoclose,
		DepartmentID:       deptID,
		DocumentSubclass:   documentSubclass,
		InternalNote:       &internalNote,
		ProviderID:         &providerID,
		DocumentTypeID:     &documentTypeId,
	}

	res, err := athenaClient.AddClinicalDocument(context.Background(), "123", opts)
	assert.NoError(err)

	assert.Equal(101, res.ClinicalDocumentID)
	assert.True(res.Success)
}

func TestHTTPClient_AddPatientCaseDocument(t *testing.T) {
	assert := assert.New(t)

	autoClose := true
	callbackName := "callback name"
	callbackNumber := "callback number"
	callbackNumberType := "callback number type"
	deptID := 5
	documentSource := "source"
	documentSubclass := "subclass"
	internalNote := "note"
	outboundOnly := true
	priority := "priority"
	providerID := 9
	subject := "subject"

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(r.ParseForm())

		assert.Equal("true", r.FormValue("autoclose"))
		assert.Equal("callback name", r.FormValue("callbackname"))
		assert.Equal("callback number", r.FormValue("callbacknumber"))
		assert.Equal("callback number type", r.FormValue("callbacknumbertype"))
		assert.Equal("5", r.FormValue("departmentid"))
		assert.Equal("source", r.FormValue("documentsource"))
		assert.Equal("subclass", r.FormValue("documentsubclass"))
		assert.Equal("note", r.FormValue("internalnote"))
		assert.Equal("true", r.FormValue("outboundonly"))
		assert.Equal("priority", r.FormValue("priority"))
		assert.Equal("9", r.FormValue("providerid"))
		assert.Equal("subject", r.FormValue("subject"))

		b, _ := os.ReadFile("./resources/AddPatientCaseDocument.json")
		w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &AddPatientCaseDocumentOptions{
		AutoClose:          &autoClose,
		CallbackName:       &callbackName,
		CallbackNumber:     &callbackNumber,
		CallbackNumberType: &callbackNumberType,
		DepartmentID:       deptID,
		DocumentSource:     documentSource,
		DocumentSubclass:   documentSubclass,
		InternalNote:       &internalNote,
		OutboundOnly:       &outboundOnly,
		Priority:           &priority,
		ProviderID:         &providerID,
		Subject:            &subject,
	}

	patientCaseID, err := athenaClient.AddPatientCaseDocument(context.Background(), "123", opts)
	assert.NoError(err)

	assert.Equal(491696, patientCaseID)
}

func TestHTTPClient_DeleteClinicalDocument(t *testing.T) {
	assert := assert.New(t)

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.Contains(r.URL.Path, "/patients/123/documents/clinicaldocument/101")

		b, _ := os.ReadFile("./resources/DeleteClinicalDocument.json")
		w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	res, err := athenaClient.DeleteClinicalDocument(context.Background(), "123", "101")

	assert.True(res.Success)
	assert.Equal(res.ClinicalDocumentID, 101)
	assert.NoError(err)
}

func TestHTTPClient_ListEncounterDocuments(t *testing.T) {
	assert := assert.New(t)

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.Contains(r.URL.Path, "/patients/123/")
		assert.Equal("3", r.URL.Query().Get("departmentid"))

		b, _ := os.ReadFile("./resources/ListEncounterDocuments.json")
		w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &ListEncounterDocumentsOptions{
		DocumentSubclass: "ENCOUNTERDOCUMENT_PROCEDUREDOC",
	}

	res, err := athenaClient.ListEncounterDocuments(context.Background(), "3", "123", opts)

	assert.Len(res.EncounterDocuments, 1)
	assert.Equal(res.Pagination.NextOffset, 30)
	assert.Equal(res.Pagination.PreviousOffset, 10)
	assert.Equal(res.Pagination.TotalCount, 1)
	assert.NoError(err)
}

func TestHTTPClient_GetDocument(t *testing.T) {
	assert := assert.New(t)

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal("/patients/123/documents/clinicaldocument/101", r.URL.Path)

		b, _ := os.ReadFile("./resources/GetDocument.json")
		w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	// Test with clinicaldocument class
	doc, err := athenaClient.GetDocument(context.Background(), "123", "clinicaldocument", "101")

	assert.NoError(err)
	assert.NotNil(doc)
	assert.Equal(101, doc.ClinicalDocumentID)
	assert.Equal("CLINICALDOCUMENT", doc.DocumentClass)
	assert.Equal("CLINICALDOCUMENT_CONSULTNOTE", doc.DocumentSubclass)
	assert.Len(doc.Pages, 2)
}

func TestHTTPClient_GetDocumentWithPages(t *testing.T) {
	assert := assert.New(t)

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal("/patients/123/documents/clinicaldocument/101", r.URL.Path)

		b, _ := os.ReadFile("./resources/GetDocument.json")
		w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	doc, err := athenaClient.GetDocument(context.Background(), "123", "clinicaldocument", "101")

	assert.NoError(err)
	assert.NotNil(doc)
	assert.Equal(101, doc.ClinicalDocumentID)
	assert.Equal("CLINICALDOCUMENT", doc.DocumentClass)
	assert.Equal("CLINICALDOCUMENT_CONSULTNOTE", doc.DocumentSubclass)
	assert.Equal("Test Clinical Document", doc.DocumentDescription)
	assert.Len(doc.Pages, 2)

	if len(doc.Pages) >= 2 {
		assert.Equal("1001", doc.Pages[0].PageID)
		assert.Equal(1, doc.Pages[0].PageOrdering)
		assert.Equal("image/jpeg", doc.Pages[0].ContentType)
		assert.Contains(doc.Pages[0].Href, "/pages/1001")

		assert.Equal("1002", doc.Pages[1].PageID)
		assert.Equal(2, doc.Pages[1].PageOrdering)
	}

	assert.NotNil(doc.OriginalDocument)
	if doc.OriginalDocument != nil {
		assert.Equal("application/pdf", doc.OriginalDocument.ContentType)
		assert.Contains(doc.OriginalDocument.Href, "/originaldocument")
	}
}

func TestHTTPClient_GetDocumentPage(t *testing.T) {
	assert := assert.New(t)

	expectedImage, _ := os.ReadFile("./resources/athena.jpg")

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.Contains(r.URL.Path, "/pages/1001")
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write(expectedImage)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	// Construct a realistic page href
	pageHref := "/patients/123/documents/clinicaldocument/101/pages/1001"

	body, contentType, err := athenaClient.GetDocumentPage(context.Background(), pageHref)
	assert.NoError(err)
	assert.Equal("image/jpeg", contentType)
	assert.NotNil(body)

	defer body.Close()

	// Read and verify the image data
	imageData, err := io.ReadAll(body)
	assert.NoError(err)
	assert.Equal(expectedImage, imageData)
}

func TestHTTPClient_ListChangedPatientCases(t *testing.T) {
	assert := assert.New(t)

	leaveUnprocessed := true

	h := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(strconv.FormatBool(leaveUnprocessed), r.URL.Query().Get("leaveunprocessed"))

		b, _ := os.ReadFile("./resources/ListChangedPatientCases.json")
		w.Write(b)
	}

	athenaClient, ts := testClient(h)
	defer ts.Close()

	opts := &ListChangedPatientCasesOptions{
		LeaveUnprocessed: leaveUnprocessed,
	}

	res, err := athenaClient.ListChangedPatientCases(context.Background(), opts)
	patientCases := res.ChangedPatientCases

	assert.NoError(err)
	assert.Len(patientCases, 3)
	assert.Equal(3, res.Pagination.TotalCount)
	assert.Len(patientCases, res.Pagination.TotalCount)
}

func TestHTTPClient_GetDocumentXML(t *testing.T) {
	// Synthetic C-CDA fragment with escaped quotes, newlines, angle brackets and non-ASCII.
	const wantXML = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ClinicalDocument xmlns=\"urn:hl7-org:v3\">\n  <title>Caf\u00e9 \u2013 R&amp;D \"quoted\" 1 &lt; 2</title>\n</ClinicalDocument>"

	const wantPath = "/patients/123/documents/clinicaldocument/101/xml"

	tests := []struct {
		name         string
		patientID    string
		documentID   string
		status       int
		body         string
		wantXML      string
		wantNotFound bool
		wantErr      bool
		wantNoCall   bool
	}{
		{
			name:       "decodes the JSON-encoded xml field",
			patientID:  "123",
			documentID: "101",
			status:     http.StatusOK,
			wantXML:    wantXML,
		},
		{
			name:         "404 maps to ErrNotFound",
			patientID:    "123",
			documentID:   "101",
			status:       http.StatusNotFound,
			body:         `{"error":"Not found","detailedmessage":"The document has no valid XML for it."}`,
			wantNotFound: true,
			wantErr:      true,
		},
		{
			name:         "200 with empty xml maps to ErrNotFound",
			patientID:    "123",
			documentID:   "101",
			status:       http.StatusOK,
			body:         `{"xml":""}`,
			wantNotFound: true,
			wantErr:      true,
		},
		{
			name:         "200 with missing xml field maps to ErrNotFound",
			patientID:    "123",
			documentID:   "101",
			status:       http.StatusOK,
			body:         `{}`,
			wantNotFound: true,
			wantErr:      true,
		},
		{
			name:       "500 is a plain error, not ErrNotFound",
			patientID:  "123",
			documentID: "101",
			status:     http.StatusInternalServerError,
			body:       `{"error":"boom"}`,
			wantErr:    true,
		},
		{
			name:       "missing patientID",
			documentID: "101",
			wantErr:    true,
			wantNoCall: true,
		},
		{
			name:       "missing documentID",
			patientID:  "123",
			wantErr:    true,
			wantNoCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert := assert.New(t)

			called := false
			h := func(w http.ResponseWriter, r *http.Request) {
				called = true
				assert.Equal(http.MethodGet, r.Method)
				assert.Equal(wantPath, r.URL.Path)

				body := tt.body
				if body == "" {
					b, err := json.Marshal(map[string]string{"xml": wantXML})
					assert.NoError(err)
					body = string(b)
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				w.Write([]byte(body))
			}

			athenaClient, ts := testClient(h)
			defer ts.Close()

			got, err := athenaClient.GetDocumentXML(context.Background(), tt.patientID, tt.documentID)

			assert.Equal(!tt.wantNoCall, called)

			if tt.wantErr {
				assert.Error(err)
				assert.Empty(got)
				assert.Equal(tt.wantNotFound, errors.Is(err, ErrNotFound))

				return
			}

			assert.NoError(err)
			assert.Equal(tt.wantXML, got)
		})
	}
}
