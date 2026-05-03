package hello

import (
	"fmt"
	"github.com/nurbeknurjanov/go-product/pkg/render"
	"net/http"
	"time"
)

/*func (h *HelloHttpHandler) ClickSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		if err := h.guestSvc.ClickHouse.Exec(ctx,
			`INSERT INTO example VALUES (?, ?, ?)`,
			1, "hello clickhouse 2", time.Now(),
		); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

	}
}

func (h *HelloHttpHandler) ClickGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var name string
		if err := h.guestSvc.ClickHouse.QueryRow(ctx,
			`SELECT name FROM example WHERE id = 1`,
		).Scan(&name); err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.Text(w, name, http.StatusOK)
	}
}
*/

func (h *HelloHttpHandler) ClickSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Вставка данных
		batch, err := h.guestSvc.ClickHouse.PrepareBatch(ctx, "INSERT INTO example (id, name, created_at)")
		if err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		for i := 1; i <= 5; i++ {
			err = batch.Append(uint64(i), fmt.Sprintf("Name_%d", i), time.Now())
			if err != nil {
				render.Error(w, r, err, http.StatusInternalServerError)
				return
			}
		}

		err = batch.Send()
		if err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}

		render.Text(w, "Ok", http.StatusOK)
	}
}

func (h *HelloHttpHandler) ClickGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Чтение данных
		rows, err := h.guestSvc.ClickHouse.Query(ctx, "SELECT id, name, created_at FROM example")
		if err != nil {
			render.Error(w, r, err, http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var id uint64
			var name string
			var createdAt time.Time
			if err := rows.Scan(&id, &name, &createdAt); err != nil {
				render.Error(w, r, err, http.StatusInternalServerError)
				return
			}
			fmt.Fprintf(w, "ID: %d, Name: %s, CreatedAt: %s\n", id, name, createdAt)
		}

		render.Text(w, "Ok", http.StatusOK)
	}
}
