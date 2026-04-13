// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"zgw/ks/chat_room/api/internal/logic"
	"zgw/ks/chat_room/api/internal/svc"
	"zgw/ks/chat_room/api/internal/types"
)

func MyAppointmentCourseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MyAppointmentCourseRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewMyAppointmentCourseLogic(r.Context(), svcCtx)
		resp, err := l.MyAppointmentCourse(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
