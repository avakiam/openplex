package api

import (
	"net/http"
	"strings"

	"openplex.dev/openplex/internal/db"
	"openplex.dev/openplex/internal/ssl"
)

// headersView is a website's response headers and the recommended ones the
// dashboard offers to add.
type headersView struct {
	Headers     []ssl.Header `json:"headers"`
	Recommended []ssl.Header `json:"recommended"`
}

func (s *Server) siteHeaders(r *http.Request, d *db.Domain) (headersView, error) {
	rows, err := s.db.ListSiteHeaders(r.Context(), &d.ID)
	if err != nil {
		return headersView{}, err
	}
	v := headersView{Headers: []ssl.Header{}, Recommended: ssl.RecommendedHeaders}
	for _, h := range rows {
		v.Headers = append(v.Headers, ssl.Header{Name: h.Name, Value: h.Value})
	}
	return v, nil
}

func (s *Server) handleGetSiteHeaders(w http.ResponseWriter, r *http.Request) {
	d := s.loadDomain(w, r)
	if d == nil {
		return
	}
	v, err := s.siteHeaders(r, d)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// handlePutSiteHeaders replaces a website's response headers (administrators
// only); the edge writes them on every answer of the website and its aliases.
func (s *Server) handlePutSiteHeaders(w http.ResponseWriter, r *http.Request) {
	d := s.loadDomain(w, r)
	if d == nil {
		return
	}
	if d.Kind == db.KindAlias {
		badRequest(w, "set response headers on the parent website")
		return
	}
	var in struct {
		Headers []ssl.Header `json:"headers"`
	}
	if !decode(w, r, &in) {
		return
	}
	rows := make([]db.SiteHeader, 0, len(in.Headers))
	names := make([]string, 0, len(in.Headers))
	for i := range in.Headers {
		h := &in.Headers[i]
		h.Name, h.Value = strings.TrimSpace(h.Name), strings.TrimSpace(h.Value)
		rows = append(rows, db.SiteHeader{DomainID: d.ID, Name: h.Name, Value: h.Value})
		names = append(names, h.Name)
	}
	if err := ssl.ValidSiteHeaders(in.Headers); err != nil {
		badRequestErr(w, err)
		return
	}
	if err := s.db.SetSiteHeaders(r.Context(), d.ID, rows); err != nil {
		s.fail(w, r, err)
		return
	}
	s.audit(r, "site.headers", d.Name, strings.Join(names, ", "))
	s.applyEdgeAsync()
	v, err := s.siteHeaders(r, d)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
