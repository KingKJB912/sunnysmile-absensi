package handler

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"sunnysmile/internal/service"
)

func (a *App) cardsPage(w http.ResponseWriter, r *http.Request) {
	staff, err := a.store.ListStaff(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat staf", http.StatusInternalServerError)
		return
	}
	devices, err := a.store.ListDevices(r.Context())
	if err != nil {
		slog.Error("kartu: devices", "err", err)
	}
	data := a.base(r, "Kartu RFID", "cards")
	data["Pending"] = a.hub.Pending()
	data["Staff"] = staff
	data["Devices"] = devices
	data["Today"] = a.today()
	a.render.page(w, "cards", data)
}

func (a *App) cardsNew(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/cards", "err", "Form tidak valid.")
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	phone := strings.TrimSpace(r.FormValue("phone"))
	uid := service.NormalizeUID(r.FormValue("uid"))
	employeeCode := strings.TrimSpace(r.FormValue("employee_code"))
	position := strings.TrimSpace(r.FormValue("position"))
	joinDate := strings.TrimSpace(r.FormValue("join_date"))

	if len(name) < 2 {
		redirectMsg(w, r, "/admin/cards", "err", "Nama minimal 2 karakter.")
		return
	}
	if len(uid) < 4 || len(uid) > 32 {
		redirectMsg(w, r, "/admin/cards", "err", "UID harus 4-32 karakter.")
		return
	}

	id, err := a.store.CreateStaff(r.Context(), uid, name, phone, employeeCode, position, joinDate)
	if err != nil {
		slog.Error("kartu: staf baru", "err", err)
		redirectMsg(w, r, "/admin/cards", "err", "Gagal mendaftarkan kartu. Pastikan UID unik.")
		return
	}
	a.hub.Remove(uid)
	a.auditRequest(r, "staff.create", "staff", strconv.FormatInt(id, 10), name+" ("+uid+") via kartu")
	redirectMsg(w, r, "/admin/cards", "msg", "Kartu "+uid+" didaftarkan untuk "+name+".")
}

func (a *App) cardsAssign(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/cards", "err", "Form tidak valid.")
		return
	}
	staffID := int64(parseIntDefault(r.FormValue("staff_id"), 0))
	uid := service.NormalizeUID(r.FormValue("uid"))
	if staffID <= 0 {
		redirectMsg(w, r, "/admin/cards", "err", "Pilih staf terlebih dahulu.")
		return
	}
	if len(uid) < 4 || len(uid) > 32 {
		redirectMsg(w, r, "/admin/cards", "err", "UID harus 4-32 karakter.")
		return
	}
	if err := a.store.AssignCard(r.Context(), staffID, uid); err != nil {
		slog.Error("kartu: assign", "err", err)
		redirectMsg(w, r, "/admin/cards", "err", "Gagal mengganti kartu. Pastikan UID unik.")
		return
	}
	a.hub.Remove(uid)
	a.auditRequest(r, "staff.card", "staff", strconv.FormatInt(staffID, 10), "UID="+uid)
	redirectMsg(w, r, "/admin/cards", "msg", "Kartu "+uid+" dipasangkan ke staf.")
}

func (a *App) cardsDismiss(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/cards", "err", "Form tidak valid.")
		return
	}
	uid := service.NormalizeUID(r.FormValue("uid"))
	if uid == "" {
		redirectMsg(w, r, "/admin/cards", "err", "UID tidak valid.")
		return
	}
	a.hub.Remove(uid)
	a.auditRequest(r, "card.dismiss", "card", uid, "pending dibuang")
	redirectMsg(w, r, "/admin/cards", "msg", "Kartu pending "+uid+" dibuang.")
}

func (a *App) cardsMode(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/cards", "err", "Form tidak valid.")
		return
	}
	deviceID := strings.TrimSpace(r.FormValue("device_id"))
	mode := strings.ToLower(r.FormValue("mode"))
	if deviceID == "" || (mode != "absen" && mode != "enroll") {
		redirectMsg(w, r, "/admin/cards", "err", "Device/mode tidak valid.")
		return
	}
	if err := a.store.SetDeviceMode(r.Context(), deviceID, mode); err != nil {
		slog.Error("kartu: mode", "err", err)
		redirectMsg(w, r, "/admin/cards", "err", "Gagal mengubah mode device.")
		return
	}
	a.auditRequest(r, "device.mode", "device", deviceID, "mode="+mode)
	a.hub.PublishEvent("device", map[string]any{"device_id": deviceID, "mode": mode})
	redirectMsg(w, r, "/admin/cards", "msg", "Mode "+deviceID+" diubah ke "+mode+".")
}
