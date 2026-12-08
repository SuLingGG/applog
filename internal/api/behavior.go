package api

import (
	"net/http"

	"github.com/suling/applog/internal/store"
)

func (s *Server) handleBehavior(w http.ResponseWriter, r *http.Request) {
	from, to, err := parseRange(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	out, err := s.st.Behavior(r.Context(), store.BehaviorFilter{
		From: from, To: to, Sender: qstr(r, "sender"), Limit: qint(r, "limit", 100),
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "设备行为查询失败")
		return
	}
	writeJSON(w, http.StatusOK, out)
}
