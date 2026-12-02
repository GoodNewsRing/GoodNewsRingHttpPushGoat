package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/GoodNewsRing/GoodNewsRingHttpPushGoat/internal/services"
	"github.com/gin-gonic/gin"
)

func jsonUnmarshal(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return SetupRoutes(services.NewPusherService())
}

func doJSON(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body == "" {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader([]byte(body))
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestHealthAndRoot(t *testing.T) {
	r := setupRouter()

	w := doJSON(r, http.MethodGet, "/api/health", "")
	if w.Code != http.StatusOK {
		t.Errorf("health status = %d, want 200", w.Code)
	}

	// 静态首页由 gin StaticFile 提供；文件存在时应返回 200。
	w = doJSON(r, http.MethodGet, "/", "")
	if w.Code != http.StatusOK && w.Code != http.StatusNotFound {
		t.Errorf("root status = %d, unexpected", w.Code)
	}
}

func TestMetricCRUD(t *testing.T) {
	r := setupRouter()

	// 参数错误
	w := doJSON(r, http.MethodPost, "/api/metrics", `{"name":""}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("empty create status = %d, want 400", w.Code)
	}

	// 创建成功
	body := fmt.Sprintf(`{"name":"svc","target_url":%q,"interval":300}`, "http://example.com")
	w = doJSON(r, http.MethodPost, "/api/metrics", body)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201: %s", w.Code, w.Body.String())
	}

	// 列表
	w = doJSON(r, http.MethodGet, "/api/metrics", "")
	if w.Code != http.StatusOK {
		t.Errorf("list status = %d, want 200", w.Code)
	}

	// 使用返回的 ID 更新 / 删除。列表响应是 data:[...]，取第一条。
	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := jsonUnmarshal(w.Body.Bytes(), &list); err != nil || len(list.Data) == 0 {
		t.Fatalf("could not read created metric id: %v %s", err, w.Body.String())
	}
	createdID := list.Data[0].ID

	patch := `{"name":"renamed"}`
	w = doJSON(r, http.MethodPut, "/api/metrics/"+createdID, patch)
	if w.Code != http.StatusOK {
		t.Errorf("update status = %d, want 200: %s", w.Code, w.Body.String())
	}

	w = doJSON(r, http.MethodPut, "/api/metrics/missing", patch)
	if w.Code != http.StatusNotFound {
		t.Errorf("update missing status = %d, want 404", w.Code)
	}

	w = doJSON(r, http.MethodPut, "/api/metrics/"+createdID, `{bad`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("update bad json status = %d, want 400", w.Code)
	}

	w = doJSON(r, http.MethodDelete, "/api/metrics/"+createdID, "")
	if w.Code != http.StatusOK {
		t.Errorf("delete status = %d, want 200", w.Code)
	}
}

func TestPushLifecycleEndpoints(t *testing.T) {
	r := setupRouter()

	// 启动 -> 重复启动 400 -> 停止 -> 状态
	w := doJSON(r, http.MethodPost, "/api/start", "")
	if w.Code != http.StatusOK {
		t.Fatalf("start status = %d, want 200", w.Code)
	}

	w = doJSON(r, http.MethodPost, "/api/start", "")
	if w.Code != http.StatusBadRequest {
		t.Errorf("second start status = %d, want 400", w.Code)
	}

	w = doJSON(r, http.MethodPost, "/api/stop", "")
	if w.Code != http.StatusOK {
		t.Errorf("stop status = %d, want 200", w.Code)
	}

	w = doJSON(r, http.MethodGet, "/api/status", "")
	if w.Code != http.StatusOK {
		t.Errorf("status status = %d, want 200", w.Code)
	}

	w = doJSON(r, http.MethodGet, "/api/metrics/missing/status", "")
	if w.Code != http.StatusNotFound {
		t.Errorf("missing metric status code = %d, want 404", w.Code)
	}
}

func TestGetMetricStatusFound(t *testing.T) {
	r := setupRouter()

	body := fmt.Sprintf(`{"name":"svc","target_url":%q,"interval":300}`, "http://example.com")
	w := doJSON(r, http.MethodPost, "/api/metrics", body)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201", w.Code)
	}

	var created struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = jsonUnmarshal(w.Body.Bytes(), &created)
	createdID := created.Data.ID

	w = doJSON(r, http.MethodGet, "/api/metrics/"+createdID+"/status", "")
	if w.Code != http.StatusOK {
		t.Errorf("metric status code = %d, want 200: %s", w.Code, w.Body.String())
	}
}
